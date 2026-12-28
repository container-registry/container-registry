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
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib"
	libCache "github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/config"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	_ "github.com/goharbor/harbor/src/pkg/reg/adapter/native"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
)

// pushed receives every blob a cache fill stores in the local registry.
var pushed = make(chan string, 1)

// TestMain points the package at its own local registry, which has only cachedBlob. The proxy controller is
// created once per process and keeps the first address, by default a port that others may use.
func TestMain(m *testing.M) {
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			w.Header().Set("Location", "/upload")
			w.WriteHeader(http.StatusAccepted)
		case http.MethodPut:
			b, err := io.ReadAll(r.Body)
			if err != nil {
				return // the upstream dropped the body
			}
			pushed <- string(b)
			w.WriteHeader(http.StatusCreated)
		default:
			if !strings.HasSuffix(r.URL.Path, cachedBlob) {
				w.WriteHeader(http.StatusNotFound)
			}
		}
	}))
	config.DefaultMgr().Set(context.Background(), common.CoreLocalURL, local.URL)
	if got := config.LocalCoreURL(); got != local.URL {
		panic("the local registry address is " + got)
	}
	os.Exit(m.Run())
}

func TestBlobGetMiddlewareRange(t *testing.T) {
	const dig = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	blob := []byte("0123456789")
	withRange := func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(blob))
	}

	cases := []struct {
		name             string
		header           map[string]string
		upstream         http.HandlerFunc
		wantCode         int
		wantContentRange string
		wantBody         string
	}{
		{
			name: "no range", upstream: withRange,
			wantCode: http.StatusOK, wantBody: "0123456789",
		},
		{
			name: "resume", header: map[string]string{"Range": "bytes=4-"}, upstream: withRange,
			wantCode: http.StatusPartialContent, wantContentRange: "bytes 4-9/10", wantBody: "456789",
		},
		{
			name: "closed range", header: map[string]string{"Range": "bytes=0-1"}, upstream: withRange,
			wantCode: http.StatusPartialContent, wantContentRange: "bytes 0-1/10", wantBody: "01",
		},
		{
			name: "range unit in capitals", header: map[string]string{"Range": "Bytes=0-1"}, upstream: withRange,
			wantCode: http.StatusPartialContent, wantContentRange: "bytes 0-1/10", wantBody: "01",
		},
		{
			name: "upstream sends a part without Content-Length", header: map[string]string{"Range": "bytes=4-"},
			upstream: func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") != "" {
					w.Header().Set("Content-Range", "bytes 4-9/10")
					w.WriteHeader(http.StatusPartialContent)
					w.(http.Flusher).Flush()
					_, _ = w.Write(blob[4:])
					return
				}
				_, _ = w.Write(blob)
			},
			wantCode: http.StatusPartialContent, wantContentRange: "bytes 4-9/10", wantBody: "456789",
		},
		{
			name: "several ranges get the whole blob", header: map[string]string{"Range": "bytes=0-1,4-5"}, upstream: withRange,
			wantCode: http.StatusOK, wantBody: "0123456789",
		},
		{
			name: "conditional range gets the whole blob", header: map[string]string{"Range": "bytes=4-", "If-Range": `"other"`}, upstream: withRange,
			wantCode: http.StatusOK, wantBody: "0123456789",
		},
		{
			name: "unknown range unit gets the whole blob", header: map[string]string{"Range": "items=0-1"}, upstream: withRange,
			wantCode: http.StatusOK, wantBody: "0123456789",
		},
		{
			name: "upstream ignores the range", header: map[string]string{"Range": "bytes=4-"},
			upstream: func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(blob) },
			wantCode: http.StatusOK, wantBody: "0123456789",
		},
		{
			name: "range past the end", header: map[string]string{"Range": "bytes=10-"}, upstream: withRange,
			wantCode: http.StatusRequestedRangeNotSatisfiable,
		},
		{
			name: "upstream sends a part without saying which", header: map[string]string{"Range": "bytes=4-"},
			upstream: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write(blob[4:])
			},
			wantCode: http.StatusServiceUnavailable,
		},
	}

	origProjectCtl, origRegistryCtl, origRegMgr := project.Ctl, registryCtl.Ctl, reg.Mgr
	defer func() { project.Ctl, registryCtl.Ctl, reg.Mgr = origProjectCtl, origRegistryCtl, origRegMgr }()
	require.NoError(t, libCache.Initialize(libCache.Memory, ""))
	for i, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			repo := fmt.Sprintf("app%d", i) // the cache fill runs once per repository and digest
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/v2/"+repo+"/blobs/"+dig {
					tt.upstream(w, r)
				}
			}))
			defer upstream.Close()

			row := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: model.Healthy}
			projectCtl, regCtl, regMgr := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}
			testingmock.OnAnything(projectCtl, "GetByName").Return(&proModels.Project{ProjectID: 1, Name: "proxy", RegistryID: 1}, nil)
			testingmock.OnAnything(regCtl, "Get").Return(row, nil)
			testingmock.OnAnything(regMgr, "Get").Return(row, nil)
			project.Ctl, registryCtl.Ctl, reg.Mgr = projectCtl, regCtl, regMgr

			req := httptest.NewRequest(http.MethodGet, "/v2/proxy/"+repo+"/blobs/"+dig, nil)
			for k, v := range tt.header {
				req.Header.Set(k, v)
			}
			art := lib.ArtifactInfo{ProjectName: "proxy", Repository: "proxy/" + repo, Reference: dig, Digest: dig}
			rec := httptest.NewRecorder()
			BlobGetMiddleware()(http.NotFoundHandler()).ServeHTTP(rec, req.WithContext(lib.WithArtifactInfo(req.Context(), art)))

			require.Equal(t, tt.wantCode, rec.Code)
			require.Equal(t, tt.wantContentRange, rec.Header().Get("Content-Range"))
			if tt.wantBody != "" {
				require.Equal(t, tt.wantBody, rec.Body.String())
				require.Equal(t, dig, rec.Header().Get("Docker-Content-Digest"))
				select {
				case got := <-pushed:
					require.Equal(t, string(blob), got, "the cache fill stores the whole blob")
				case <-time.After(5 * time.Second):
					t.Fatal("the cache fill pushed nothing")
				}
			}
		})
	}
}
