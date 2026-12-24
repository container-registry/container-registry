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

// Package adminpassword blocks the built-in admin until its shipped default password is changed.
package adminpassword

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"sync"

	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/local"
	"github.com/goharbor/harbor/src/common/utils"
	"github.com/goharbor/harbor/src/lib/errors"
	lib_http "github.com/goharbor/harbor/src/lib/http"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/pkg/user"
	"github.com/goharbor/harbor/src/server/middleware"
)

const (
	// DefaultPassword is the admin password Harbor ships with
	DefaultPassword = "Harbor12345"
	adminUserID     = 1
	message         = "the admin password is still the default, change it before using Harbor"
)

type route struct {
	method string
	path   string
}

// allowed lists the only routes the admin may call while the default is set.
var allowed = map[route]bool{
	{http.MethodPut, fmt.Sprintf("/api/v2.0/users/%d/password", adminUserID)}: true,
	{http.MethodGet, "/api/v2.0/users/current"}:                               true,
	{http.MethodGet, "/api/v2.0/systeminfo"}:                                  true,
	{http.MethodGet, "/c/log_out"}:                                            true,
	{http.MethodPost, "/c/login"}:                                             true,
}

// checker reports whether the stored admin password is the shipped default.
type checker struct {
	mgr user.Manager

	mu     sync.Mutex
	salt   string
	hash   string
	result bool
}

func (c *checker) isDefault(ctx context.Context) (bool, error) {
	u, err := c.mgr.Get(ctx, adminUserID)
	if err != nil {
		return false, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// pbkdf2 is slow, so compare once per stored hash
	if u.Salt != c.salt || u.Password != c.hash {
		c.salt, c.hash = u.Salt, u.Password
		c.result = u.Salt != "" && utils.Encrypt(DefaultPassword, u.Salt, u.PasswordVersion) == u.Password
	}
	return c.result, nil
}

// Middleware refuses the built-in admin, except the allowed routes, while it uses the default password.
func Middleware(skippers ...middleware.Skipper) func(http.Handler) http.Handler {
	return newMiddleware(user.Mgr, skippers...)
}

func newMiddleware(mgr user.Manager, skippers ...middleware.Skipper) func(http.Handler) http.Handler {
	c := &checker{mgr: mgr}
	return middleware.New(func(w http.ResponseWriter, r *http.Request, next http.Handler) {
		if !isAdmin(r.Context()) || allowed[route{r.Method, path.Clean(r.URL.EscapedPath())}] {
			next.ServeHTTP(w, r)
			return
		}
		isDefault, err := c.isDefault(r.Context())
		if err != nil {
			log.G(r.Context()).Errorf("failed to check the admin password: %v", err)
			lib_http.SendError(w, errors.UnknownError(err).WithMessage("failed to check the admin password"))
			return
		}
		if isDefault {
			lib_http.SendError(w, errors.New(nil).WithCode(errors.PasswordChangeRequiredCode).WithMessage(message))
			return
		}
		next.ServeHTTP(w, r)
	}, skippers...)
}

func isAdmin(ctx context.Context) bool {
	sc, ok := security.FromContext(ctx)
	if !ok || sc.Name() != local.ContextName {
		return false
	}
	l, ok := sc.(*local.SecurityContext)
	return ok && l.User() != nil && l.User().UserID == adminUserID
}
