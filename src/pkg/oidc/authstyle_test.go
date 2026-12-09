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

func TestTokenAuthStyle(t *testing.T) {
	for name, tc := range map[string]struct {
		methods any
		authURL string
		want    oauth2.AuthStyle
	}{
		"basic and post":  {[]string{"client_secret_basic", "client_secret_post"}, "", oauth2.AuthStyleAutoDetect},
		"basic only":      {[]string{"client_secret_basic", "private_key_jwt"}, "", oauth2.AuthStyleInHeader},
		"post only":       {[]string{"client_secret_post"}, "", oauth2.AuthStyleInParams},
		"not advertised":  {nil, "", oauth2.AuthStyleAutoDetect},
		"no secret style": {[]string{"private_key_jwt"}, "", oauth2.AuthStyleAutoDetect},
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
			assert.Equal(t, tc.want, tokenAuthStyle(p))
		})
	}
}

func TestOauthConfCacheLearnsAuthStyle(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		require.NoError(t, r.ParseForm())
		// a client registered for client_secret_post: credentials in the header are refused
		if _, _, ok := r.BasicAuth(); ok || r.PostForm.Get("client_secret") != "s" {
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_client"})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "a", "token_type": "Bearer", "expires_in": 60})
	}))
	defer srv.Close()

	cache := &oauthConfCache{}
	newConf := func() *oauth2.Config {
		return cache.get(&oauth2.Config{ClientID: "c", ClientSecret: "s", Endpoint: oauth2.Endpoint{TokenURL: srv.URL}})
	}
	for range 2 {
		_, err := newConf().TokenSource(context.Background(), &oauth2.Token{RefreshToken: "r"}).Token()
		require.NoError(t, err)
	}
	assert.Equal(t, 3, requests, "the style learned by the first refresh must be reused")

	first := newConf()
	assert.Same(t, first, newConf())
	changed := cache.get(&oauth2.Config{ClientID: "c", ClientSecret: "other", Endpoint: oauth2.Endpoint{TokenURL: srv.URL}})
	assert.NotSame(t, first, changed)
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
	var basic, post int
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
	oldConfs := oauthConfs
	oauthConfs = &oauthConfCache{}
	t.Cleanup(func() {
		if oldInstance != nil {
			provider.instance.Store(oldInstance)
		}
		provider.creationTime, oauthConfs = oldTime, oldConfs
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
}
