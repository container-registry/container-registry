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

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"
)

func TestTokenAuthStyle(t *testing.T) {
	for name, tc := range map[string]struct {
		methods any
		authURL string
		want    oauth2.AuthStyle
	}{
		"basic and post":  {[]string{"client_secret_basic", "client_secret_post"}, "", oauth2.AuthStyleInHeader},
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
