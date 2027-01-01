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
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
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

// refused is the answer to the client when the upstream refuses the login.
const refused = `{"errors":[{"code":"SERVICE_UNAVAILABLE","message":"the login to the upstream registry was refused"}]}` + "\n"

func TestBlobGetUpstreamFailure(t *testing.T) {
	const uncached = "sha256:uncached"
	answer := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if strings.Contains(r.URL.Path, "/blobs/") {
				w.WriteHeader(status)
				_, _ = io.WriteString(w, "upstream detail")
			}
		}
	}
	tokenService := func(status int) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/token" {
				w.WriteHeader(status)
				_, _ = io.WriteString(w, "upstream detail")
				return
			}
			w.Header().Set("Www-Authenticate", `Bearer realm="http://`+r.Host+`/token",service="upstream"`)
			w.WriteHeader(http.StatusUnauthorized)
		}
	}
	storage := httptest.NewServer(answer(http.StatusForbidden))
	defer storage.Close()
	redirect := func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/blobs/") {
			http.Redirect(w, r, storage.URL+"/blobs/signed", http.StatusTemporaryRedirect)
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
		head     bool
	}{
		{"upstream answers 500", uncached, model.Healthy, answer(http.StatusInternalServerError), http.StatusServiceUnavailable, false, false},
		{"upstream drops the connection", uncached, model.Healthy, reset, http.StatusServiceUnavailable, false, false},
		{"upstream drops the body", uncached, model.Healthy, noBody, http.StatusServiceUnavailable, false, false},
		{"upstream marked unhealthy", uncached, model.Unhealthy, reset, http.StatusServiceUnavailable, false, false},
		{"cached blob, upstream marked unhealthy", cachedBlob, model.Unhealthy, reset, http.StatusOK, true, false},
		{"upstream has no such blob", uncached, model.Healthy, answer(http.StatusNotFound), http.StatusNotFound, false, false},
		{"upstream wants a login, 401", uncached, model.Healthy, answer(http.StatusUnauthorized), http.StatusServiceUnavailable, false, false},
		{"upstream refuses access, 403", uncached, model.Healthy, answer(http.StatusForbidden), http.StatusServiceUnavailable, false, false},
		{"token service refuses the login, 401", uncached, model.Healthy, tokenService(http.StatusUnauthorized), http.StatusServiceUnavailable, false, false},
		{"token service refuses access, 403", uncached, model.Healthy, tokenService(http.StatusForbidden), http.StatusServiceUnavailable, false, false},
		{"storage behind the upstream answers 403", uncached, model.Healthy, redirect, http.StatusForbidden, false, false},
		{"upstream limits requests", uncached, model.Healthy, answer(http.StatusTooManyRequests), http.StatusTooManyRequests, false, false},
		{"HEAD, upstream wants a login, 401", uncached, model.Healthy, answer(http.StatusUnauthorized), http.StatusNotFound, false, true},
		{"HEAD, upstream refuses access, 403", uncached, model.Healthy, answer(http.StatusForbidden), http.StatusNotFound, false, true},
		{"HEAD, token service refuses the login, 401", uncached, model.Healthy, tokenService(http.StatusUnauthorized), http.StatusNotFound, false, true},
		{"HEAD, token service refuses access, 403", uncached, model.Healthy, tokenService(http.StatusForbidden), http.StatusNotFound, false, true},
		{"HEAD, storage behind the upstream answers 403", uncached, model.Healthy, redirect, http.StatusForbidden, false, true},
		{"HEAD, upstream answers 500", uncached, model.Healthy, answer(http.StatusInternalServerError), http.StatusServiceUnavailable, false, true},
		{"HEAD, upstream drops the connection", uncached, model.Healthy, reset, http.StatusServiceUnavailable, false, true},
		{"HEAD, upstream marked unhealthy", uncached, model.Unhealthy, reset, http.StatusServiceUnavailable, false, true},
		{"HEAD, upstream limits requests", uncached, model.Healthy, answer(http.StatusTooManyRequests), http.StatusTooManyRequests, false, true},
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
			method := http.MethodGet
			if tc.head {
				method = http.MethodHead
			}
			req := httptest.NewRequest(method, "/v2/proxy/library/app/blobs/"+tc.digest, nil)
			_, upstreamStatus, checkLog := strings.Cut(tc.name, ", 40")
			var logs bytes.Buffer
			if checkLog {
				log.DefaultLogger().SetOutput(&logs)
				defer log.DefaultLogger().SetOutput(os.Stdout)
			}
			rec := httptest.NewRecorder()
			BlobGetMiddleware()(next).ServeHTTP(rec, req.WithContext(lib.WithArtifactInfo(req.Context(), art)))

			waitForCacheFill(t)

			assert.Equal(t, tc.status, rec.Code)
			assert.Equal(t, tc.local, served, "served from the local registry")
			if checkLog {
				if tc.head {
					assert.Empty(t, rec.Body.String())
				} else {
					assert.Equal(t, refused, rec.Body.String())
				}
				assert.Equal(t, 1, strings.Count(logs.String(), "[WARNING]"), logs.String())
				assert.Contains(t, logs.String(), "the upstream refused the blob proxy/library/app@"+uncached+": http status code: 40"+upstreamStatus)
				assert.NotContains(t, logs.String(), "upstream detail")
			}
		})
	}
}

// The upstream client sets no deadline per request and its timeout counts in minutes, so a wait that
// never ends is tested with the error net/http returns for it, which must stay a 503 for HEAD and GET.
func TestUpstreamBlobErrorTimeout(t *testing.T) {
	stuck := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer stuck.Close()
	for _, method := range []string{http.MethodHead, http.MethodGet} {
		req, err := http.NewRequest(method, stuck.URL, nil)
		require.NoError(t, err)
		_, err = (&http.Client{Timeout: 50 * time.Millisecond}).Do(req)
		var netErr net.Error
		require.ErrorAs(t, err, &netErr)
		require.True(t, netErr.Timeout())

		got := upstreamBlobError(err)
		assert.False(t, errors.As(got, new(refusedError)), method)
		assert.True(t, liberrors.IsErr(got, liberrors.ServiceUnavailableCode), method)
	}
}

// waitForCacheFill waits for the background cache fill, which logs, before the next case changes the log output.
func waitForCacheFill(t *testing.T) {
	t.Helper()
	require.Eventually(t, func() bool {
		stacks := make([]byte, 1<<20)
		return !bytes.Contains(stacks[:runtime.Stack(stacks, true)], []byte("proxy.GoCacheFill"))
	}, 10*time.Second, time.Millisecond)
}
