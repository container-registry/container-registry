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

package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	commonhttp "github.com/goharbor/harbor/src/common/http"
	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/log"

	"golang.org/x/sync/singleflight"
)

var proxy = newProxy()

type cachedToken struct {
	token   string
	expires time.Time
}

var tokenCache struct {
	mu   sync.RWMutex
	data map[string]*cachedToken
}

// tokenCacheMaxEntries bounds the number of cached tokens. Overridden in tests.
var tokenCacheMaxEntries = 1024

func init() {
	tokenCache.data = make(map[string]*cachedToken)
}

var tokenFetchGroup singleflight.Group

var detectedAuthType atomic.Value

// Override in tests to control the HTTP client used for registry probe.
var probeHTTPClient = defaultProbeClient()

// Override in tests to control the HTTP client used for token exchange.
var exchangeHTTPClient = defaultProbeClient()

func defaultProbeClient() *http.Client {
	return &http.Client{
		Timeout:   10 * time.Second,
		Transport: commonhttp.GetHTTPTransport(),
	}
}

// Override in tests to control the token service endpoint.
var getTokenServiceURL = func() string {
	return config.InternalTokenServiceEndpoint()
}

// proxyAuthError carries the status code that should be returned to the
// client when proxy authentication fails closed.
type proxyAuthError struct {
	status int
	msg    string
}

func (e *proxyAuthError) Error() string {
	return e.msg
}

type tokenExchangeStatusError struct {
	status int
}

func (e *tokenExchangeStatusError) Error() string {
	return fmt.Sprintf("token service returned %d for basic auth exchange", e.status)
}

type proxyAuthErrorContextKey struct{}

// authErrorRoundTripper aborts the upstream request when authentication
// failed in the director, so ReverseProxy can report the error through its
// ErrorHandler instead of forwarding unauthenticated traffic.
type authErrorRoundTripper struct {
	base http.RoundTripper
}

func (t *authErrorRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	if err, ok := r.Context().Value(proxyAuthErrorContextKey{}).(*proxyAuthError); ok && err != nil {
		return nil, err
	}
	return t.base.RoundTrip(r)
}

func newProxy() http.Handler {
	regURL, _ := config.RegistryURL()
	return newProxyForURL(regURL)
}

func newProxyForURL(regURL string) http.Handler {
	target, err := url.Parse(regURL)
	if err != nil {
		panic(fmt.Sprintf("failed to parse URL of registry: %v", err))
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxy.Transport = &authErrorRoundTripper{base: commonhttp.GetHTTPTransport()}
	proxy.Director = authDirector(proxy.Director)
	proxy.ErrorHandler = func(w http.ResponseWriter, _ *http.Request, err error) {
		var authErr *proxyAuthError
		if errors.As(err, &authErr) {
			http.Error(w, authErr.Error(), authErr.status)
			return
		}
		log.Errorf("registry proxy error: %v", err)
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
	}
	return proxy
}

// authDirector returns a Director that authenticates to the upstream registry.
// If the request has Bearer auth (from the user's token), it passes through.
// If the request has Basic auth (username:password from docker login), it
// exchanges it for a Bearer token via the token service before forwarding,
// since the upstream registry uses token-based auth. If that exchange fails,
// the request is rejected instead of falling back to shared credentials.
// Requests without client auth, and all requests to a basic-auth registry,
// use the shared registry credential.
func authDirector(d func(*http.Request)) func(*http.Request) {
	return func(r *http.Request) {
		d(r)
		if r == nil {
			return
		}
		if err := authenticateRequest(r); err != nil {
			path := ""
			if r.URL != nil {
				path = r.URL.Path
			}
			log.Warningf("registry proxy authentication failed for %s %s: %v", r.Method, path, err)
			r.Header.Del("Authorization")
			*r = *r.WithContext(context.WithValue(r.Context(), proxyAuthErrorContextKey{}, err))
		}
	}
}

func authenticateRequest(r *http.Request) error {
	if r == nil {
		return nil
	}
	auth := r.Header.Get("Authorization")
	if detectRegistryAuthType() == "token" {
		if auth == "" {
			if tk := getRegistryToken(r); tk != "" {
				r.Header.Set("Authorization", "Bearer "+tk)
				return nil
			}
			u, p := config.RegistryCredential()
			r.SetBasicAuth(u, p)
			return nil
		}
		if hasAuthScheme(auth, "bearer") {
			return nil
		}
		if hasAuthScheme(auth, "basic") {
			tk, err := exchangeBasicForToken(r, auth)
			if err != nil {
				var statusErr *tokenExchangeStatusError
				if errors.As(err, &statusErr) && (statusErr.status == http.StatusUnauthorized || statusErr.status == http.StatusForbidden) {
					return &proxyAuthError{status: http.StatusUnauthorized, msg: "registry authentication failed"}
				}
				return &proxyAuthError{status: http.StatusBadGateway, msg: "registry token exchange failed"}
			}
			r.Header.Set("Authorization", "Bearer "+tk)
			return nil
		}
		return &proxyAuthError{status: http.StatusUnauthorized, msg: "unsupported registry authentication scheme"}
	}
	u, p := config.RegistryCredential()
	r.SetBasicAuth(u, p)
	return nil
}

func hasAuthScheme(header, scheme string) bool {
	header = strings.TrimSpace(header)
	if len(header) < len(scheme) {
		return false
	}
	if !strings.EqualFold(header[:len(scheme)], scheme) {
		return false
	}
	if len(header) == len(scheme) {
		return true
	}
	switch header[len(scheme)] {
	case ' ', '\t':
		return true
	default:
		return false
	}
}

func isValidToken(token string) bool {
	if token == "" {
		return false
	}
	for _, r := range token {
		if r <= ' ' || r == 0x7f || unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func tokenServiceURL(scope string) string {
	tokenURL := fmt.Sprintf("%s?service=harbor-registry", getTokenServiceURL())
	if scope != "" {
		tokenURL += "&scope=" + url.QueryEscape(scope)
	}
	return tokenURL
}

// exchangeBasicForToken sends the Basic auth credentials to the token service
// and returns a Bearer token scoped to the request's repository.
func exchangeBasicForToken(r *http.Request, basicAuth string) (string, error) {
	tokenURL := tokenServiceURL(scopeFromRequest(r))
	req, err := http.NewRequest(http.MethodGet, tokenURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}
	req.Header.Set("Authorization", basicAuth)
	resp, err := exchangeHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to exchange basic auth for token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", &tokenExchangeStatusError{status: resp.StatusCode}
	}
	var tokenResp struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}
	if !isValidToken(tokenResp.Token) {
		return "", fmt.Errorf("token service returned invalid token")
	}
	return tokenResp.Token, nil
}

// detectRegistryAuthType probes the upstream registry to determine which
// authentication scheme it expects (bearer token or basic auth). It first
// tries basic auth with the shared registry credential; if the registry
// responds with a Bearer challenge it returns "token". Only definitive probe
// results are cached; inconclusive probes return "basic" for the current
// request and are retried on the next request.
func detectRegistryAuthType() string {
	if v := detectedAuthType.Load(); v != nil {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}

	authType, err := probeRegistry()
	if err != nil {
		log.Warningf("registry auth probe inconclusive: %v, using basic auth for this request", err)
		return "basic"
	}

	detectedAuthType.Store(authType)
	return authType
}

// probeRegistry makes a request to the registry's /v2/ endpoint with the
// shared registry credential as basic auth. It returns "token" for a 401
// response with a Bearer challenge and "basic" for a 401 response with a
// Basic challenge. Any other response is inconclusive and returns an error.
func probeRegistry() (string, error) {
	regURL, err := config.RegistryURL()
	if err != nil {
		return "", fmt.Errorf("failed to get registry URL: %w", err)
	}

	req, err := http.NewRequest(http.MethodGet, strings.TrimSuffix(regURL, "/")+"/v2/", nil)
	if err != nil {
		return "", fmt.Errorf("failed to create probe request: %w", err)
	}
	u, p := config.RegistryCredential()
	if u != "" {
		req.SetBasicAuth(u, p)
	}

	resp, err := probeHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to probe registry: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		wwwAuth := resp.Header.Get("Www-Authenticate")
		switch {
		case hasAuthScheme(wwwAuth, "bearer"):
			return "token", nil
		case hasAuthScheme(wwwAuth, "basic"):
			return "basic", nil
		default:
			return "", fmt.Errorf("registry probe returned 401 without a supported authentication challenge")
		}
	}
	return "", fmt.Errorf("registry probe returned unexpected status %d", resp.StatusCode)
}

func getCachedToken(scope string) (string, bool) {
	tokenCache.mu.RLock()
	defer tokenCache.mu.RUnlock()
	cached, ok := tokenCache.data[scope]
	if !ok || cached == nil || !isValidToken(cached.token) || !time.Now().Before(cached.expires) {
		return "", false
	}
	return cached.token, true
}

func storeCachedToken(scope, token string, expires time.Time) {
	if !isValidToken(token) || !expires.After(time.Now()) {
		return
	}
	tokenCache.mu.Lock()
	defer tokenCache.mu.Unlock()

	now := time.Now()
	for key, cached := range tokenCache.data {
		if cached == nil || !isValidToken(cached.token) || !cached.expires.After(now) {
			delete(tokenCache.data, key)
		}
	}

	if tokenCacheMaxEntries <= 0 {
		return
	}
	if _, exists := tokenCache.data[scope]; !exists {
		for len(tokenCache.data) >= tokenCacheMaxEntries {
			var evictKey string
			var evictExpires time.Time
			first := true
			for key, cached := range tokenCache.data {
				if first || cached.expires.Before(evictExpires) {
					evictKey, evictExpires, first = key, cached.expires, false
				}
			}
			if first {
				break
			}
			delete(tokenCache.data, evictKey)
		}
	}
	tokenCache.data[scope] = &cachedToken{
		token:   token,
		expires: expires,
	}
}

// getRegistryToken obtains a bearer token for the upstream registry by
// exchanging the shared registry credential with Harbor's /service/token
// endpoint. The token is cached per scope until shortly before it expires,
// per the expires_in returned by the token service.
// Uses singleflight to coordinate concurrent requests for the same scope,
// preventing stampede to the token service on cache miss.
func getRegistryToken(r *http.Request) string {
	scope := scopeFromRequest(r)
	if tk, ok := getCachedToken(scope); ok {
		return tk
	}

	result, err, _ := tokenFetchGroup.Do(scope, func() (interface{}, error) {
		if tk, ok := getCachedToken(scope); ok {
			return tk, nil
		}

		tokenURL := tokenServiceURL(scope)

		req, err := http.NewRequest(http.MethodGet, tokenURL, nil)
		if err != nil {
			log.Warningf("failed to create token request: %v", err)
			return "", nil
		}

		username, password := config.RegistryCredential()
		if username != "" && password != "" {
			req.SetBasicAuth(username, password)
		}

		resp, err := exchangeHTTPClient.Do(req)
		if err != nil {
			log.Warningf("failed to get registry token: %v", err)
			return "", nil
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			log.Warningf("token service returned status %d", resp.StatusCode)
			return "", nil
		}

		var tokenResp struct {
			Token     string `json:"token"`
			ExpiresIn int    `json:"expires_in"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
			log.Warningf("failed to decode token response: %v", err)
			return "", nil
		}
		if !isValidToken(tokenResp.Token) {
			log.Warningf("token service returned invalid token")
			return "", nil
		}

		expiresIn := tokenResp.ExpiresIn
		if expiresIn <= 0 {
			expiresIn = 60
		}
		const refreshMargin = 10 * time.Second
		ttl := time.Duration(expiresIn)*time.Second - refreshMargin
		if ttl <= 0 {
			ttl = time.Duration(expiresIn) * time.Second
		}

		storeCachedToken(scope, tokenResp.Token, time.Now().Add(ttl))
		return tokenResp.Token, nil
	})

	if err != nil {
		return ""
	}
	return result.(string)
}

// registryOperationSegments are the path segments that mark the end of the
// repository name and the start of the registry operation, per the
// distribution/OCI API spec (manifests, blobs, blobs/uploads, tags,
// referrers).
var registryOperationSegments = map[string]bool{
	"manifests": true,
	"blobs":     true,
	"tags":      true,
	"referrers": true,
}

func scopeActionsForMethod(method string) string {
	switch method {
	case http.MethodGet, http.MethodHead:
		return "pull"
	case http.MethodPost, http.MethodPatch, http.MethodPut:
		return "pull,push"
	case http.MethodDelete:
		return "delete"
	default:
		return ""
	}
}

// scopeFromRequest extracts the Docker registry scope from the request path
// and derives the requested actions from the HTTP method. The repository name
// is everything between "/v2/" and the operation segment, so nested
// repository names (e.g. project/app/subimage) are preserved in full rather
// than truncated to two path components. For a GET to
// /v2/library/nginx/manifests/latest it returns repository:library/nginx:pull.
// The catalog endpoint uses registry:catalog:*, and unrecognized paths yield
// no scope instead of a wildcard repository scope.
func scopeFromRequest(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	path := r.URL.Path
	if lib.V2CatalogURLRe.MatchString(path) {
		switch r.Method {
		case http.MethodGet, http.MethodHead:
			return "registry:catalog:*"
		default:
			return ""
		}
	}
	if !strings.HasPrefix(path, "/v2/") {
		return ""
	}
	segments := strings.Split(strings.TrimPrefix(path, "/v2/"), "/")
	// Scan from the right for the operation segment, since a repository name
	// component can itself legally be "manifests", "blobs", or "tags" (e.g.
	// myorg/manifests/app); the actual operation is always the rightmost
	// match, adjacent to the trailing reference/digest/uuid component.
	opIndex := -1
	for i := len(segments) - 1; i > 0; i-- {
		// Every recognized operation is followed by a reference, digest, or
		// upload UUID, so a match in the trailing segment is part of the
		// repository name, not the operation itself.
		if registryOperationSegments[segments[i]] && i < len(segments)-1 {
			opIndex = i
			break
		}
	}
	if opIndex <= 0 {
		return ""
	}
	actions := scopeActionsForMethod(r.Method)
	if actions == "" {
		return ""
	}
	return fmt.Sprintf("repository:%s:%s", strings.Join(segments[:opIndex], "/"), actions)
}
