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

package repoproxy

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	_ "github.com/goharbor/harbor/src/pkg/reg/adapter/native"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
)

// cachedBlob is the one blob the local registry of TestMain has.
const cachedBlob = "sha256:cached"

func TestBlobGetUpstreamFailure(t *testing.T) {
	const uncached = "sha256:uncached"
	answer := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "/blobs/") {
				w.WriteHeader(status)
			}
		}
	}
	reset := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	noBody := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/blobs/") {
			w.Header().Set("Content-Length", "10")
			w.WriteHeader(http.StatusOK)
			_ = http.NewResponseController(w).Flush()
			panic(http.ErrAbortHandler)
		}
	}

	cases := []struct {
		name     string
		digest   string
		health   string
		upstream http.HandlerFunc
		status   int
		local    bool
	}{
		{"upstream answers 500", uncached, model.Healthy, answer(http.StatusInternalServerError), http.StatusServiceUnavailable, false},
		{"upstream drops the connection", uncached, model.Healthy, reset, http.StatusServiceUnavailable, false},
		{"upstream drops the body", uncached, model.Healthy, noBody, http.StatusServiceUnavailable, false},
		{"upstream marked unhealthy", uncached, model.Unhealthy, reset, http.StatusServiceUnavailable, false},
		{"cached blob, upstream marked unhealthy", cachedBlob, model.Unhealthy, reset, http.StatusOK, true},
		{"upstream has no such blob", uncached, model.Healthy, answer(http.StatusNotFound), http.StatusNotFound, false},
		{"upstream wants a login", uncached, model.Healthy, answer(http.StatusUnauthorized), http.StatusUnauthorized, false},
		{"upstream limits requests", uncached, model.Healthy, answer(http.StatusTooManyRequests), http.StatusTooManyRequests, false},
		{"upstream refuses access", uncached, model.Healthy, answer(http.StatusForbidden), http.StatusForbidden, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(tc.upstream)
			defer upstream.Close()

			origProject, origRegistry, origMgr := project.Ctl, registryCtl.Ctl, reg.Mgr
			defer func() { project.Ctl, registryCtl.Ctl, reg.Mgr = origProject, origRegistry, origMgr }()
			projects, registries, mgr := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}
			project.Ctl, registryCtl.Ctl, reg.Mgr = projects, registries, mgr

			rg := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: tc.health}
			testingmock.OnAnything(projects, "GetByName").Return(&proModels.Project{Name: "proxy", RegistryID: 1}, nil)
			testingmock.OnAnything(registries, "Get").Return(rg, nil)
			testingmock.OnAnything(mgr, "Get").Return(rg, nil)

			served := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				served = true
				if !strings.HasSuffix(r.URL.Path, cachedBlob) {
					w.WriteHeader(http.StatusNotFound)
				}
			})
			art := lib.ArtifactInfo{ProjectName: "proxy", Repository: "proxy/library/app", Digest: tc.digest}
			req := httptest.NewRequest(http.MethodGet, "/v2/proxy/library/app/blobs/"+tc.digest, nil)
			rec := httptest.NewRecorder()
			BlobGetMiddleware()(next).ServeHTTP(rec, req.WithContext(lib.WithArtifactInfo(req.Context(), art)))

			assert.Equal(t, tc.status, rec.Code)
			assert.Equal(t, tc.local, served, "served from the local registry")
		})
	}
}
