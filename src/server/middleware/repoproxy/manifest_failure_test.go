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
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common/security"
	robotSc "github.com/goharbor/harbor/src/common/security/robot"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/controller/robot"
	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/errors"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	robotModel "github.com/goharbor/harbor/src/pkg/robot/model"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	robottesting "github.com/goharbor/harbor/src/testing/controller/robot"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
)

func TestManifestUpstreamFailure(t *testing.T) {
	const missing, proxied, normal = "missing", 1, 0
	// answers holds the status of each manifest request in turn, the last one repeats; 0 drops the connection
	cases := []struct {
		name       string
		tag        string
		registryID int64
		health     string
		answers    []int
		status     int
		local      bool
		scanner    bool // asked by the scan job's robot, as before it pushes an SBOM
	}{
		{"upstream answers 500", missing, proxied, model.Healthy, []int{500}, 503, false, false},
		{"upstream drops the connection", missing, proxied, model.Healthy, []int{0}, 503, false, false},
		{"upstream fails after the check", missing, proxied, model.Healthy, []int{200, 500}, 503, false, false},
		{"upstream marked unhealthy", missing, proxied, model.Unhealthy, []int{0}, 503, false, false},
		{"stored, upstream answers 500", storedTag, proxied, model.Healthy, []int{500}, 200, true, false},
		{"stored, upstream fails after the check", storedTag, proxied, model.Healthy, []int{200, 500}, 200, true, false},
		{"stored, upstream marked unhealthy", storedTag, proxied, model.Unhealthy, []int{0}, 200, true, false},
		{"upstream has no such image", missing, proxied, model.Healthy, []int{404}, 404, false, false},
		{"upstream wants a login", missing, proxied, model.Healthy, []int{401}, 404, true, false},
		{"upstream refuses access", missing, proxied, model.Healthy, []int{403}, 404, true, false},
		{"upstream limits requests", missing, proxied, model.Healthy, []int{429}, 429, false, false},
		{"upstream itself answers 412", missing, proxied, model.Healthy, []int{412}, 503, false, false},
		{"not a proxy project", missing, normal, model.Healthy, []int{500}, 404, true, false},
		{"SBOM push, upstream answers 500", missing, proxied, model.Healthy, []int{500}, 404, true, true},
		{"SBOM push, upstream fails after the check", missing, proxied, model.Healthy, []int{200, 500}, 404, true, true},
		{"SBOM push, upstream marked unhealthy", missing, proxied, model.Unhealthy, []int{0}, 404, true, true},
	}
	for _, tc := range cases {
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			t.Run(tc.name+" "+method, func(t *testing.T) {
				answers := tc.answers
				upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if !strings.Contains(r.URL.Path, "/manifests/") {
						return
					}
					status := answers[0]
					if len(answers) > 1 {
						answers = answers[1:]
					}
					if status == 0 {
						panic(http.ErrAbortHandler)
					}
					w.WriteHeader(status)
				}))
				defer upstream.Close()

				origProject, origRegistry, origMgr := project.Ctl, registryCtl.Ctl, reg.Mgr
				defer func() { project.Ctl, registryCtl.Ctl, reg.Mgr = origProject, origRegistry, origMgr }()
				projects, registries, mgr := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}
				project.Ctl, registryCtl.Ctl, reg.Mgr = projects, registries, mgr

				rg := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: tc.health}
				testingmock.OnAnything(projects, "GetByName").Return(&proModels.Project{Name: "proxy", RegistryID: tc.registryID}, nil)
				testingmock.OnAnything(registries, "Get").Return(rg, nil)
				testingmock.OnAnything(mgr, "Get").Return(rg, nil)

				served := false
				next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					served = true
					if tc.tag != storedTag {
						w.WriteHeader(http.StatusNotFound)
					}
				})
				art := lib.ArtifactInfo{ProjectName: "proxy", Repository: "proxy/library/app", Reference: tc.tag, Tag: tc.tag}
				req := httptest.NewRequest(method, "/v2/proxy/library/app/manifests/"+tc.tag, nil)
				ctx := lib.WithArtifactInfo(req.Context(), art)
				if tc.scanner {
					origRobot := robot.Ctl
					defer func() { robot.Ctl = origRobot }()
					robots := &robottesting.Controller{}
					robot.Ctl = robots
					scanner := &robot.Robot{Robot: robotModel.Robot{Name: "robot$proxy+scanner-8ec3b47a"}}
					testingmock.OnAnything(robots, "List").Return([]*robot.Robot{scanner}, nil)
					ctx = security.NewContext(ctx, robotSc.NewSecurityContext(scanner))
				}
				rec := httptest.NewRecorder()
				ManifestMiddleware()(next).ServeHTTP(rec, req.WithContext(ctx))

				assert.Equal(t, tc.status, rec.Code)
				assert.Equal(t, tc.local, served, "handed to the local registry")
			})
		}
	}
}

// An adapter that checks content refuses it with its own reason, which must reach the client.
func TestManifestRefusedByTheAdapter(t *testing.T) {
	refused := errors.PreconditionFailedError(errors.New("the chart has another sha256"))
	for tag, want := range map[string]int{"missing": http.StatusPreconditionFailed, storedTag: http.StatusOK} {
		next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
		art := lib.ArtifactInfo{ProjectName: "proxy", Repository: "proxy/library/app", Reference: tag, Tag: tag}
		rec := httptest.NewRecorder()
		require.NoError(t, serveLocalManifest(rec, httptest.NewRequest(http.MethodGet, "/", nil), next, art, refused))
		assert.Equal(t, want, rec.Code, tag)
		assert.Equal(t, tag == "missing", strings.Contains(rec.Body.String(), "another sha256"), tag)
	}
}
