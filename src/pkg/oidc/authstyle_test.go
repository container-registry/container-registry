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
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/encrypt"
	_ "github.com/goharbor/harbor/src/pkg/config/inmemory"
)

func TestPreferredAuthStyle(t *testing.T) {
	for name, tc := range map[string]struct {
		methods any
		authURL string
		want    oauth2.AuthStyle
	}{
		"basic and post":  {[]string{"client_secret_basic", "client_secret_post"}, "", oauth2.AuthStyleInHeader},
		"basic only":      {[]string{"client_secret_basic", "private_key_jwt"}, "", oauth2.AuthStyleInHeader},
		"post only":       {[]string{"client_secret_post"}, "", oauth2.AuthStyleInParams},
		"not advertised":  {nil, "", oauth2.AuthStyleInHeader},
		"no secret style": {[]string{"private_key_jwt"}, "", oauth2.AuthStyleInHeader},
		"google":          {[]string{"client_secret_post", "client_secret_basic"}, "https://accounts.google.com/o/oauth2/v2/auth", oauth2.AuthStyleInParams},
	} {
		t.Run(name, func(t *testing.T) {
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				authURL := tc.authURL
				if authURL == "" {
					authURL = srv.URL + "/authorize"
				}
				doc := map[string]any{
					"issuer":                 srv.URL,
					"authorization_endpoint": authURL,
					"token_endpoint":         srv.URL + "/token",
					"jwks_uri":               srv.URL + "/jwks",
				}
				if tc.methods != nil {
					doc["token_endpoint_auth_methods_supported"] = tc.methods
				}
				_ = json.NewEncoder(w).Encode(doc)
			}))
			defer srv.Close()

			p, err := gooidc.NewProvider(context.Background(), srv.URL)
			require.NoError(t, err)
			assert.Equal(t, tc.want, preferredAuthStyle(p))
		})
	}
}

// tokenServer is a token endpoint that answers each style with the given status and error code, 200 being a token.
type tokenServer struct {
	*httptest.Server
	header, params tokenAnswer
	styles         []string
}

type tokenAnswer struct {
	status int
	code   string
}

func newTokenServer(t *testing.T, header, params tokenAnswer) *tokenServer {
	t.Helper()
	old := authStyle.Swap(nil)
	t.Cleanup(func() { authStyle.Store(old) })
	s := &tokenServer{header: header, params: params}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer, style := s.params, "params"
		if _, _, ok := r.BasicAuth(); ok {
			answer, style = s.header, "header"
		}
		s.styles = append(s.styles, style)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(answer.status)
		if answer.status == http.StatusOK {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "a", "token_type": "Bearer", "expires_in": 60})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"error": answer.code})
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *tokenServer) refresh() error {
	conf := &oauth2.Config{ClientID: "c", ClientSecret: "s", Endpoint: oauth2.Endpoint{TokenURL: s.URL, AuthStyle: oauth2.AuthStyleInHeader}}
	_, err := requestToken(conf, func(c *oauth2.Config) (*oauth2.Token, error) {
		return c.TokenSource(context.Background(), &oauth2.Token{RefreshToken: "r"}).Token()
	})
	return err
}

var (
	accepted      = tokenAnswer{http.StatusOK, ""}
	invalidClient = tokenAnswer{http.StatusUnauthorized, "invalid_client"}
	invalidGrant  = tokenAnswer{http.StatusBadRequest, "invalid_grant"}
	unavailable   = tokenAnswer{http.StatusServiceUnavailable, ""}
)

func TestRequestTokenFallsBackFromPreferredStyle(t *testing.T) {
	// some servers answer a request without client_id in the body with a code other than invalid_client
	for _, refused := range []tokenAnswer{invalidClient, {http.StatusBadRequest, "invalid_request"}} {
		s := newTokenServer(t, refused, accepted)
		require.NoError(t, s.refresh())
		require.NoError(t, s.refresh())
		assert.Equal(t, []string{"header", "params", "params"}, s.styles, "the style that worked must be reused")
	}
}

func TestRequestTokenFollowsChangedClientMethod(t *testing.T) {
	for _, refused := range []tokenAnswer{invalidClient, {http.StatusBadRequest, "unauthorized_client"}, {http.StatusBadRequest, "invalid_request"}} {
		s := newTokenServer(t, accepted, refused)
		require.NoError(t, s.refresh())
		s.header, s.params = refused, accepted
		require.NoError(t, s.refresh(), "the client was switched to the other method at the IdP")
		require.NoError(t, s.refresh())
		assert.Equal(t, []string{"header", "header", "params", "params"}, s.styles)
	}
}

func TestRequestTokenReportsRejectionFromEitherStyle(t *testing.T) {
	assert.True(t, isTokenRejected(newTokenServer(t, invalidGrant, invalidClient).refresh()))
	assert.True(t, isTokenRejected(newTokenServer(t, invalidClient, invalidGrant).refresh()))
	assert.True(t, isTransient(newTokenServer(t, invalidGrant, unavailable).refresh()))
	assert.False(t, isTokenRejected(newTokenServer(t, invalidClient, invalidClient).refresh()))
}

func TestRequestTokenTriesOneStyleWhenTheOtherCannotHelp(t *testing.T) {
	s := newTokenServer(t, unavailable, accepted)
	assert.True(t, isTransient(s.refresh()))
	assert.Equal(t, []string{"header"}, s.styles)

	s = newTokenServer(t, accepted, accepted)
	require.NoError(t, s.refresh())
	for _, rejected := range []tokenAnswer{invalidGrant, {http.StatusUnauthorized, "invalid_grant"}} {
		s.header, s.styles = rejected, nil
		assert.True(t, isTokenRejected(s.refresh()))
		assert.Equal(t, []string{"header"}, s.styles)
	}
}

func TestTokenRequestsUseAuthStyle(t *testing.T) {
	for name, tc := range map[string]struct {
		methods   []string
		wantBasic int
	}{
		// only the first token request may probe the header style
		"basic and post": {[]string{"client_secret_basic", "client_secret_post"}, 1},
		"post only":      {[]string{"client_secret_post"}, 0},
	} {
		t.Run(name, func(t *testing.T) { testTokenRequestsUseAuthStyle(t, tc.methods, tc.wantBasic) })
	}
}

func testTokenRequestsUseAuthStyle(t *testing.T, methods []string, wantBasic int) {
	oldDelay := refreshRetryDelay
	refreshRetryDelay = 0
	t.Cleanup(func() { refreshRetryDelay = oldDelay })
	var basic, post int
	unavailable := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path != "/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                                srv.URL,
				"authorization_endpoint":                srv.URL + "/authorize",
				"token_endpoint":                        srv.URL + "/token",
				"jwks_uri":                              srv.URL + "/jwks",
				"token_endpoint_auth_methods_supported": methods,
			})
			return
		}
		require.NoError(t, r.ParseForm())
		// the Harbor client is registered for client_secret_post
		if _, _, ok := r.BasicAuth(); ok {
			basic++
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
			return
		}
		post++
		if unavailable {
			unavailable = false
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "a", "token_type": "Bearer", "expires_in": 60, "id_token": "i"})
	}))
	defer srv.Close()

	// the settings of the db-tagged TestMain, so tests running after this one see the same configuration
	config.InitWithSettings(map[string]any{
		common.OIDCName:         "test",
		common.OIDCEndpoint:     "https://accounts.google.com",
		common.OIDCVerifyCert:   "true",
		common.OIDCScope:        "openid, profile, offline_access",
		common.OIDCClientID:     "client",
		common.OIDCClientSecret: "secret",
		common.ExtEndpoint:      "https://harbor.test",
	}, &encrypt.PresetKeyProvider{Key: "naa4JtarA1Zsc3uY"})
	p, err := gooidc.NewProvider(context.Background(), srv.URL)
	require.NoError(t, err)
	oldInstance, oldTime := provider.instance.Load(), provider.creationTime
	provider.instance.Store(p)
	provider.creationTime = time.Now()
	oldStyle := authStyle.Swap(nil)
	t.Cleanup(func() {
		if oldInstance != nil {
			provider.instance.Store(oldInstance)
		}
		provider.creationTime = oldTime
		authStyle.Store(oldStyle)
	})

	ctx := context.Background()
	for range 2 {
		_, err := refreshToken(ctx, &Token{Token: oauth2.Token{RefreshToken: "r"}})
		require.NoError(t, err)
	}
	_, err = ExchangeToken(ctx, "code", "")
	require.NoError(t, err)
	assert.Equal(t, wantBasic, basic)
	assert.Equal(t, 3, post)

	unavailable = true
	_, err = ExchangeToken(ctx, "code", "")
	require.NoError(t, err, "one failure of the IdP's gateway must not fail a login")
	assert.Equal(t, 5, post)
}
