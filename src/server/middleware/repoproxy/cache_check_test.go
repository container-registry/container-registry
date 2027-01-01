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
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/local"
	"github.com/goharbor/harbor/src/common/security/proxycachesecret"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
)

func TestBlobHeadCacheCheck(t *testing.T) {
	origProject, origRegistry := project.Ctl, registryCtl.Ctl
	defer func() { project.Ctl, registryCtl.Ctl = origProject, origRegistry }()
	projects, registries := &projecttesting.Controller{}, &registrytesting.Controller{}
	project.Ctl, registryCtl.Ctl = projects, registries
	testingmock.OnAnything(projects, "GetByName").Return(&proModels.Project{Name: "proxy", RegistryID: 1,
		Metadata: map[string]string{proModels.ProMetaProxyCacheFilterPattern: "library/**"}}, nil)
	testingmock.OnAnything(registries, "Get").Return(&model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry}, nil)

	verified := proxycachesecret.NewSecurityContext("proxy/other/app")
	for _, tc := range []struct {
		name, repository, authorization string
		sc                              security.Context
		served                          bool
	}{
		{"verified secret", "proxy/other/app", "Proxy-Cache-Secret s", verified, true},
		{"unverified secret, repository in the filter", "proxy/library/app", "Proxy-Cache-Secret s", local.NewSecurityContext(nil), true},
		{"unverified secret, repository not in the filter", "proxy/other/app", "Proxy-Cache-Secret s", local.NewSecurityContext(nil), false},
		{"no secret, repository not in the filter", "proxy/other/app", "", local.NewSecurityContext(nil), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			served := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { served = true })
			req := httptest.NewRequest(http.MethodHead, "/v2/"+tc.repository+"/blobs/sha256:unknown", nil)
			req.Header.Set("Authorization", tc.authorization)
			ctx := security.NewContext(req.Context(), tc.sc)
			ctx = lib.WithArtifactInfo(ctx, lib.ArtifactInfo{ProjectName: "proxy", Repository: tc.repository, Digest: "sha256:unknown"})
			rec := httptest.NewRecorder()
			BlobGetMiddleware()(next).ServeHTTP(rec, req.WithContext(ctx))

			assert.Equal(t, tc.served, served, "answered from the cache without asking it first")
			if !tc.served {
				assert.Equal(t, http.StatusNotFound, rec.Code)
			}
		})
	}
}
