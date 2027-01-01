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
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/config"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	_ "github.com/goharbor/harbor/src/pkg/reg/adapter/native"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	artifacttesting "github.com/goharbor/harbor/src/testing/controller/artifact"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
)

// storedTag is the only reference the local side holds.
const storedTag = "stored"

// The proxy controller is built once per process, so its local side has to exist before any test runs.
func init() {
	local := httptest.NewServer(http.NotFoundHandler())
	config.DefaultMgr().Set(context.Background(), common.CoreLocalURL, local.URL)
	if got := config.LocalCoreURL(); got != local.URL {
		panic("the test would talk to a foreign local registry: " + got)
	}
	artifacts := &artifacttesting.Controller{}
	testingmock.OnAnything(artifacts, "GetByReference").Return(
		func(_ context.Context, _, reference string, _ *artifact.Option) (*artifact.Artifact, error) {
			if reference == storedTag {
				return &artifact.Artifact{}, nil
			}
			return nil, liberrors.NotFoundError(nil)
		})
	artifact.Ctl = artifacts
}

func TestUpstreamRateLimitKeepsRetryAfter(t *testing.T) {
	const dig = "sha256:uncached"
	for _, tc := range []struct {
		name, method, path, retryAfter string
		middleware                     func(http.Handler) http.Handler
	}{
		{"blob", http.MethodGet, "/blobs/", "120", BlobGetMiddleware()},
		{"manifest GET", http.MethodGet, "/manifests/", "120", ManifestMiddleware()},
		{"manifest HEAD", http.MethodHead, "/manifests/", "Wed, 21 Oct 2026 07:28:00 GMT", ManifestMiddleware()},
		{"upstream sends none", http.MethodGet, "/manifests/", "", ManifestMiddleware()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v2/" {
					return
				}
				if tc.retryAfter != "" {
					w.Header().Set("Retry-After", tc.retryAfter)
				}
				w.WriteHeader(http.StatusTooManyRequests)
			}))
			defer upstream.Close()

			origProject, origRegistry, origMgr := project.Ctl, registryCtl.Ctl, reg.Mgr
			defer func() { project.Ctl, registryCtl.Ctl, reg.Mgr = origProject, origRegistry, origMgr }()
			projects, registries, mgr := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}
			project.Ctl, registryCtl.Ctl, reg.Mgr = projects, registries, mgr

			rg := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: model.Healthy}
			testingmock.OnAnything(projects, "GetByName").Return(&proModels.Project{Name: "proxy", RegistryID: 1}, nil)
			testingmock.OnAnything(registries, "Get").Return(rg, nil)
			testingmock.OnAnything(mgr, "Get").Return(rg, nil)

			art := lib.ArtifactInfo{ProjectName: "proxy", Repository: "proxy/library/app", Reference: dig, Digest: dig}
			req := httptest.NewRequest(tc.method, "/v2/proxy/library/app"+tc.path+dig, nil)
			rec := httptest.NewRecorder()
			tc.middleware(http.NotFoundHandler()).ServeHTTP(rec, req.WithContext(lib.WithArtifactInfo(req.Context(), art)))

			assert.Equal(t, http.StatusTooManyRequests, rec.Code)
			assert.Equal(t, tc.retryAfter, rec.Header().Get("Retry-After"))
		})
	}
}
