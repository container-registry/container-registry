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
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common/security"
	robotSc "github.com/goharbor/harbor/src/common/security/robot"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/controller/robot"
	"github.com/goharbor/harbor/src/lib"
	libCache "github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/log"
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

func TestReferrersUpstreamFailure(t *testing.T) {
	const cachedIndex = `{"schemaVersion":2,"manifests":[{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:01","size":1}]}`
	const localIndex = `{"manifests":[]}`
	const refused = `{"errors":[{"code":"SERVICE_UNAVAILABLE","message":"the login to the upstream registry was refused"}]}` + "\n"
	dig := "sha256:" + strings.Repeat("c", 64)
	status := func(code int) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(code)
		}
	}
	body := func(s string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, s) }
	}
	reset := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }

	// api answers the referrers API of the upstream, tag its fallback tag, or its token service if api is nil
	cases := []struct {
		name       string
		api, tag   http.HandlerFunc
		health     string
		cached     bool
		scanner    bool // asked by the scan job's robot while it pushes an SBOM
		status     int
		retryAfter string
		body       string
		reference  string // the local handler answers 400 if it is no digest
	}{
		{"429", status(429), nil, model.Healthy, false, false, 429, "7", "", dig},
		{"429, index cached", status(429), nil, model.Healthy, true, false, 429, "7", "", dig},
		{"429 on the fallback tag", status(404), status(429), model.Healthy, false, false, 429, "7", "", dig},
		{"500", status(500), nil, model.Healthy, false, false, 503, "", "", dig},
		{"500 on the fallback tag", status(404), status(500), model.Healthy, false, false, 503, "", "", dig},
		{"connection dropped", reset, nil, model.Healthy, false, false, 503, "", "", dig},
		{"answer cut", body(`{"manifests":[`), nil, model.Healthy, false, false, 503, "", "", dig},
		{"marked unhealthy", reset, nil, model.Unhealthy, false, false, 503, "", "", dig},
		{"500, index cached", status(500), nil, model.Healthy, true, false, 200, "", cachedIndex, dig},
		{"connection dropped, index cached", reset, nil, model.Healthy, true, false, 200, "", cachedIndex, dig},
		{"marked unhealthy, index cached", reset, nil, model.Unhealthy, true, false, 200, "", cachedIndex, dig},
		{"SBOM push, 429", status(429), nil, model.Healthy, false, true, 200, "", localIndex, dig},
		{"SBOM push, 500", status(500), nil, model.Healthy, false, true, 200, "", localIndex, dig},
		{"SBOM push, marked unhealthy", reset, nil, model.Unhealthy, false, true, 200, "", localIndex, dig},
		{"SBOM push, 500, index cached", status(500), nil, model.Healthy, true, true, 200, "", localIndex, dig},
		{"SBOM push, marked unhealthy, index cached", reset, nil, model.Unhealthy, true, true, 200, "", localIndex, dig},
		{"no referrers API, 400", status(400), nil, model.Healthy, false, false, 200, "", localIndex, dig},
		{"no referrers API, 405", status(405), nil, model.Healthy, false, false, 200, "", localIndex, dig},
		{"no referrers API, 501", status(501), nil, model.Healthy, false, false, 200, "", localIndex, dig},
		{"no referrers API, 200 with an empty body", body(""), nil, model.Healthy, false, false, 200, "", localIndex, dig},
		{"no referrers API, reference is no digest", status(404), nil, model.Healthy, false, false, 200, "", localIndex, "latest"},
		{"no referrers API, 200 with a web page", body("<html>"), nil, model.Healthy, false, false, 200, "", localIndex, dig},
		{"401", status(401), nil, model.Healthy, false, false, 503, "", refused, dig},
		{"403", status(403), nil, model.Healthy, false, false, 503, "", refused, dig},
		{"401 on the fallback tag", status(404), status(401), model.Healthy, false, false, 503, "", refused, dig},
		{"403 on the fallback tag", status(404), status(403), model.Healthy, false, false, 503, "", refused, dig},
		{"401 of the token service", nil, status(401), model.Healthy, false, false, 503, "", refused, dig},
		{"403 of the token service", nil, status(403), model.Healthy, false, false, 503, "", refused, dig},
		{"401 of the token service, index cached", nil, status(401), model.Healthy, true, false, 200, "", cachedIndex, dig},
		{"401, index cached", status(401), nil, model.Healthy, true, false, 200, "", cachedIndex, dig},
		{"403, index cached", status(403), nil, model.Healthy, true, false, 200, "", cachedIndex, dig},
		{"SBOM push, 401", status(401), nil, model.Healthy, false, true, 200, "", localIndex, dig},
		{"SBOM push, 403", status(403), nil, model.Healthy, false, true, 200, "", localIndex, dig},
	}
	require.NoError(t, libCache.Initialize(libCache.Memory, ""))
	setLocalReferrers(t, "")
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case tc.api == nil && r.URL.Path == "/token":
					tc.tag(w, r)
				case tc.api == nil:
					w.Header().Set("Www-Authenticate", `Bearer realm="http://`+r.Host+`/token",service="upstream"`)
					w.WriteHeader(http.StatusUnauthorized)
				case strings.Contains(r.URL.Path, "/referrers/"):
					tc.api(w, r)
				case strings.Contains(r.URL.Path, "/manifests/"):
					tc.tag(w, r)
				}
			}))
			defer upstream.Close()

			origProject, origRegistry, origMgr, origRobot := project.Ctl, registryCtl.Ctl, reg.Mgr, robot.Ctl
			defer func() {
				project.Ctl, registryCtl.Ctl, reg.Mgr, robot.Ctl = origProject, origRegistry, origMgr, origRobot
			}()
			projects, registries, mgr, robots := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}, &robottesting.Controller{}
			project.Ctl, registryCtl.Ctl, reg.Mgr, robot.Ctl = projects, registries, mgr, robots

			rg := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: tc.health}
			testingmock.OnAnything(projects, "GetByName").Return(&proModels.Project{
				Name: "proxy", RegistryID: 1, Metadata: map[string]string{proModels.ProMetaProxyReferrerAPI: "true"},
			}, nil)
			testingmock.OnAnything(registries, "Get").Return(rg, nil)
			testingmock.OnAnything(mgr, "Get").Return(rg, nil)

			repo := fmt.Sprintf("proxy/library/failure%d", i) // the index cache is shared by all cases
			req := httptest.NewRequest(http.MethodGet, "/v2/"+repo+"/referrers/"+tc.reference, nil)
			ctx := lib.WithArtifactInfo(req.Context(), lib.ArtifactInfo{ProjectName: "proxy", Repository: repo, Reference: tc.reference, Digest: tc.reference})
			if tc.scanner {
				scanner := &robot.Robot{Robot: robotModel.Robot{Name: "robot$proxy+scanner-8ec3b47a"}}
				testingmock.OnAnything(robots, "List").Return([]*robot.Robot{scanner}, nil)
				ctx = security.NewContext(ctx, robotSc.NewSecurityContext(scanner))
			}
			if tc.cached {
				require.NoError(t, libCache.Default().Save(ctx, referrerCacheKey(req.URL.RequestURI()), referrerCache{Content: []byte(cachedIndex), SavedAt: time.Now().Add(-2 * time.Hour)}))
			}
			var logs bytes.Buffer
			log.DefaultLogger().SetOutput(&logs)
			defer log.DefaultLogger().SetOutput(os.Stdout)
			rec := httptest.NewRecorder()
			ProxyReferrerMiddleware()(body(localIndex)).ServeHTTP(rec, req.WithContext(ctx))

			assert.Equal(t, tc.status, rec.Code)
			assert.Equal(t, tc.retryAfter, rec.Header().Get("Retry-After"))
			if tc.body != "" {
				assert.Equal(t, tc.body, rec.Body.String())
			}
			if tc.body == refused {
				assert.Equal(t, 1, strings.Count(logs.String(), "[WARNING]"), logs.String())
				assert.Regexp(t, "the upstream refused the referrers of "+repo+"@"+dig+": http status code: "+tc.name[:3], logs.String())
			}
			if tc.body == cachedIndex {
				assert.Equal(t, 1, strings.Count(logs.String(), "[WARNING]"), logs.String())
				assert.Regexp(t, "serving the cached referrers of "+repo+"@"+dig+", age 2h0m[0-9]+s, as the upstream failed: .*(500|401|403|EOF|unhealthy)", logs.String())
			}
		})
	}
}
