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

package adminpassword

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/goharbor/harbor/src/common/models"
	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/local"
	robotsec "github.com/goharbor/harbor/src/common/security/robot"
	"github.com/goharbor/harbor/src/common/utils"
	"github.com/goharbor/harbor/src/controller/robot"
	"github.com/goharbor/harbor/src/pkg/robot/model"
	usertesting "github.com/goharbor/harbor/src/testing/pkg/user"
)

func storedAdmin(password string) *models.User {
	salt := utils.GenerateRandomString()
	return &models.User{
		UserID:          adminUserID,
		Username:        "admin",
		Salt:            salt,
		Password:        utils.Encrypt(password, salt, utils.PBKDF2SHA256),
		PasswordVersion: utils.PBKDF2SHA256,
	}
}

func fresh(context.Context) (bool, error)    { return true, nil }
func upgraded(context.Context) (bool, error) { return false, nil }

func serve(t *testing.T, mgr *usertesting.Manager, sc security.Context, method, url string) *httptest.ResponseRecorder {
	t.Helper()
	return serveInstall(t, mgr, fresh, sc, method, url)
}

func serveInstall(t *testing.T, mgr *usertesting.Manager, newInstall func(context.Context) (bool, error), sc security.Context, method, url string) *httptest.ResponseRecorder {
	t.Helper()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	req := httptest.NewRequest(method, url, nil)
	if sc != nil {
		req = req.WithContext(security.NewContext(req.Context(), sc))
	}
	rec := httptest.NewRecorder()
	newMiddleware(mgr, newInstall)(next).ServeHTTP(rec, req)
	return rec
}

func adminCtx() security.Context {
	return local.NewSecurityContext(&models.User{UserID: adminUserID, Username: "admin", SysAdminFlag: true})
}

func TestRefusesAdminWithDefaultPassword(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin(DefaultPassword), nil)

	for _, c := range []struct{ method, url string }{
		{http.MethodGet, "/api/v2.0/projects"},
		{http.MethodPost, "/api/v2.0/users"},
		{http.MethodPut, "/api/v2.0/configurations"},
		{http.MethodGet, "/service/token?service=harbor-registry"},
		{http.MethodGet, "/v2/library/busybox/manifests/latest"},
		{http.MethodPut, "/api/v2.0/users/2/password"},
		{http.MethodPut, "/api/v2.0/users/01/password"},
		{http.MethodGet, "/api/v2.0/users/current/permissions"},
	} {
		rec := serve(t, mgr, adminCtx(), c.method, c.url)
		assert.Equal(t, http.StatusForbidden, rec.Code, "%s %s", c.method, c.url)
		assert.True(t, strings.Contains(rec.Body.String(), "PASSWORD_CHANGE_REQUIRED"), rec.Body.String())
	}
}

func TestAllowsPasswordChangeRoutes(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin(DefaultPassword), nil)

	for _, c := range []struct{ method, url string }{
		{http.MethodPut, fmt.Sprintf("/api/v2.0/users/%d/password", adminUserID)},
		{http.MethodGet, "/api/v2.0/users/current"},
		{http.MethodGet, "/api/v2.0/systeminfo"},
		{http.MethodGet, "/c/log_out"},
		{http.MethodPost, "/c/login"},
	} {
		rec := serve(t, mgr, adminCtx(), c.method, c.url)
		assert.Equal(t, http.StatusOK, rec.Code, "%s %s", c.method, c.url)
	}
	mgr.AssertNotCalled(t, "Get", mock.Anything, mock.Anything)
}

func TestAllowsAdminWithChangedPassword(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin("Changed12345"), nil)

	rec := serve(t, mgr, adminCtx(), http.MethodGet, "/api/v2.0/projects")
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestUpgradedInstallKeepsDefaultPassword(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin(DefaultPassword), nil)

	for _, url := range []string{"/api/v2.0/projects", "/service/token?service=harbor-registry", "/v2/library/busybox/manifests/latest"} {
		rec := serveInstall(t, mgr, upgraded, adminCtx(), http.MethodGet, url)
		assert.Equal(t, http.StatusOK, rec.Code, url)
	}
}

func TestMarkerLookupFailureIsNotCached(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin(DefaultPassword), nil)
	c := &checker{mgr: mgr, newInstall: func(context.Context) (bool, error) { return false, fmt.Errorf("db down") }}
	_, err := c.mustChange(t.Context())
	assert.Error(t, err)

	c.newInstall = fresh
	got, err := c.mustChange(t.Context())
	assert.NoError(t, err)
	assert.True(t, got)
}

func TestOtherCallersUnaffected(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin(DefaultPassword), nil)

	others := map[string]security.Context{
		"anonymous":  nil,
		"other user": local.NewSecurityContext(&models.User{UserID: 2, Username: "alice", SysAdminFlag: true}),
		"robot":      robotsec.NewSecurityContext(&robot.Robot{Robot: model.Robot{ID: 1, Name: "robot$ci"}}),
	}
	for name, sc := range others {
		rec := serve(t, mgr, sc, http.MethodGet, "/api/v2.0/projects")
		assert.Equal(t, http.StatusOK, rec.Code, name)
	}
	mgr.AssertNotCalled(t, "Get", mock.Anything, mock.Anything)
}

func TestFailsClosedWhenLookupFails(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(nil, fmt.Errorf("db down"))

	rec := serve(t, mgr, adminCtx(), http.MethodGet, "/api/v2.0/projects")
	assert.Equal(t, http.StatusInternalServerError, rec.Code)
}

func TestRechecksAfterPasswordChange(t *testing.T) {
	mgr := &usertesting.Manager{}
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin(DefaultPassword), nil).Once()
	mgr.On("Get", mock.Anything, adminUserID).Return(storedAdmin("Changed12345"), nil).Once()

	m := newMiddleware(mgr, fresh)
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	codes := []int{}
	for range 2 {
		req := httptest.NewRequest(http.MethodGet, "/api/v2.0/projects", nil)
		req = req.WithContext(security.NewContext(req.Context(), adminCtx()))
		rec := httptest.NewRecorder()
		m(next).ServeHTTP(rec, req)
		codes = append(codes, rec.Code)
	}
	assert.Equal(t, []int{http.StatusForbidden, http.StatusOK}, codes)
}
