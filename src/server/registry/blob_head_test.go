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
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/beego/beego/v2/server/web"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/proxycachesecret"
	"github.com/goharbor/harbor/src/controller/blob"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/errors"
	blobmodels "github.com/goharbor/harbor/src/pkg/blob/models"
	projectmodels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	_ "github.com/goharbor/harbor/src/pkg/reg/adapter/native"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	"github.com/goharbor/harbor/src/server/middleware/artifactinfo"
	securitytesting "github.com/goharbor/harbor/src/testing/common/security"
	blobtesting "github.com/goharbor/harbor/src/testing/controller/blob"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	"github.com/goharbor/harbor/src/testing/mock"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
)

// localCore answers the cache checks of the proxy controller through the routes of this package, as core does.
// The controller keeps the first address it sees, so the server lives as long as the process.
var localCore = sync.OnceValue(func() string {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cacheChecks.Add(1) > maxCacheChecks {
			w.WriteHeader(http.StatusNotFound) // ends the loop of a HEAD that asks itself
			return
		}
		if as := refusedAs.Load(); as != nil {
			serveAs(w, r, *as)
			return
		}
		localCacheCheck(w, r)
	})).URL
})

const maxCacheChecks = 5

var (
	cacheChecks atomic.Int32
	// refusedAs is who a cache check counts as when core no longer accepts its secret
	refusedAs atomic.Pointer[security.Context]
)

func localCacheCheck(w http.ResponseWriter, r *http.Request) {
	serveAs(w, r, proxycachesecret.NewSecurityContext("proxy/library/app"))
}

func serveAs(w http.ResponseWriter, r *http.Request, sc security.Context) {
	artifactinfo.Middleware()(web.BeeApp.Handlers).ServeHTTP(w, r.WithContext(security.NewContext(r.Context(), sc)))
}

func TestBlobHeadRoute(t *testing.T) {
	cached, uncached := "sha256:"+strings.Repeat("a", 64), "sha256:"+strings.Repeat("b", 64)

	user := &securitytesting.Context{}
	mock.OnAnything(user, "Can").Return(true)
	user.On("IsAuthenticated").Return(true)
	user.On("GetUsername").Return("user")

	origCore := config.LocalCoreURL()
	t.Cleanup(func() { config.DefaultMgr().Set(context.Background(), common.CoreLocalURL, origCore) })
	config.DefaultMgr().Set(context.Background(), common.CoreLocalURL, localCore())
	require.Equal(t, localCore(), config.LocalCoreURL())

	answer := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }
	}
	reset := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	hasBlob := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "10")
		_, _ = w.Write([]byte("0123456789"))
	}
	chunked := func(w http.ResponseWriter, _ *http.Request) {
		_ = http.NewResponseController(w).Flush()
		_, _ = w.Write([]byte("0123456789"))
	}
	split := func(head, get http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead {
				head(w, r)
				return
			}
			get(w, r)
		}
	}
	storage := httptest.NewServer(split(answer(http.StatusForbidden), hasBlob))
	defer storage.Close()
	redirect := func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, storage.URL+"/signed-for-get", http.StatusTemporaryRedirect)
	}
	none, head, headGet := "", "HEAD ", "HEAD GET "
	unknown := "?" // the HTTP client may ask again on a new connection

	cases := []struct {
		name       string
		cacheFill  bool
		registryID int64
		digest     string
		health     string
		upstream   http.HandlerFunc
		status     int
		length     string
		asked      string // methods of the blob requests to the upstream
	}{
		{"upstream answers 500", false, 1, uncached, model.Healthy, answer(http.StatusInternalServerError), http.StatusServiceUnavailable, "", head},
		{"upstream drops the connection", false, 1, uncached, model.Healthy, reset, http.StatusServiceUnavailable, "", unknown},
		{"upstream marked unhealthy", false, 1, uncached, model.Unhealthy, hasBlob, http.StatusServiceUnavailable, "", none},
		{"upstream has no such blob", false, 1, uncached, model.Healthy, answer(http.StatusNotFound), http.StatusNotFound, "", head},
		{"upstream wants a login", false, 1, uncached, model.Healthy, answer(http.StatusUnauthorized), http.StatusServiceUnavailable, "", head},
		{"upstream refuses access", false, 1, uncached, model.Healthy, answer(http.StatusForbidden), http.StatusServiceUnavailable, "", head},
		{"upstream limits requests", false, 1, uncached, model.Healthy, answer(http.StatusTooManyRequests), http.StatusTooManyRequests, "", head},
		{"upstream has the blob", false, 1, uncached, model.Healthy, hasBlob, http.StatusOK, "10", head},
		{"only GET tells the size", false, 1, uncached, model.Healthy, split(chunked, hasBlob), http.StatusOK, "10", headGet},
		{"upstream refuses HEAD with 405", false, 1, uncached, model.Healthy, split(answer(http.StatusMethodNotAllowed), hasBlob), http.StatusOK, "10", headGet},
		{"upstream refuses HEAD with 501", false, 1, uncached, model.Healthy, split(answer(http.StatusNotImplemented), hasBlob), http.StatusOK, "10", headGet},
		{"storage behind the upstream refuses HEAD with 403", false, 1, uncached, model.Healthy, redirect, http.StatusOK, "10", headGet},
		{"upstream refuses HEAD and fails on GET", false, 1, uncached, model.Healthy, split(answer(http.StatusMethodNotAllowed), answer(http.StatusInternalServerError)), http.StatusServiceUnavailable, "", headGet},
		{"upstream does not tell the size", false, 1, uncached, model.Healthy, chunked, http.StatusOK, "", headGet},
		{"cached blob", false, 1, cached, model.Healthy, reset, http.StatusOK, "7", none},
		{"cached blob, upstream marked unhealthy", false, 1, cached, model.Unhealthy, reset, http.StatusOK, "7", none},
		{"cache fill looks for the blob in the cache only", true, 1, uncached, model.Healthy, hasBlob, http.StatusNotFound, "", none},
		{"cache check with an expired secret", false, 1, uncached, model.Healthy, hasBlob, http.StatusOK, "10", head},
		{"project without upstream", false, 0, uncached, model.Healthy, hasBlob, http.StatusNotFound, "", none},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var mu sync.Mutex
			asked := ""
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.Contains(r.URL.Path, "/blobs/") {
					mu.Lock()
					asked += r.Method + " "
					mu.Unlock()
					tc.upstream(w, r)
				}
			}))
			defer upstream.Close()

			origApp, origBackend := web.BeeApp, proxy
			origProject, origRegistry, origMgr, origBlob := project.Ctl, registryCtl.Ctl, reg.Mgr, blob.Ctl
			defer func() {
				web.BeeApp, proxy = origApp, origBackend
				project.Ctl, registryCtl.Ctl, reg.Mgr, blob.Ctl = origProject, origRegistry, origMgr, origBlob
			}()
			projects, registries, mgr, blobs := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}, &blobtesting.Controller{}
			project.Ctl, registryCtl.Ctl, reg.Mgr, blob.Ctl = projects, registries, mgr, blobs

			p := &projectmodels.Project{ProjectID: 1, Name: "proxy", RegistryID: tc.registryID}
			rg := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: tc.health}
			mock.OnAnything(projects, "Get").Return(p, nil)
			mock.OnAnything(projects, "GetByName").Return(p, nil)
			mock.OnAnything(registries, "Get").Return(rg, nil)
			mock.OnAnything(mgr, "Get").Return(rg, nil)
			blobs.On("Get", mock.Anything, cached).Return(&blobmodels.Blob{Digest: cached, Status: blobmodels.StatusNone, UpdateTime: time.Now()}, nil)
			blobs.On("Get", mock.Anything, uncached).Return(nil, errors.NotFoundError(nil))

			web.BeeApp = web.NewHttpSever()
			proxy = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Header().Set("Content-Length", "7") })
			RegisterRoutes()

			req := httptest.NewRequest(http.MethodHead, "/v2/proxy/library/app/blobs/"+tc.digest, nil)
			req.Header.Set("Authorization", "Bearer token")
			cacheChecks.Store(0)
			if tc.name == "cache check with an expired secret" {
				anyone := security.Context(user)
				refusedAs.Store(&anyone)
				defer refusedAs.Store(nil)
			}
			rec := httptest.NewRecorder()
			if tc.cacheFill {
				localCacheCheck(rec, req)
			} else {
				serveAs(rec, req, user)
			}

			assert.Equal(t, tc.status, rec.Code)
			assert.LessOrEqual(t, cacheChecks.Load(), int32(1), "cache checks")
			mu.Lock()
			defer mu.Unlock()
			if tc.asked != unknown {
				assert.Equal(t, tc.asked, asked, "blob requests to the upstream")
			}
			if tc.status == http.StatusOK {
				assert.Equal(t, tc.length, rec.Header().Get("Content-Length"))
			}
		})
	}
}
