//  Copyright Project Harbor Authors
//
//  Licensed under the Apache License, Version 2.0 (the "License");
//  you may not use this file except in compliance with the License.
//  You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
//  Unless required by applicable law or agreed to in writing, software
//  distributed under the License is distributed on an "AS IS" BASIS,
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//  See the License for the specific language governing permissions and
//  limitations under the License.

package repoproxy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	beegocontext "github.com/beego/beego/v2/server/web/context"
	"github.com/docker/distribution"
	"github.com/docker/distribution/manifest/manifestlist"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/proxycachesecret"
	robotSc "github.com/goharbor/harbor/src/common/security/robot"
	securitySecret "github.com/goharbor/harbor/src/common/security/secret"
	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/controller/robot"
	"github.com/goharbor/harbor/src/lib"
	libCache "github.com/goharbor/harbor/src/lib/cache"
	_ "github.com/goharbor/harbor/src/lib/cache/memory"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/q"
	"github.com/goharbor/harbor/src/pkg"
	"github.com/goharbor/harbor/src/pkg/accessory"
	accModel "github.com/goharbor/harbor/src/pkg/accessory/model"
	"github.com/goharbor/harbor/src/pkg/artifact"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	pkgRegistry "github.com/goharbor/harbor/src/pkg/registry"
	pkgRobot "github.com/goharbor/harbor/src/pkg/robot/model"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	proxytesting "github.com/goharbor/harbor/src/testing/controller/proxy"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	robotmock "github.com/goharbor/harbor/src/testing/controller/robot"
	testingcache "github.com/goharbor/harbor/src/testing/lib/cache"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	accessorytesting "github.com/goharbor/harbor/src/testing/pkg/accessory"
	accmodeltesting "github.com/goharbor/harbor/src/testing/pkg/accessory/model"
	artifacttesting "github.com/goharbor/harbor/src/testing/pkg/artifact"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
	pkgregistrytesting "github.com/goharbor/harbor/src/testing/pkg/registry"
)

func TestIsProxySession(t *testing.T) {
	sc1 := securitySecret.NewSecurityContext("123456789", nil)
	otherCtx := security.NewContext(context.Background(), sc1)

	sc2 := proxycachesecret.NewSecurityContext("library/hello-world")
	proxyCtx := security.NewContext(context.Background(), sc2)

	// Valid system scanner robot account (invisible, CreatorRef == 0)
	sysScannerRobot := &robot.Robot{
		Robot: pkgRobot.Robot{
			Name:       "robot$library+scanner-8ec3b47a-fd29-11ee-9681-0242c0a87009",
			Visible:    false,
			CreatorRef: 0,
		},
	}
	sysScannerSc := robotSc.NewSecurityContext(sysScannerRobot)
	scannerCtx := security.NewContext(context.Background(), sysScannerSc)

	// User-created robot account attempting proxy cache poisoning (Visible == true, CreatorRef > 0)
	poisoningRobot := &robot.Robot{
		Robot: pkgRobot.Robot{
			Name:       "robot$library+scanner-attacker",
			Visible:    true,
			CreatorRef: 1,
		},
	}
	poisoningSc := robotSc.NewSecurityContext(poisoningRobot)
	poisoningCtx := security.NewContext(context.Background(), poisoningSc)

	// Non scanner robot account
	otherRobot := &robot.Robot{
		Robot: pkgRobot.Robot{
			Name:       "robot$library+test-8ec3b47a-fd29-11ee-9681-0242c0a87009",
			Visible:    true,
			CreatorRef: 1,
		},
	}
	userSc2 := robotSc.NewSecurityContext(otherRobot)
	nonScannerCtx := security.NewContext(context.Background(), userSc2)

	cases := []struct {
		name string
		in   context.Context
		want bool
	}{
		{
			name: `normal`,
			in:   otherCtx,
			want: false,
		},
		{
			name: `proxy user`,
			in:   proxyCtx,
			want: true,
		},
		{
			name: `system scanner robot account`,
			in:   scannerCtx,
			want: true,
		},
		{
			name: `user-created robot prefixed with scanner (poisoning attempt)`,
			in:   poisoningCtx,
			want: false,
		},
		{
			name: `non scanner robot`,
			in:   nonScannerCtx,
			want: false,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			robotController := &robotmock.Controller{}
			originalRobotController := robot.Ctl
			robot.Ctl = robotController
			defer func() {
				robot.Ctl = originalRobotController
			}()

			if tt.name == `system scanner robot account` {
				testingmock.OnAnything(robotController, "List").Return([]*robot.Robot{sysScannerRobot}, nil)
			} else if tt.name == `user-created robot prefixed with scanner (poisoning attempt)` {
				testingmock.OnAnything(robotController, "List").Return([]*robot.Robot{poisoningRobot}, nil)
			}

			got := isProxySession(tt.in, "library")
			if got != tt.want {
				t.Errorf(`(%v) = %v; want "%v"`, tt.in, got, tt.want)
			}
		})
	}
}

func TestServeBlob(t *testing.T) {
	const dig = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

	t.Run("complete blob is sent with Content-Length and is not chunked", func(t *testing.T) {
		// Larger than net/http's 2048-byte pre-chunking buffer, which forces
		// chunked encoding when Content-Length is not set up front.
		body := bytes.Repeat([]byte("a"), 4096)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if err := serveBlob(w, bytes.NewReader(body), int64(len(body)), dig); err != nil {
				t.Errorf("serveBlob returned error: %v", err)
			}
		}))
		defer srv.Close()

		resp, err := http.Get(srv.URL)
		if err != nil {
			t.Fatalf("GET failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.ContentLength != int64(len(body)) {
			t.Errorf("Content-Length = %d, want %d", resp.ContentLength, len(body))
		}
		if len(resp.TransferEncoding) != 0 {
			t.Errorf("response is chunked (Transfer-Encoding=%v), want a fixed Content-Length", resp.TransferEncoding)
		}
		if got := resp.Header.Get("Docker-Content-Digest"); got != dig {
			t.Errorf("Docker-Content-Digest = %q, want %q", got, dig)
		}
		if got := resp.Header.Get("Etag"); got != dig {
			t.Errorf("Etag = %q, want %q", got, dig)
		}
		got, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("reading body: %v", err)
		}
		if !bytes.Equal(got, body) {
			t.Errorf("body mismatch: got %d bytes, want %d", len(got), len(body))
		}
	})

	t.Run("truncated upstream read is rejected as a short body", func(t *testing.T) {
		body := bytes.Repeat([]byte("a"), 4096)
		const declared = 8192
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if err := serveBlob(w, bytes.NewReader(body), declared, dig); err != nil {
				t.Errorf("serveBlob returned error %v for a short read; a committed partial response must not error", err)
			}
		}))
		defer srv.Close()

		resp, err := http.Get(srv.URL)
		if err != nil {
			t.Fatalf("GET failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.ContentLength != declared {
			t.Errorf("Content-Length = %d, want %d", resp.ContentLength, declared)
		}
		if _, err := io.ReadAll(resp.Body); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Errorf("reading truncated body: got err %v, want io.ErrUnexpectedEOF", err)
		}
	})

	t.Run("upstream failure before the first byte clears the blob headers", func(t *testing.T) {
		rec := httptest.NewRecorder()
		err := serveBlob(rec, &errReader{err: io.ErrUnexpectedEOF}, 4096, dig)
		if err == nil {
			t.Fatal("serveBlob returned nil error for a failing reader, want an error")
		}
		for _, h := range []string{"Content-Length", "Docker-Content-Digest", "Etag"} {
			if got := rec.Header().Get(h); got != "" {
				t.Errorf("%s = %q after early failure, want it cleared", h, got)
			}
		}
	})

	t.Run("upstream failure after a partial write does not append an error body", func(t *testing.T) {
		const size = 4096
		partial := bytes.Repeat([]byte("a"), 1024)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			reader := io.MultiReader(bytes.NewReader(partial), &errReader{err: io.ErrUnexpectedEOF})
			if err := serveBlob(w, reader, size, dig); err != nil {
				t.Errorf("serveBlob returned error %v after a partial write, want nil", err)
			}
		}))
		defer srv.Close()

		resp, err := http.Get(srv.URL)
		if err != nil {
			t.Fatalf("GET failed: %v", err)
		}
		defer resp.Body.Close()

		if resp.ContentLength != size {
			t.Errorf("Content-Length = %d, want %d", resp.ContentLength, size)
		}
		body, readErr := io.ReadAll(resp.Body)
		if !errors.Is(readErr, io.ErrUnexpectedEOF) {
			t.Errorf("reading partial body: got err %v, want io.ErrUnexpectedEOF", readErr)
		}
		if !bytes.Equal(body, partial) {
			t.Errorf("body = %d bytes, want the %d streamed bytes with no error payload appended", len(body), len(partial))
		}
	})
}

func TestServeBlobWithoutUpstreamContentLength(t *testing.T) {
	const dig = "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	body := bytes.Repeat([]byte("a"), 8192)

	// get pulls a blob from an upstream that never sends Content-Length and serves it the way core does.
	get := func(t *testing.T, upstream http.HandlerFunc) (*http.Response, []byte, error) {
		up := httptest.NewServer(upstream)
		t.Cleanup(up.Close)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			size, reader, err := pkgRegistry.NewClient(up.URL, "", "", true).PullBlob("library/app", dig)
			if err != nil {
				t.Errorf("PullBlob failed: %v", err)
				return
			}
			defer reader.Close()
			rw := &beegocontext.Response{ResponseWriter: lib.NewResponseRecorder(lib.NewResponseRecorder(w))}
			if err := serveBlob(rw, reader, size, dig); err != nil {
				t.Errorf("serveBlob returned error: %v", err)
			}
		}))
		t.Cleanup(srv.Close)
		resp, err := http.Get(srv.URL)
		require.NoError(t, err)
		defer resp.Body.Close()
		got, err := io.ReadAll(resp.Body)
		return resp, got, err
	}

	t.Run("whole blob is sent", func(t *testing.T) {
		resp, got, err := get(t, func(w http.ResponseWriter, _ *http.Request) {
			w.(http.Flusher).Flush()
			_, _ = w.Write(body)
		})
		require.NoError(t, err)
		require.Equal(t, http.StatusOK, resp.StatusCode)
		require.Equal(t, dig, resp.Header.Get("Docker-Content-Digest"))
		require.Len(t, got, len(body))
	})

	t.Run("cut upstream answer does not look complete", func(t *testing.T) {
		_, got, err := get(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write(body)
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		})
		require.ErrorIs(t, err, io.ErrUnexpectedEOF)
		require.LessOrEqual(t, len(got), len(body))
	})
}

// errReader fails on the first read without producing any bytes.
type errReader struct{ err error }

func (r *errReader) Read([]byte) (int, error) { return 0, r.err }

func TestMatchRepositoryFilter(t *testing.T) {
	cases := []struct {
		name          string
		repository    string
		filterPattern string
		filterKind    string
		want          bool
	}{
		{
			name:          "empty pattern matches all",
			repository:    "library/nginx",
			filterPattern: "",
			filterKind:    "",
			want:          true,
		},
		{
			name:          "regex exact match",
			repository:    "library/nginx",
			filterPattern: "^library/nginx$",
			filterKind:    "regex",
			want:          true,
		},
		{
			name:          "regex partial match is anchored",
			repository:    "library/nginx",
			filterPattern: "nginx",
			filterKind:    "regex",
			want:          false,
		},
		{
			name:          "regex prefix match is anchored",
			repository:    "library/nginx",
			filterPattern: "^library/",
			filterKind:    "regex",
			want:          false,
		},
		{
			name:          "regex wildcard match",
			repository:    "library/nginx",
			filterPattern: "^library/.*",
			filterKind:    "regex",
			want:          true,
		},
		{
			name:          "regex no match",
			repository:    "library/nginx",
			filterPattern: "^other/",
			filterKind:    "regex",
			want:          false,
		},
		{
			name:          "regex invalid pattern treated as no match",
			repository:    "library/nginx",
			filterPattern: "[invalid",
			filterKind:    "regex",
			want:          false,
		},
		{
			name:          "group-imbalanced regex treated as no match, not unanchored",
			repository:    "library/foobar",
			filterPattern: "foo)|(bar",
			filterKind:    "regex",
			want:          false,
		},
		{
			name:          "doublestar exact match",
			repository:    "library/nginx",
			filterPattern: "library/nginx",
			filterKind:    "doublestar",
			want:          true,
		},
		{
			name:          "doublestar single star",
			repository:    "library/nginx",
			filterPattern: "library/*",
			filterKind:    "doublestar",
			want:          true,
		},
		{
			name:          "doublestar double star",
			repository:    "org/team/repo",
			filterPattern: "org/**",
			filterKind:    "doublestar",
			want:          true,
		},
		{
			name:          "doublestar match all",
			repository:    "library/nginx",
			filterPattern: "**",
			filterKind:    "doublestar",
			want:          true,
		},
		{
			name:          "doublestar no match",
			repository:    "library/nginx",
			filterPattern: "other/*",
			filterKind:    "doublestar",
			want:          false,
		},
		{
			name:          "doublestar alternation",
			repository:    "library/nginx",
			filterPattern: "library/{nginx,alpine}",
			filterKind:    "doublestar",
			want:          true,
		},
		{
			name:          "empty kind defaults to doublestar",
			repository:    "library/nginx",
			filterPattern: "library/**",
			filterKind:    "",
			want:          true,
		},
		{
			name:          "empty pattern with kind set matches all",
			repository:    "library/nginx",
			filterPattern: "",
			filterKind:    "regex",
			want:          true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := matchRepositoryFilter(tt.repository, tt.filterPattern, tt.filterKind)
			if got != tt.want {
				t.Errorf("matchRepositoryFilter(%q, %q, %q) = %v; want %v",
					tt.repository, tt.filterPattern, tt.filterKind, got, tt.want)
			}
		})
	}
}

// TestCheckRepositoryFilterAppliesToBlobAndManifest ensures the repository filter
// is enforced regardless of whether the request is for a manifest or a blob, so
// a blob digest known out-of-band can't be used to bypass the project's filter.
func TestCheckRepositoryFilterAppliesToBlobAndManifest(t *testing.T) {
	art := lib.ArtifactInfo{ProjectName: "proxy_project", Repository: "proxy_project/other/nginx"}

	cases := []struct {
		name      string
		metadata  map[string]string
		wantBlock bool
	}{
		{
			name:      "no filter configured",
			metadata:  map[string]string{},
			wantBlock: false,
		},
		{
			name:      "matching filter allows",
			metadata:  map[string]string{proModels.ProMetaProxyCacheFilterPattern: "other/**"},
			wantBlock: false,
		},
		{
			name:      "non-matching filter blocks",
			metadata:  map[string]string{proModels.ProMetaProxyCacheFilterPattern: "library/**"},
			wantBlock: true,
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			p := &proModels.Project{Name: art.ProjectName, Metadata: tt.metadata}
			err := checkRepositoryFilter(p, art)
			if tt.wantBlock {
				if err == nil || !liberrors.IsNotFoundErr(err) {
					t.Errorf("checkRepositoryFilter() = %v; want NotFoundError", err)
				}
			} else if err != nil {
				t.Errorf("checkRepositoryFilter() = %v; want nil", err)
			}
		})
	}
}

func TestTagsListMiddlewareRepositoryFilter(t *testing.T) {
	// Mock project.Ctl
	originalProjectController := project.Ctl
	projectController := &projecttesting.Controller{}
	project.Ctl = projectController
	defer func() {
		project.Ctl = originalProjectController
	}()

	art := lib.ArtifactInfo{
		ProjectName: "proxy_project",
		Repository:  "proxy_project/other/nginx",
	}

	p := &proModels.Project{
		Name: art.ProjectName,
		Metadata: map[string]string{
			proModels.ProMetaProxyCacheFilterPattern: "library/**",
		},
	}

	testingmock.OnAnything(projectController, "GetByName").Return(p, nil)

	req := httptest.NewRequest("GET", "/v2/proxy_project/other/nginx/tags/list", nil)
	req = req.WithContext(lib.WithArtifactInfo(req.Context(), art))
	rec := httptest.NewRecorder()

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	TagsListMiddleware()(next).ServeHTTP(rec, req)

	if nextCalled {
		t.Error("expected next handler not to be called, but it was")
	}

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status code %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestTagsListMiddlewareDefaultLibrary(t *testing.T) {
	// Mock project.Ctl
	originalProjectController := project.Ctl
	projectController := &projecttesting.Controller{}
	project.Ctl = projectController
	defer func() {
		project.Ctl = originalProjectController
	}()

	// Mock registry.Ctl
	originalRegistryController := registryCtl.Ctl
	registryController := &registrytesting.Controller{}
	registryCtl.Ctl = registryController
	defer func() {
		registryCtl.Ctl = originalRegistryController
	}()

	art := lib.ArtifactInfo{
		ProjectName: "proxy_project",
		Repository:  "proxy_project/nginx",
	}

	p := &proModels.Project{
		Name:       art.ProjectName,
		RegistryID: 1,
	}

	reg := &model.Registry{
		ID:   1,
		Type: model.RegistryTypeDockerHub,
	}

	testingmock.OnAnything(projectController, "GetByName").Return(p, nil)
	testingmock.OnAnything(registryController, "Get").Return(reg, nil)

	req := httptest.NewRequest("GET", "/v2/proxy_project/nginx/tags/list", nil)
	req = req.WithContext(lib.WithArtifactInfo(req.Context(), art))
	rec := httptest.NewRecorder()

	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	TagsListMiddleware()(next).ServeHTTP(rec, req)

	if nextCalled {
		t.Error("expected next handler not to be called, but it was")
	}

	if rec.Code != http.StatusMovedPermanently {
		t.Errorf("expected status code %d, got %d", http.StatusMovedPermanently, rec.Code)
	}

	expectedLocation := "/v2/proxy_project/library/nginx/tags/list"
	if location := rec.Header().Get("Location"); location != expectedLocation {
		t.Errorf("expected Location header %q, got %q", expectedLocation, location)
	}
}

// mockRegistryController is a minimal testify mock for registry.Controller.
// Only Get is exercised by proxyReferrerGet; remaining methods panic if called.
type mockRegistryController struct {
	mock.Mock
}

func (m *mockRegistryController) Get(ctx context.Context, id int64) (*model.Registry, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Registry), args.Error(1)
}

func (m *mockRegistryController) Create(_ context.Context, _ *model.Registry) (int64, error) {
	panic("not implemented")
}
func (m *mockRegistryController) Count(_ context.Context, _ *q.Query) (int64, error) {
	panic("not implemented")
}
func (m *mockRegistryController) List(_ context.Context, _ *q.Query) ([]*model.Registry, error) {
	panic("not implemented")
}
func (m *mockRegistryController) Update(_ context.Context, _ *model.Registry, _ ...string) error {
	panic("not implemented")
}
func (m *mockRegistryController) Delete(_ context.Context, _ int64) error {
	panic("not implemented")
}
func (m *mockRegistryController) GetInfo(_ context.Context, _ int64) (*model.RegistryInfo, error) {
	panic("not implemented")
}
func (m *mockRegistryController) IsHealthy(_ context.Context, _ *model.Registry) (bool, error) {
	panic("not implemented")
}
func (m *mockRegistryController) ListRegistryProviderTypes(_ context.Context) ([]string, error) {
	panic("not implemented")
}
func (m *mockRegistryController) ListRegistryProviderInfos(_ context.Context) (map[string]*model.AdapterPattern, error) {
	panic("not implemented")
}
func (m *mockRegistryController) StartRegularHealthCheck(_ context.Context, _, _ chan struct{}) {
	panic("not implemented")
}
func (m *mockRegistryController) Preview(_ context.Context, _ int64, _, _ string, _ *model.FileFilter) (*model.ResolveResult, error) {
	panic("not implemented")
}

// --- ProxyReferrerMiddleware suite ---

type ProxyReferrerMiddlewareSuite struct {
	suite.Suite

	origProjectCtl project.Controller
	projectCtl     *projecttesting.Controller

	next       http.Handler
	nextCalled bool
	artInfo    lib.ArtifactInfo
}

func (s *ProxyReferrerMiddlewareSuite) SetupTest() {
	s.origProjectCtl = project.Ctl
	s.projectCtl = &projecttesting.Controller{}
	project.Ctl = s.projectCtl

	s.nextCalled = false
	s.next = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.nextCalled = true
		w.WriteHeader(http.StatusOK)
	})

	s.artInfo = lib.ArtifactInfo{
		ProjectName: "testproject",
		Repository:  "testproject/image",
		Reference:   "sha256:aaaa",
		Digest:      "sha256:aaaa",
	}
}

func (s *ProxyReferrerMiddlewareSuite) TearDownTest() {
	project.Ctl = s.origProjectCtl
}

func (s *ProxyReferrerMiddlewareSuite) makeRequest() *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/v2/testproject/image/referrers/sha256:aaaa", nil)
	ctx := lib.WithArtifactInfo(req.Context(), s.artInfo)
	return req.WithContext(ctx)
}

func (s *ProxyReferrerMiddlewareSuite) TestNonProxyProject() {
	proj := &proModels.Project{ProjectID: 1, Name: "testproject", RegistryID: 0}
	testingmock.OnAnything(s.projectCtl, "GetByName").Return(proj, nil)

	w := httptest.NewRecorder()
	ProxyReferrerMiddleware()(s.next).ServeHTTP(w, s.makeRequest())

	s.True(s.nextCalled, "next handler should be called for non-proxy project")
}

func (s *ProxyReferrerMiddlewareSuite) TestProjectNotFound() {
	testingmock.OnAnything(s.projectCtl, "GetByName").Return(nil, liberrors.NotFoundError(nil))

	w := httptest.NewRecorder()
	ProxyReferrerMiddleware()(s.next).ServeHTTP(w, s.makeRequest())

	s.False(s.nextCalled, "next handler should not be called when project lookup fails")
	s.NotEqual(http.StatusOK, w.Code)
}

func (s *ProxyReferrerMiddlewareSuite) TestProxyReferrerAPIDisabled() {
	proj := &proModels.Project{
		ProjectID:  2,
		Name:       "testproject",
		RegistryID: 1,
		Metadata:   map[string]string{},
	}
	testingmock.OnAnything(s.projectCtl, "GetByName").Return(proj, nil)

	w := httptest.NewRecorder()
	ProxyReferrerMiddleware()(s.next).ServeHTTP(w, s.makeRequest())

	s.True(s.nextCalled, "next handler should be called when proxy referrer API is disabled")
}

func (s *ProxyReferrerMiddlewareSuite) TestProxyReferrerAPIBlockedByFilter() {
	proj := &proModels.Project{
		ProjectID:  3,
		Name:       "testproject",
		RegistryID: 1,
		Metadata: map[string]string{
			proModels.ProMetaProxyReferrerAPI:        "true",
			proModels.ProMetaProxyCacheFilterPattern: "allow-*",
			proModels.ProMetaProxyCacheFilterKind:    "doublestar",
		},
	}
	testingmock.OnAnything(s.projectCtl, "GetByName").Return(proj, nil)

	w := httptest.NewRecorder()
	ProxyReferrerMiddleware()(s.next).ServeHTTP(w, s.makeRequest())

	s.False(s.nextCalled, "next handler should not be called when repository is blocked by filter")
	s.Equal(http.StatusNotFound, w.Code)
}

func (s *ProxyReferrerMiddlewareSuite) TestUnhealthyRegistryServesCachedIndex() {
	s.Require().NoError(libCache.Initialize(libCache.Memory, ""))
	origRegMgr := reg.Mgr
	regMgr := &regtesting.Manager{}
	reg.Mgr = regMgr
	defer func() { reg.Mgr = origRegMgr }()

	proj := &proModels.Project{
		ProjectID:  4,
		Name:       "testproject",
		RegistryID: 1,
		Metadata:   map[string]string{proModels.ProMetaProxyReferrerAPI: "true"},
	}
	testingmock.OnAnything(s.projectCtl, "GetByName").Return(proj, nil)
	testingmock.OnAnything(regMgr, "Get").Return(&model.Registry{ID: 1, Status: "unhealthy"}, nil)

	cached := referrerCache{
		Content: []byte(`{"schemaVersion":2,"manifests":[{"mediaType":"application/vnd.oci.image.manifest.v1+json","digest":"sha256:01","size":1,"artifactType":"application/vnd.sbom"}]}`),
		Header:  map[string][]string{"Content-Type": {"application/vnd.oci.image.index.v1+json"}},
	}
	key := referrerCacheKey("/v2/testproject/image/referrers/sha256:aaaa")
	s.Require().NoError(libCache.Default().Save(context.Background(), key, cached))

	w := httptest.NewRecorder()
	ProxyReferrerMiddleware()(s.next).ServeHTTP(w, s.makeRequest())

	s.False(s.nextCalled, "cached index should be served instead of the local registry")
	s.Equal(http.StatusOK, w.Code)
	s.Equal(string(cached.Content), w.Body.String())
}

func TestProxyReferrerMiddlewareSuite(t *testing.T) {
	suite.Run(t, new(ProxyReferrerMiddlewareSuite))
}

// --- proxyReferrerGet suite ---

type ProxyReferrerGetSuite struct {
	suite.Suite

	origRegistryCtl registryCtl.Controller
	registryCtl     *mockRegistryController

	mockCache  *testingcache.Cache
	mockRemote *proxytesting.RemoteInterface

	art lib.ArtifactInfo
}

func (s *ProxyReferrerGetSuite) SetupSuite() {
	// Initialize memory cache as the global default for this suite.
	s.Require().NoError(libCache.Initialize(libCache.Memory, ""))
}

func (s *ProxyReferrerGetSuite) SetupTest() {
	s.origRegistryCtl = registryCtl.Ctl
	s.registryCtl = &mockRegistryController{}
	registryCtl.Ctl = s.registryCtl

	s.mockRemote = &proxytesting.RemoteInterface{}
	s.art = lib.ArtifactInfo{
		ProjectName: "proxy-cache",
		Repository:  "proxy-cache/app",
		Reference:   "sha256:" + strings.Repeat("b", 64),
		Digest:      "sha256:" + strings.Repeat("b", 64),
	}
}

func (s *ProxyReferrerGetSuite) TearDownTest() {
	registryCtl.Ctl = s.origRegistryCtl
}

func (s *ProxyReferrerGetSuite) makeRequest(rawQuery string) *http.Request {
	url := "/v2/proxy-cache/app/referrers/sha256:bbbb"
	if rawQuery != "" {
		url += "?" + rawQuery
	}
	req := httptest.NewRequest(http.MethodGet, url, nil)
	return req.WithContext(lib.WithArtifactInfo(req.Context(), s.art))
}

// getWithoutUpstreamAPI answers the referrers call with 404 and the fallback tag with the given result.
func (s *ProxyReferrerGetSuite) getWithoutUpstreamAPI(rawQuery string, tagMani distribution.Manifest, tagErr error) (*httptest.ResponseRecorder, error) {
	testingmock.OnAnything(s.registryCtl, "Get").Return(&model.Registry{ID: 1, Name: "upstream-hub", Status: model.Healthy}, nil)
	testingmock.OnAnything(s.mockRemote, "ListReferrers").Return(nil, nil, liberrors.NotFoundError(nil))
	algorithm, _, _ := strings.Cut(s.art.Reference, ":")
	s.mockRemote.On("Manifest", "app", algorithm+"-"+strings.Repeat("b", 64)).Return(tagMani, "", tagErr)

	w := httptest.NewRecorder()
	err := proxyReferrerGet(s.makeRequest(rawQuery), w, s.art, s.mockRemote, 1)
	return w, err
}

func (s *ProxyReferrerGetSuite) fallbackIndex() distribution.Manifest {
	mani, _, err := distribution.UnmarshalManifest(ocispec.MediaTypeImageIndex,
		[]byte(`{"schemaVersion":2,"manifests":[{"digest":"sha256:01","size":1,"artifactType":"application/vnd.example.signature"},{"digest":"sha256:02","size":2,"artifactType":"application/vnd.example.sbom"}]}`))
	s.Require().NoError(err)
	return mani
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundWithoutReferrers() {
	w, err := s.getWithoutUpstreamAPI("", nil, liberrors.NotFoundError(nil))

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Equal(ocispec.MediaTypeImageIndex, w.Header().Get("Content-Type"))
	s.Equal("0", w.Header().Get("X-Total-Count"))
	s.JSONEq(`{"schemaVersion":2,"mediaType":"application/vnd.oci.image.index.v1+json","manifests":[]}`, w.Body.String())
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundMergesFallbackTagAndLocal() {
	s.mockLocalReferrer()
	w, err := s.getWithoutUpstreamAPI("", s.fallbackIndex(), nil)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Equal(ocispec.MediaTypeImageIndex, w.Header().Get("Content-Type"))
	s.Equal("3", w.Header().Get("X-Total-Count"))
	var gotIndex ocispec.Index
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &gotIndex))
	s.Require().Len(gotIndex.Manifests, 3)
	s.Equal("application/vnd.example.signature", gotIndex.Manifests[0].ArtifactType)
	s.Equal("application/vnd.goharbor.harbor.sbom.v1", gotIndex.Manifests[2].ArtifactType)
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundFiltersFallbackTag() {
	w, err := s.getWithoutUpstreamAPI("artifactType=application/vnd.example.sbom", s.fallbackIndex(), nil)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	var gotIndex ocispec.Index
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &gotIndex))
	s.Require().Len(gotIndex.Manifests, 1)
	s.Equal("application/vnd.example.sbom", gotIndex.Manifests[0].ArtifactType)
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundFallbackTagFails() {
	_, err := s.getWithoutUpstreamAPI("", nil, errors.New("upstream timeout"))

	s.Error(err, "the middleware serves the local registry on an error")
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundIgnoresInvalidFallbackTag() {
	for name, tc := range map[string]struct{ mediaType, body string }{
		"docker manifest list":  {manifestlist.MediaTypeManifestList, `{"schemaVersion":2,"mediaType":"application/vnd.docker.distribution.manifest.list.v2+json","manifests":[{"digest":"sha256:01","size":1}]}`},
		"image manifest":        {ocispec.MediaTypeImageManifest, `{"schemaVersion":2,"config":{"digest":"sha256:01","size":1},"layers":[]}`},
		"wrong mediaType field": {ocispec.MediaTypeImageIndex, `{"schemaVersion":2,"mediaType":"application/vnd.docker.distribution.manifest.list.v2+json","manifests":[{"digest":"sha256:01","size":1}]}`},
		"wrong field type":      {ocispec.MediaTypeImageIndex, `{"schemaVersion":2,"manifests":[{"digest":"sha256:01","size":1,"artifactType":7}]}`},
		"invalid JSON":          {ocispec.MediaTypeImageIndex, `{"schemaVersion":2,"manifests":[`},
	} {
		s.Run(name, func() {
			s.TearDownTest()
			s.SetupTest()
			s.mockLocalReferrer()
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tc.mediaType)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer upstream.Close()
			tag := "sha256-" + strings.Repeat("b", 64)
			mani, _, tagErr := pkgRegistry.NewClient(upstream.URL, "", "", true).PullManifest("app", tag)

			var logs bytes.Buffer
			log.DefaultLogger().SetOutput(&logs)
			defer log.DefaultLogger().SetOutput(os.Stdout)
			w, err := s.getWithoutUpstreamAPI("", mani, tagErr)

			s.Require().NoError(err)
			s.Equal(http.StatusOK, w.Code)
			var gotIndex ocispec.Index
			s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &gotIndex))
			s.Require().Len(gotIndex.Manifests, 1, "only the local referrer")
			s.Equal("application/vnd.goharbor.harbor.sbom.v1", gotIndex.Manifests[0].ArtifactType)
			s.Equal(1, strings.Count(logs.String(), "[WARNING]"), logs.String())
			s.Contains(logs.String(), fmt.Sprintf("referrers tag %q of upstream %q is not a valid image index, media type %q", tag, "upstream-hub", tc.mediaType))
		})
	}
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundShortensFallbackTag() {
	s.art.Reference = "sha512:" + strings.Repeat("b", 128)
	w, err := s.getWithoutUpstreamAPI("", s.fallbackIndex(), nil)

	s.NoError(err)
	s.Equal("2", w.Header().Get("X-Total-Count"))
}

func (s *ProxyReferrerGetSuite) TestUpstreamNotFoundRejectsTagReference() {
	s.art.Reference = "latest"
	s.mockRemote.On("Manifest", "app", "latest").Return(s.fallbackIndex(), "", nil)
	_, err := s.getWithoutUpstreamAPI("", nil, nil)

	s.Error(err, "the middleware passes it on to the local handler, which answers 400")
	s.mockRemote.AssertNotCalled(s.T(), "Manifest", mock.Anything, mock.Anything)
}

// mockLocalReferrer registers one Harbor-owned referrer and returns the size of its manifest.
func (s *ProxyReferrerGetSuite) mockLocalReferrer() int64 {
	origAccMgr, origArtMgr, origCli := accessory.Mgr, pkg.ArtifactMgr, pkgRegistry.Cli
	s.T().Cleanup(func() { accessory.Mgr, pkg.ArtifactMgr, pkgRegistry.Cli = origAccMgr, origArtMgr, origCli })
	accMgr, artMgr, cli := &accessorytesting.Manager{}, &artifacttesting.Manager{}, &pkgregistrytesting.Client{}
	accessory.Mgr, pkg.ArtifactMgr, pkgRegistry.Cli = accMgr, artMgr, cli

	mani, desc, err := distribution.UnmarshalManifest(ocispec.MediaTypeImageManifest,
		[]byte(`{"schemaVersion":2,"config":{"mediaType":"application/vnd.goharbor.harbor.sbom.v1","size":2,"digest":"sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a"},"layers":[]}`))
	s.Require().NoError(err)

	acc := &accmodeltesting.Accessory{}
	acc.On("GetData").Return(accModel.AccessoryData{Digest: desc.Digest.String()})
	testingmock.OnAnything(accMgr, "List").Return([]accModel.Accessory{acc}, nil)
	testingmock.OnAnything(artMgr, "GetByDigest").Return(&artifact.Artifact{
		Digest:            desc.Digest.String(),
		ManifestMediaType: ocispec.MediaTypeImageManifest,
		ArtifactType:      "application/vnd.goharbor.harbor.sbom.v1",
		Size:              350000,
	}, nil)
	cli.On("PullManifest", s.art.Repository, desc.Digest.String()).Return(mani, desc.Digest.String(), nil)
	return desc.Size
}

func (s *ProxyReferrerGetSuite) TestLocalReferrerCarriesManifestSize() {
	manifestSize := s.mockLocalReferrer()
	testingmock.OnAnything(s.registryCtl, "Get").Return(&model.Registry{ID: 1, Status: model.Healthy}, nil)
	testingmock.OnAnything(s.mockRemote, "ListReferrers").Return(&ocispec.Index{}, map[string][]string{}, nil)

	w := httptest.NewRecorder()
	s.Require().NoError(proxyReferrerGet(s.makeRequest(""), w, s.art, s.mockRemote, 1))

	var gotIndex ocispec.Index
	s.Require().NoError(json.Unmarshal(w.Body.Bytes(), &gotIndex))
	s.Require().Len(gotIndex.Manifests, 1)
	s.Equal(manifestSize, gotIndex.Manifests[0].Size)
}

func (s *ProxyReferrerGetSuite) TestUpstreamSuccessWritesResponse() {
	healthyReg := &model.Registry{ID: 1, Status: model.Healthy}
	testingmock.OnAnything(s.registryCtl, "Get").Return(healthyReg, nil)

	upstreamIndex := &ocispec.Index{
		Manifests: []ocispec.Descriptor{
			{MediaType: "application/vnd.oci.image.manifest.v1+json", ArtifactType: "application/vnd.example.sbom"},
		},
	}
	headers := map[string][]string{
		"Content-Type":  {"application/vnd.oci.image.index.v1+json"},
		"X-Total-Count": {"1"},
	}
	testingmock.OnAnything(s.mockRemote, "ListReferrers").Return(upstreamIndex, headers, nil)

	w := httptest.NewRecorder()
	err := proxyReferrerGet(s.makeRequest(""), w, s.art, s.mockRemote, 1)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Equal("application/vnd.oci.image.index.v1+json", w.Header().Get("Content-Type"))

	var gotIndex ocispec.Index
	s.NoError(json.Unmarshal(w.Body.Bytes(), &gotIndex))
	s.Len(gotIndex.Manifests, 1)
}

func (s *ProxyReferrerGetSuite) TestUpstreamSuccessRewritesPaginationLinks() {
	healthyReg := &model.Registry{ID: 1, Status: model.Healthy}
	testingmock.OnAnything(s.registryCtl, "Get").Return(healthyReg, nil)

	upstreamIndex := &ocispec.Index{
		Manifests: []ocispec.Descriptor{
			{MediaType: "application/vnd.oci.image.manifest.v1+json", ArtifactType: "application/vnd.example.sbom"},
		},
	}
	headers := map[string][]string{
		"Content-Type":  {"application/vnd.oci.image.index.v1+json"},
		"X-Total-Count": {"1"},
		"Link":          {`</v2/app/referrers/sha256:bbbb?n=10&next=abc>; rel="next"`, `<https://upstream-registry.io/v2/app/referrers/sha256:bbbb?n=10&next=xyz>; rel="next"`},
	}
	testingmock.OnAnything(s.mockRemote, "ListReferrers").Return(upstreamIndex, headers, nil)

	w := httptest.NewRecorder()
	err := proxyReferrerGet(s.makeRequest(""), w, s.art, s.mockRemote, 1)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Equal("application/vnd.oci.image.index.v1+json", w.Header().Get("Content-Type"))

	gotLinks := w.Header().Values("Link")
	s.Len(gotLinks, 2)
	s.Contains(gotLinks[0], `/v2/proxy-cache/app/referrers/sha256:bbbb?n=10&next=abc`)
	s.Contains(gotLinks[1], `/v2/proxy-cache/app/referrers/sha256:bbbb?n=10&next=xyz`)
	s.NotContains(gotLinks[1], "upstream-registry.io")
}

func (s *ProxyReferrerGetSuite) TestUpstreamSuccessPreservesTotalCount() {
	healthyReg := &model.Registry{ID: 1, Status: model.Healthy}
	testingmock.OnAnything(s.registryCtl, "Get").Return(healthyReg, nil)

	// Simulate a non-final page with 1 manifest, but total count of 100 from upstream
	upstreamIndex := &ocispec.Index{
		Manifests: []ocispec.Descriptor{
			{MediaType: "application/vnd.oci.image.manifest.v1+json", ArtifactType: "application/vnd.example.sbom"},
		},
	}
	headers := map[string][]string{
		"Content-Type":  {"application/vnd.oci.image.index.v1+json"},
		"X-Total-Count": {"100"},
		"Link":          {`</v2/app/referrers/sha256:bbbb?n=1&next=abc>; rel="next"`},
	}
	testingmock.OnAnything(s.mockRemote, "ListReferrers").Return(upstreamIndex, headers, nil)

	w := httptest.NewRecorder()
	err := proxyReferrerGet(s.makeRequest(""), w, s.art, s.mockRemote, 1)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)
	s.Equal("100", w.Header().Get("X-Total-Count"))
}

func (s *ProxyReferrerGetSuite) TestUnhealthyRegistryCacheHit() {
	unhealthyReg := &model.Registry{ID: 1, Status: "unhealthy"}
	testingmock.OnAnything(s.registryCtl, "Get").Return(unhealthyReg, nil)

	// Prime the cache manually.
	cachedIndex := &ocispec.Index{
		Manifests: []ocispec.Descriptor{
			{MediaType: "application/vnd.oci.image.manifest.v1+json", ArtifactType: "application/vnd.sbom"},
		},
	}
	b, err := json.Marshal(cachedIndex)
	s.Require().NoError(err)
	cacheKey := referrerCacheKey("/v2/proxy-cache/app/referrers/sha256:bbbb")
	cached := referrerCache{
		Content: b,
		Header:  map[string][]string{"Content-Type": {"application/vnd.oci.image.index.v1+json"}},
	}
	s.Require().NoError(libCache.Default().Save(context.Background(), cacheKey, cached))

	w := httptest.NewRecorder()
	err = proxyReferrerGet(s.makeRequest(""), w, s.art, s.mockRemote, 1)

	s.NoError(err)
	s.Equal(http.StatusOK, w.Code)

	var gotIndex ocispec.Index
	s.NoError(json.Unmarshal(w.Body.Bytes(), &gotIndex))
	s.Len(gotIndex.Manifests, 1)
}

func (s *ProxyReferrerGetSuite) TestUnhealthyRegistryCacheMiss() {
	unhealthyReg := &model.Registry{ID: 1, Status: "unhealthy"}
	testingmock.OnAnything(s.registryCtl, "Get").Return(unhealthyReg, nil)

	// Use a unique URI so the cache lookup finds nothing.
	req := httptest.NewRequest(http.MethodGet, "/v2/proxy-cache/app/referrers/sha256:miss", nil)
	req = req.WithContext(lib.WithArtifactInfo(req.Context(), s.art))

	w := httptest.NewRecorder()
	err := proxyReferrerGet(req, w, s.art, s.mockRemote, 1)

	s.Error(err, "should return error when registry is unhealthy and cache is empty")
}

func (s *ProxyReferrerGetSuite) TestCacheKeyUsesRewrittenPath() {
	healthyReg := &model.Registry{ID: 1, Status: model.Healthy}
	testingmock.OnAnything(s.registryCtl, "Get").Return(healthyReg, nil)
	upstreamIndex := &ocispec.Index{Manifests: []ocispec.Descriptor{{ArtifactType: "application/vnd.example.sbom"}}}
	testingmock.OnAnything(s.mockRemote, "ListReferrers").Return(upstreamIndex, map[string][]string{}, nil)

	// a bare "app" request rewritten to the default project keeps the raw RequestURI
	req := httptest.NewRequest(http.MethodGet, "/v2/app/referrers/sha256:bbbb", nil)
	req.URL.Path = "/v2/proxy-cache/app/referrers/sha256:bbbb"
	req = req.WithContext(lib.WithArtifactInfo(req.Context(), s.art))

	s.Require().NoError(proxyReferrerGet(req, httptest.NewRecorder(), s.art, s.mockRemote, 1))

	s.True(libCache.Default().Contains(context.Background(), referrerCacheKey("/v2/proxy-cache/app/referrers/sha256:bbbb")))
	s.False(libCache.Default().Contains(context.Background(), referrerCacheKey("/v2/app/referrers/sha256:bbbb")))
}

func TestProxyReferrerGetSuite(t *testing.T) {
	suite.Run(t, new(ProxyReferrerGetSuite))
}

// TestReferrerCacheKey tests the cache key generation
func TestReferrerCacheKey(t *testing.T) {
	cases := []struct {
		name        string
		requestURI  string
		expectedKey string
	}{
		{
			name:        "simple path",
			requestURI:  "/v2/repo/image/referrers",
			expectedKey: "{referrer_cache}:/v2/repo/image/referrers",
		},
		{
			name:        "path with query",
			requestURI:  "/v2/repo/image/referrers?filter=sbom&format=json",
			expectedKey: "{referrer_cache}:/v2/repo/image/referrers?filter=sbom&format=json",
		},
		{
			name:        "path with special chars",
			requestURI:  "/v2/my-repo/my-image/referrers?annotation=key%3Dvalue",
			expectedKey: "{referrer_cache}:/v2/my-repo/my-image/referrers?annotation=key%3Dvalue",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			key := referrerCacheKey(tt.requestURI)
			require.Equal(t, tt.expectedKey, key)
		})
	}
}

// TestWriteProxyHeaders tests that only allowed headers are written by writeProxyHeaders
func TestWriteProxyHeaders(t *testing.T) {
	cases := []struct {
		name            string
		headerMap       map[string][]string
		expectedHeaders map[string]string
		shouldNotHave   []string
	}{
		{
			name: "allowed headers",
			headerMap: map[string][]string{
				"Content-Type":  {"application/json"},
				"Link":          {"<http://example.com>; rel=\"next\""},
				"X-Total-Count": {"100"},
			},
			expectedHeaders: map[string]string{
				"Content-Type":  "application/json",
				"Link":          "<http://example.com>; rel=\"next\"",
				"X-Total-Count": "100",
			},
			shouldNotHave: []string{},
		},
		{
			name: "mixed allowed and disallowed headers",
			headerMap: map[string][]string{
				"Content-Type":    {"application/json"},
				"X-Custom-Header": {"should-not-appear"},
				"X-Total-Count":   {"50"},
				"Authorization":   {"Bearer token"},
			},
			expectedHeaders: map[string]string{
				"Content-Type":  "application/json",
				"X-Total-Count": "50",
			},
			shouldNotHave: []string{"X-Custom-Header", "Authorization"},
		},
		{
			name: "multiple values for same header",
			headerMap: map[string][]string{
				"Link": {
					"<http://example.com/page=1>; rel=\"first\"",
					"<http://example.com/page=2>; rel=\"next\"",
				},
			},
			expectedHeaders: map[string]string{
				"Link": "<http://example.com/page=1>; rel=\"first\"",
			},
			shouldNotHave: []string{},
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			writeProxyHeaders(w, tt.headerMap)

			// Check expected headers are present
			for header, expectedValue := range tt.expectedHeaders {
				actualValue := w.Header().Get(header)
				require.Equal(t, expectedValue, actualValue, "header %s should match", header)
			}

			// Check disallowed headers are not present
			for _, header := range tt.shouldNotHave {
				actualValue := w.Header().Get(header)
				require.Empty(t, actualValue, fmt.Sprintf("header %s should not be present", header))
			}
		})
	}
}
