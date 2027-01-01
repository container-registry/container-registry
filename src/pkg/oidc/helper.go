// Copyright Project Harbor Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package oidc

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/common/models"
	"github.com/goharbor/harbor/src/lib/config"
	cfgModels "github.com/goharbor/harbor/src/lib/config/models"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg/usergroup"
	"github.com/goharbor/harbor/src/pkg/usergroup/model"

	"go.pinniped.dev/pkg/oidcclient/pkce"
)

const (
	googleHost = "accounts.google.com"
)

// IsGoogleEndpoint reports whether authURL points at the Google OIDC host, ignoring host case.
func IsGoogleEndpoint(authURL string) bool {
	u, err := url.Parse(authURL)
	return err == nil && u.Scheme == "https" && strings.EqualFold(u.Hostname(), googleHost)
}

type claimsProvider interface {
	Claims(v any) error
}

type providerHelper struct {
	// held while a cached provider is rechecked
	sync.Mutex
	instance  atomic.Pointer[providerEntry]
	discovery singleflight.Group
}

// providerEntry is a discovered provider and the settings it was discovered with.
type providerEntry struct {
	provider   *gooidc.Provider
	endpoint   string
	verifyCert bool
	// checked is when discovery last ran for this entry, successfully or not
	checked time.Time
	// discovered is when discovery last succeeded
	discovered time.Time
}

// EndSessionURL returns the logout endpoint of the configured IdP, empty when the IdP does not announce one.  It
// waits only providerRecheckWait for a discovery: the Harbor session is already gone, so an unavailable IdP must
// not hold up the logout.  After that the cached provider still serves, and without one an error is returned.
func EndSessionURL(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, providerRecheckWait)
	defer cancel()
	p, err := provider.get(ctx)
	if err != nil {
		return "", err
	}
	var claims struct {
		EndSessionURL string `json:"end_session_endpoint"`
	}
	if err := p.Claims(&claims); err != nil {
		return "", err
	}
	return claims.EndSessionURL, nil
}

// get returns the provider for the current settings, rediscovered when older than providerRecheck.  One request
// rediscovers at a time and the others keep the cached provider, which also stays while the IdP is unavailable: a
// slow or failing discovery endpoint must not fail requests whose tokens the cached document can still serve.
// Without a usable cached provider, requests share one discovery.
func (p *providerHelper) get(ctx context.Context) (*gooidc.Provider, error) {
	s, err := oidcSettingFn(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return nil, err
	}
	if e := p.instance.Load(); e != nil && e.matches(s) && time.Since(e.discovered) <= providerMaxAge {
		if time.Since(e.checked) <= providerRecheck || !p.TryLock() {
			return e.provider, nil
		}
		if p.instance.Load() == e {
			return p.recheck(ctx, e, s)
		}
		p.Unlock()
		return p.get(ctx)
	}
	// keyed by the settings: a request must not receive a provider discovered for other settings
	ch := p.discovery.DoChan(discoveryKey(s), func() (any, error) {
		ne, err := discover(ctx, s)
		if err != nil {
			return nil, err
		}
		// a discovery for settings that changed meanwhile must not replace the provider of the current ones
		if cur, err := oidcSettingFn(ctx); err == nil && ne.matches(cur) {
			p.instance.Store(ne)
		}
		return ne.provider, nil
	})
	select {
	case res := <-ch:
		if res.Err != nil {
			return nil, res.Err
		}
		return res.Val.(*gooidc.Provider), nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// recheck rediscovers the provider of e and releases the lock its caller holds.  It waits only providerRecheckWait
// for the result, so that a hanging discovery endpoint does not use up the time the request has for its token.
func (p *providerHelper) recheck(ctx context.Context, e *providerEntry, s *cfgModels.OIDCSetting) (*gooidc.Provider, error) {
	type result struct {
		provider *gooidc.Provider
		err      error
	}
	done := make(chan result, 1)
	go func() {
		provider, err := p.rediscover(ctx, e, s)
		p.Unlock()
		done <- result{provider, err}
	}()
	t := time.NewTimer(providerRecheckWait)
	defer t.Stop()
	select {
	case r := <-done:
		return r.provider, r.err
	case <-t.C:
	case <-ctx.Done():
	}
	return e.provider, nil
}

// rediscover replaces e by a new discovery.  An unavailable IdP leaves the provider of e in use, one that refuses
// the discovery does not.  The outcome is stored only while e is still the cached entry, so a newer provider
// stored by a concurrent discovery is kept.
func (p *providerHelper) rediscover(ctx context.Context, e *providerEntry, s *cfgModels.OIDCSetting) (*gooidc.Provider, error) {
	ne, err := discover(ctx, s)
	if errors.Is(err, errDiscoveryRefused) {
		p.instance.CompareAndSwap(e, nil)
		return nil, err
	}
	if err != nil {
		log.Warningf("Failed to refresh the OIDC discovery document, using the one fetched before, error: %v", err)
		stale := *e
		stale.checked = time.Now()
		p.instance.CompareAndSwap(e, &stale)
		return e.provider, nil
	}
	p.instance.CompareAndSwap(e, ne)
	return ne.provider, nil
}

func discoveryKey(s *cfgModels.OIDCSetting) string {
	return s.Endpoint + "\x00" + strconv.FormatBool(s.VerifyCert)
}

func (e *providerEntry) matches(s *cfgModels.OIDCSetting) bool {
	return e.endpoint == s.Endpoint && e.verifyCert == s.VerifyCert
}

func discover(ctx context.Context, s *cfgModels.OIDCSetting) (*providerEntry, error) {
	// detached: the provider outlives this request
	c := clientCtx(context.WithoutCancel(ctx), s.VerifyCert)
	provider, err := gooidc.NewProvider(c, s.Endpoint)
	if err != nil {
		if isDiscoveryRefusal(err) {
			return nil, fmt.Errorf("%w, error: %w", errDiscoveryRefused, err)
		}
		return nil, fmt.Errorf("failed to create OIDC provider, error: %w", err)
	}
	now := time.Now()
	return &providerEntry{provider: provider, endpoint: s.Endpoint, verifyCert: s.VerifyCert, checked: now, discovered: now}, nil
}

var errDiscoveryRefused = errors.New("the IdP does not serve the configured OIDC endpoint")

// isDiscoveryRefusal reports whether the IdP answered that it is not, or no longer, the configured issuer.
func isDiscoveryRefusal(err error) bool {
	var mismatch *gooidc.IssuerMismatchError
	if errors.As(err, &mismatch) {
		return true
	}
	// go-oidc returns an HTTP error only as text starting with the status
	status, _, _ := strings.Cut(err.Error(), " ")
	code, convErr := strconv.Atoi(status)
	return convErr == nil && code >= http.StatusBadRequest && code < http.StatusInternalServerError &&
		code != http.StatusRequestTimeout && code != http.StatusTooManyRequests
}

var (
	oidcSettingFn       = config.OIDCSetting
	providerRecheck     = 3 * time.Second
	providerRecheckWait = 2 * time.Second
	// providerMaxAge bounds how long a provider is used without a successful discovery.  It caches the signing
	// keys, so a key the IdP removed stays trusted for that time when the IdP is unavailable.
	providerMaxAge = 15 * time.Minute
	// oidcClientTimeout bounds every call to the IdP: discovery, JWKS, token and userinfo.  Without it a hung IdP
	// holds each OIDC CLI request open, because userinfo is called on every one.
	oidcClientTimeout = 30 * time.Second
)

var provider = &providerHelper{}

// Used only when an admin disables OIDC certificate verification.
// The default path verifies certificates; this fallback still requires TLS 1.2+.
var insecureTransport = &http.Transport{
	TLSClientConfig: &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, // nolint:gosec // G402: gated by admin-controlled OIDCSetting.VerifyCert
	},
	Proxy: http.ProxyFromEnvironment,
}

// Token wraps the attributes of a oauth2 token plus the attribute of ID token
type Token struct {
	oauth2.Token
	RawIDToken string `json:"id_token,omitempty"`
	// IDTokenRetained is set when a refresh response omitted the ID token and the previous one was kept, its
	// claims may predate the current authorization
	IDTokenRetained bool `json:"id_token_retained,omitempty"`
}

// emailVerifiedClaim is the OIDC email_verified claim. Providers send a boolean, but some send
// the string "true" or "false". Any other value, including an absent or null claim, is unverified.
type emailVerifiedClaim bool

// UnmarshalJSON never fails, so a malformed email_verified cannot break the whole claims decode.
func (e *emailVerifiedClaim) UnmarshalJSON(b []byte) error {
	*e = false
	var v any
	_ = json.Unmarshal(b, &v)
	switch t := v.(type) {
	case bool:
		*e = emailVerifiedClaim(t)
	case string:
		*e = emailVerifiedClaim(t == "true")
	}
	return nil
}

// UserInfo wraps the information that is extracted via token.  It will be transformed to data object that is persisted
// in the DB
type UserInfo struct {
	Issuer   string `json:"iss"`
	Subject  string `json:"sub"`
	Username string `json:"name"`
	Email    string `json:"email"`
	// EmailVerified is true only when the IdP asserts that Email has been verified
	EmailVerified       emailVerifiedClaim `json:"email_verified"`
	Groups              []string           `json:"groups"`
	AdminGroupMember    bool               `json:"admin_group_member"`
	autoOnboardUsername string
	hasGroupClaim       bool
}

func getOauthConf(ctx context.Context) (*oauth2.Config, error) {
	p, err := provider.get(ctx)
	if err != nil {
		return nil, err
	}
	setting, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return nil, err
	}
	scopes := make([]string, 0)
	for _, sc := range setting.Scope {
		if IsGoogleEndpoint(p.Endpoint().AuthURL) && sc == gooidc.ScopeOfflineAccess {
			log.Warningf("Dropped unsupported scope: %s ", sc)
			continue
		}
		scopes = append(scopes, sc)
	}
	endpoint := p.Endpoint()
	endpoint.AuthStyle = preferredAuthStyle(p)
	return &oauth2.Config{
		ClientID:     setting.ClientID,
		ClientSecret: setting.ClientSecret,
		Scopes:       scopes,
		RedirectURL:  setting.RedirectURL,
		Endpoint:     endpoint,
	}, nil
}

// learnedAuthStyle is the client authentication style that worked in the last successful token request.
type learnedAuthStyle struct {
	tokenURL string
	clientID string
	style    oauth2.AuthStyle
}

var authStyle atomic.Pointer[learnedAuthStyle]

// requestToken runs a token request with the authentication style that worked last, or else the preferred style
// in conf, and tries the other style when that may be the reason for the failure.  x/oauth2's auto-detection is
// not used: it never probes again after a success, so a client switched to the other method at the IdP would
// fail until a restart, and it returns only the error of the second style, which hides an invalid_grant when
// the IdP refuses that style.
func requestToken(conf *oauth2.Config, request func(*oauth2.Config) (*oauth2.Token, error)) (*oauth2.Token, error) {
	learned := authStyle.Load()
	known := learned != nil && learned.tokenURL == conf.Endpoint.TokenURL && learned.clientID == conf.ClientID
	style := conf.Endpoint.AuthStyle
	if known {
		style = learned.style
	}
	try := func(style oauth2.AuthStyle) (*oauth2.Token, error) {
		c := *conf
		c.Endpoint.AuthStyle = style
		token, err := request(&c)
		if err == nil {
			authStyle.Store(&learnedAuthStyle{tokenURL: conf.Endpoint.TokenURL, clientID: conf.ClientID, style: style})
		}
		return token, err
	}
	token, err := try(style)
	if err == nil || isTransient(err) || known && !isClientRefused(err) {
		return token, err
	}
	other := oauth2.AuthStyleInParams
	if style == oauth2.AuthStyleInParams {
		other = oauth2.AuthStyleInHeader
	}
	token, otherErr := try(other)
	if otherErr != nil && isTokenRejected(err) && !isTransient(otherErr) {
		return nil, err
	}
	return token, otherErr
}

// isClientRefused reports whether the IdP may not have accepted the client authentication of a token request.
// Some IdPs answer invalid_request when the client ID is not where they expect it.
func isClientRefused(err error) bool {
	var re *oauth2.RetrieveError
	if !errors.As(err, &re) || isTokenRejected(err) {
		return false
	}
	switch re.ErrorCode {
	case "invalid_client", "unauthorized_client", "invalid_request":
		return true
	}
	return re.Response != nil && re.Response.StatusCode == http.StatusUnauthorized
}

// preferredAuthStyle returns the client authentication style to try first.  It is only a preference: discovery
// lists what the provider claims to support, not what it accepts from Harbor's client.
func preferredAuthStyle(p *gooidc.Provider) oauth2.AuthStyle {
	// matches x/oauth2/google
	if IsGoogleEndpoint(p.Endpoint().AuthURL) {
		return oauth2.AuthStyleInParams
	}
	var claims struct {
		Methods []string `json:"token_endpoint_auth_methods_supported"`
	}
	if err := p.Claims(&claims); err == nil &&
		slices.Contains(claims.Methods, "client_secret_post") && !slices.Contains(claims.Methods, "client_secret_basic") {
		return oauth2.AuthStyleInParams
	}
	return oauth2.AuthStyleInHeader
}

// AuthCodeURL returns the URL for OIDC provider's consent page.
// The state should be verified when user is redirected back to Harbor.
// pkceCode is for the PKCE workflow of authentication.  It is optional.
func AuthCodeURL(ctx context.Context, state string, pkceCode pkce.Code) (string, error) {
	conf, err := getOauthConf(ctx)
	if err != nil {
		log.Errorf("Failed to get OAuth configuration, error: %v", err)
		return "", err
	}
	var options []oauth2.AuthCodeOption
	setting, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return "", err
	}
	for k, v := range setting.ExtraRedirectParms {
		options = append(options, oauth2.SetAuthURLParam(k, v))
	}
	if IsGoogleEndpoint(conf.Endpoint.AuthURL) { // make sure the refresh token will be returned
		options = append(options, oauth2.AccessTypeOffline)
		options = append(options, oauth2.SetAuthURLParam("prompt", "consent"))
	}
	if len(pkceCode) > 0 {
		options = append(options, pkceCode.Challenge())
		options = append(options, pkceCode.Method())
	}
	return conf.AuthCodeURL(state, options...), nil
}

// ExchangeToken get the token from token provider via the code
func ExchangeToken(ctx context.Context, code string, pkceCode pkce.Code) (*Token, error) {
	oauth, err := getOauthConf(ctx)
	if err != nil {
		log.Errorf("Failed to get OAuth configuration, error: %v", err)
		return nil, err
	}
	setting, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return nil, err
	}
	ctx = clientCtx(ctx, setting.VerifyCert)
	var opts []oauth2.AuthCodeOption
	if len(pkceCode) > 0 {
		opts = append(opts, pkceCode.Verifier())
	}
	oauthToken, err := retryTransient(ctx, func() (*oauth2.Token, error) {
		return requestToken(oauth, func(c *oauth2.Config) (*oauth2.Token, error) { return c.Exchange(ctx, code, opts...) })
	})
	if err != nil {
		return nil, err
	}
	return &Token{Token: *oauthToken, RawIDToken: oauthToken.Extra("id_token").(string)}, nil
}

func parseIDToken(ctx context.Context, rawIDToken string) (*gooidc.IDToken, error) {
	conf := &gooidc.Config{SkipClientIDCheck: true, SkipExpiryCheck: true}
	return verifyTokenWithConfig(ctx, rawIDToken, conf)
}

// VerifyToken verifies the ID token based on the OIDC settings
func VerifyToken(ctx context.Context, rawIDToken string) (*gooidc.IDToken, error) {
	return verifyTokenWithConfig(ctx, rawIDToken, nil)
}

func verifyTokenWithConfig(ctx context.Context, rawIDToken string, conf *gooidc.Config) (*gooidc.IDToken, error) {
	p, err := provider.get(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return nil, err
	}
	if conf == nil {
		conf = &gooidc.Config{ClientID: settings.ClientID}
	}
	verifier := p.Verifier(conf)
	ctx = clientCtx(ctx, settings.VerifyCert)
	return verifier.Verify(ctx, rawIDToken)
}

func clientCtx(ctx context.Context, verifyCert bool) context.Context {
	client := &http.Client{Timeout: oidcClientTimeout}
	if !verifyCert {
		client.Transport = insecureTransport
	}
	return gooidc.ClientContext(ctx, client)
}

// refreshToken tries to refresh the token if it's expired, if it doesn't the
// original one will be returned.
func refreshToken(ctx context.Context, token *Token) (*Token, error) {
	oauthCfg, err := getOauthConf(ctx)
	if err != nil {
		return nil, err
	}
	setting, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return nil, err
	}
	cctx := clientCtx(ctx, setting.VerifyCert)
	nt, err := requestToken(oauthCfg, func(c *oauth2.Config) (*oauth2.Token, error) { return c.TokenSource(cctx, &token.Token).Token() })
	if err != nil {
		return nil, err
	}
	it, ok := nt.Extra("id_token").(string)
	if !ok {
		log.Debug("id_token not exist in refresh response")
	}
	return &Token{Token: *nt, RawIDToken: it}, nil
}

// UserInfoFromToken tries to call the UserInfo endpoint of the OIDC provider, and consolidate with ID token
// to generate a UserInfo object, if the ID token is not in the input token struct, some attributes will be empty
func UserInfoFromToken(ctx context.Context, token *Token) (*UserInfo, error) {
	// #10913: preload the configuration, in case it was not previously loaded by the UI
	_, err := provider.get(ctx)
	if err != nil {
		return nil, err
	}
	setting, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("Failed to get OIDC configuration, error: %v", err)
		return nil, err
	}
	var local *UserInfo
	if token.RawIDToken != "" {
		local, err = UserInfoFromIDToken(ctx, token, *setting)
		if err != nil {
			return nil, err
		}
	}
	remote, err := userInfoFromRemote(ctx, token, *setting)
	if err != nil {
		log.Warningf("Failed to get userInfo by calling remote userinfo endpoint, error: %v ", err)
	}
	return consolidateUserInfo(token, local, remote)
}

func consolidateUserInfo(token *Token, local, remote *UserInfo) (*UserInfo, error) {
	if token.IDTokenRetained && local != nil {
		// groups of a retained ID token may predate the current authorization
		local.Groups, local.AdminGroupMember, local.hasGroupClaim = nil, false, false
	}
	if remote != nil && local != nil {
		if remote.Subject != local.Subject {
			return nil, fmt.Errorf("the subject from userinfo: %s does not match the subject from ID token: %s, probably a security attack happened", remote.Subject, local.Subject)
		}
		return mergeUserInfo(remote, local), nil
	} else if remote != nil && local == nil {
		return remote, nil
	} else if local != nil && remote == nil {
		if token.IDTokenRetained {
			return nil, fmt.Errorf("failed to get userinfo, the ID token was not reissued with the current access token")
		}
		log.Debugf("Fall back to user data from ID token.")
		return local, nil
	}
	return nil, fmt.Errorf("failed to get userinfo from both remote and ID token")
}

func mergeUserInfo(remote, local *UserInfo) *UserInfo {
	res := &UserInfo{
		// data only contained in ID token
		Subject: local.Subject,
		Issuer:  local.Issuer,
		// Used data from userinfo; the verification flag must travel with the email it qualifies
		Email:         remote.Email,
		EmailVerified: remote.EmailVerified,
	}
	// priority for username (high to low):
	// 1. Username based on the auto onboard claim from ID token
	// 2. Username from response of userinfo endpoint
	// 3. Username from the default "name" claim from ID token
	if local.autoOnboardUsername != "" {
		res.Username = local.autoOnboardUsername
	} else if remote.Username != "" {
		res.Username = remote.Username
	} else {
		res.Username = local.Username
	}
	if remote.hasGroupClaim {
		res.Groups = remote.Groups
		res.AdminGroupMember = remote.AdminGroupMember
		res.hasGroupClaim = true
	} else if local.hasGroupClaim {
		res.Groups = local.Groups
		res.AdminGroupMember = local.AdminGroupMember
		res.hasGroupClaim = true
	} else {
		res.Groups = []string{}
	}
	return res
}

func userInfoFromRemote(ctx context.Context, token *Token, setting cfgModels.OIDCSetting) (*UserInfo, error) {
	p, err := provider.get(ctx)
	if err != nil {
		return nil, err
	}
	cctx := clientCtx(ctx, setting.VerifyCert)
	u, err := p.UserInfo(cctx, oauth2.StaticTokenSource(&token.Token))
	if err != nil {
		return nil, err
	}
	return userInfoFromClaims(u, setting)
}

// UserInfoFromIDToken extract user info from ID token
func UserInfoFromIDToken(ctx context.Context, token *Token, setting cfgModels.OIDCSetting) (*UserInfo, error) {
	if token.RawIDToken == "" {
		return nil, fmt.Errorf("ID token is empty")
	}
	idt, err := parseIDToken(ctx, token.RawIDToken)
	if err != nil {
		return nil, err
	}

	return userInfoFromClaims(idt, setting)
}

func userInfoFromClaims(c claimsProvider, setting cfgModels.OIDCSetting) (*UserInfo, error) {
	res := &UserInfo{}
	if err := c.Claims(res); err != nil {
		return nil, err
	}
	if setting.UserClaim != "" {
		allClaims := make(map[string]any)
		if err := c.Claims(&allClaims); err != nil {
			return nil, err
		}

		if username, ok := allClaims[setting.UserClaim].(string); ok {
			// res.Username and autoOnboardUsername both need to be set to create a fallback when mergeUserInfo has not been successfully called.
			// This can for example occur when remote fails and only a local token is available for onboarding.
			// Otherwise the onboard flow only has a fallback when "name" is set in the token, which is not always the case as a custom Username Claim could be configured.
			res.autoOnboardUsername, res.Username = username, username
		} else {
			log.Warningf("OIDC. Failed to recover Username from claim. Claim '%s' is invalid or not a string", setting.UserClaim)
		}
	}
	res.Groups, res.hasGroupClaim = groupsFromClaims(c, setting.GroupsClaim)
	if len(setting.AdminGroup) > 0 {
		if slices.Contains(res.Groups, setting.AdminGroup) {
			res.AdminGroupMember = true
		}
	}
	return res, nil
}

// groupsFromClaims fetches the group name list from claimprovider, such as decoded ID token.
// If the claims does not have the claim defined as k, the second return value will be false, otherwise true
// Some OIDC providers return groups as a single string when user belongs to one group, so we handle both formats
func groupsFromClaims(gp claimsProvider, k string) ([]string, bool) {
	res := make([]string, 0)
	claimMap := make(map[string]any)
	if err := gp.Claims(&claimMap); err != nil {
		log.Errorf("failed to fetch claims, error: %v", err)
		return res, false
	}

	claim, exists := claimMap[k]
	if !exists {
		if len(strings.TrimSpace(k)) > 0 {
			log.Warningf("Unable to get groups from claims, claim key not found: %s", k)
		}
		return res, false
	}

	// Try to handle as array first (multiple groups)
	if g, ok := claim.([]any); ok {
		for _, e := range g {
			s, ok := e.(string)
			if !ok {
				log.Warningf("Element in group list is not string: %v, list: %v", e, g)
				continue
			}
			res = append(res, s)
		}
		return res, true
	}

	// Try to handle as single string (single group)
	if s, ok := claim.(string); ok {
		res = append(res, s)
		return res, true
	}

	log.Warningf("Unable to get groups from claims, claim is neither string nor array: %v, claims: %+v, groups claim key: %s", claim, claimMap, k)
	return res, false
}

type populate func(ctx context.Context, groupNames []string) ([]int, error)

func populateGroupsDB(ctx context.Context, groupNames []string) ([]int, error) {
	// Reached inside the request transaction on every OIDC-authenticated write (#850).
	ctx = orm.ReuseContext(ctx)
	cfg, err := config.OIDCSetting(ctx)
	if err != nil {
		log.Errorf("failed to get OIDC config, error: %v", err)
		return nil, err
	}
	log.Debugf("populateGroupsDB, group filter %v", cfg.GroupFilter)
	return usergroup.Mgr.Populate(ctx, model.UserGroupsFromName(filterGroup(groupNames, cfg.GroupFilter), common.OIDCGroupType))
}

// filterGroup filter group with a regular expression filter
func filterGroup(groupNames []string, filter string) []string {
	if len(filter) == 0 {
		return groupNames
	}
	pattern, err := regexp.Compile(filter)
	if err != nil {
		log.Errorf("failed to filter group, invalid filter %v", filter)
		return groupNames
	}
	result := make([]string, 0)
	for _, name := range groupNames {
		if pattern.MatchString(name) {
			result = append(result, name)
		}
	}
	log.Debugf("filter is %v, result is %v", filter, result)
	return result
}

// InjectGroupsToUser populates the group to DB and inject the group IDs to user model.
// The fourth optional param is for UT only.
func InjectGroupsToUser(ctx context.Context, info *UserInfo, user *models.User, f ...populate) {
	if info == nil || user == nil {
		log.Warningf("user info or user model is nil, skip the func")
		return
	}
	var populateGroups populate
	if len(f) == 0 {
		populateGroups = populateGroupsDB
	} else {
		populateGroups = f[0]
	}
	if gids, err := populateGroups(ctx, info.Groups); err != nil {
		log.Warningf("failed to get group ID, error: %v, skip populating groups", err)
	} else {
		user.GroupIDs = gids
	}
	user.AdminRoleInAuth = info.AdminGroupMember
}

// Conn wraps connection info of an OIDC endpoint
type Conn struct {
	URL        string `json:"url"`
	VerifyCert bool   `json:"verify_cert"`
}

// TestEndpoint tests whether the endpoint is a valid OIDC endpoint.
// The nil return value indicates the success of the test
func TestEndpoint(conn Conn) error {
	// gooidc will try to call the discovery api when creating the provider and that's all we need to check
	ctx := clientCtx(context.Background(), conn.VerifyCert)
	_, err := gooidc.NewProvider(ctx, conn.URL)
	return err
}

// RevokeOIDCRefreshToken revokes an offline session using the refresh token
func RevokeOIDCRefreshToken(revokeURL, refreshToken, clientID, clientSecret string, verifyCert bool) error {
	data := url.Values{}
	data.Set("token", refreshToken)
	data.Set("token_type_hint", "refresh_token")
	req, err := http.NewRequest(http.MethodPost, revokeURL, bytes.NewBufferString(data.Encode()))
	if err != nil {
		return errors.Errorf("failed to create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(clientID, clientSecret)
	client := &http.Client{Timeout: oidcClientTimeout}
	if !verifyCert {
		client.Transport = insecureTransport
	}
	resp, err := client.Do(req)
	if err != nil {
		return errors.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 || resp.StatusCode < 200 {
		return errors.Errorf("logout failed, status: %d", resp.StatusCode)
	}
	return nil
}
