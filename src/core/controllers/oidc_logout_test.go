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

package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/beego/beego/v2/server/web"
	beegocontext "github.com/beego/beego/v2/server/web/context"
	"github.com/beego/beego/v2/server/web/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/lib/config"
	_ "github.com/goharbor/harbor/src/pkg/config/inmemory"
	"github.com/goharbor/harbor/src/pkg/oidc"
)

// logout runs RedirectLogout for a session that holds idToken, with the IdP at endpoint.
func logout(t *testing.T, endpoint, idToken string) *httptest.ResponseRecorder {
	t.Helper()
	config.InitWithSettings(map[string]any{
		common.AUTHMode:       common.OIDCAuth,
		common.ExtEndpoint:    "https://harbor.example.com",
		common.OIDCEndpoint:   endpoint,
		common.OIDCVerifyCert: "true",
		common.OIDCLogout:     "true",
	})
	oldSessions := web.GlobalSessions
	t.Cleanup(func() { web.GlobalSessions = oldSessions })
	var err error
	web.GlobalSessions, err = session.NewManager("memory", &session.ManagerConfig{CookieName: config.SessionCookieName, Gclifetime: 60})
	require.NoError(t, err)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, common.OIDCLoginoutPath, nil)
	ctx := beegocontext.NewContext()
	ctx.Reset(w, r)
	ctx.Input.CruSession, err = web.GlobalSessions.SessionStart(w, r)
	require.NoError(t, err)
	oc := &OIDCController{}
	oc.Init(ctx, "OIDCController", "RedirectLogout", oc)
	token, err := json.Marshal(oidc.Token{RawIDToken: idToken})
	require.NoError(t, err)
	require.NoError(t, oc.SetSession(tokenKey, token))
	oc.RedirectLogout()
	return w
}

func newIdP(t *testing.T, status int, endSession string) *httptest.Server {
	t.Helper()
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprintf(w, `{"issuer":%q,"end_session_endpoint":%q}`, s.URL, endSession)
	}))
	t.Cleanup(s.Close)
	return s
}

func TestRedirectLogoutEndsIdPSession(t *testing.T) {
	idp := newIdP(t, http.StatusOK, "https://idp.example.com/logout")
	w := logout(t, idp.URL, "raw-id-token")

	assert.Equal(t, http.StatusFound, w.Code)
	got, err := url.Parse(w.Header().Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "https://idp.example.com/logout", got.Scheme+"://"+got.Host+got.Path)
	assert.Equal(t, "raw-id-token", got.Query().Get("id_token_hint"))
	assert.Equal(t, "https://harbor.example.com/account/sign-in", got.Query().Get("post_logout_redirect_uri"))
}

func TestRedirectLogoutFallsBackToSignIn(t *testing.T) {
	for name, idp := range map[string]*httptest.Server{
		"IdP unavailable":         newIdP(t, http.StatusServiceUnavailable, ""),
		"no end session endpoint": newIdP(t, http.StatusOK, ""),
	} {
		t.Run(name, func(t *testing.T) {
			w := logout(t, idp.URL, "raw-id-token")
			assert.Equal(t, http.StatusFound, w.Code)
			assert.Equal(t, "/account/sign-in", w.Header().Get("Location"))
		})
	}
}
