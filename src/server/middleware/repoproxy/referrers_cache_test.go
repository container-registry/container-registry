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
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/docker/distribution"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/project"
	registryCtl "github.com/goharbor/harbor/src/controller/registry"
	"github.com/goharbor/harbor/src/lib"
	libCache "github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/pkg"
	"github.com/goharbor/harbor/src/pkg/accessory"
	accModel "github.com/goharbor/harbor/src/pkg/accessory/model"
	"github.com/goharbor/harbor/src/pkg/artifact"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	pkgRegistry "github.com/goharbor/harbor/src/pkg/registry"
	projecttesting "github.com/goharbor/harbor/src/testing/controller/project"
	registrytesting "github.com/goharbor/harbor/src/testing/controller/registry"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	accessorytesting "github.com/goharbor/harbor/src/testing/pkg/accessory"
	accmodeltesting "github.com/goharbor/harbor/src/testing/pkg/accessory/model"
	artifacttesting "github.com/goharbor/harbor/src/testing/pkg/artifact"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
	pkgregistrytesting "github.com/goharbor/harbor/src/testing/pkg/registry"
)

// setLocalReferrers replaces the referrers Harbor stores itself, given as digests separated by spaces.
func setLocalReferrers(t *testing.T, digests string) {
	origAccMgr, origArtMgr, origCli := accessory.Mgr, pkg.ArtifactMgr, pkgRegistry.Cli
	t.Cleanup(func() { accessory.Mgr, pkg.ArtifactMgr, pkgRegistry.Cli = origAccMgr, origArtMgr, origCli })
	accMgr, artMgr, cli := &accessorytesting.Manager{}, &artifacttesting.Manager{}, &pkgregistrytesting.Client{}
	accessory.Mgr, pkg.ArtifactMgr, pkgRegistry.Cli = accMgr, artMgr, cli

	mani, _, err := distribution.UnmarshalManifest(ocispec.MediaTypeImageManifest,
		[]byte(`{"schemaVersion":2,"config":{"mediaType":"application/vnd.example.local","size":2,"digest":"sha256:44136fa355b3678a1146ad16f7e8649e94fb4fc21fe77e8310c060f61caaff8a"},"layers":[]}`))
	require.NoError(t, err)
	accs := []accModel.Accessory{}
	for _, dig := range strings.Fields(digests) {
		acc := &accmodeltesting.Accessory{}
		acc.On("GetData").Return(accModel.AccessoryData{Digest: dig})
		accs = append(accs, acc)
		artMgr.On("GetByDigest", mock.Anything, mock.Anything, dig).Return(&artifact.Artifact{
			Digest: dig, ManifestMediaType: ocispec.MediaTypeImageManifest, ArtifactType: "application/vnd.example.local",
		}, nil)
		cli.On("PullManifest", mock.Anything, dig).Return(mani, dig, nil)
	}
	testingmock.OnAnything(accMgr, "List").Return(accs, nil)
}

// referrersOf returns the digests of an index, separated by spaces.
func referrersOf(t *testing.T, body []byte) string {
	var index ocispec.Index
	require.NoError(t, json.Unmarshal(body, &index), string(body))
	digests := []string{}
	for _, desc := range index.Manifests {
		digests = append(digests, desc.Digest.String())
	}
	return strings.Join(digests, " ")
}

func TestCachedReferrersReadLocalPartFresh(t *testing.T) {
	require.NoError(t, libCache.Initialize(libCache.Memory, ""))
	origProject, origRegistry, origMgr := project.Ctl, registryCtl.Ctl, reg.Mgr
	defer func() { project.Ctl, registryCtl.Ctl, reg.Mgr = origProject, origRegistry, origMgr }()

	for _, failure := range []string{"upstream answers 500", "upstream marked unhealthy"} {
		t.Run(failure, func(t *testing.T) {
			down := false
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if !strings.Contains(r.URL.Path, "/referrers/") {
					return
				}
				if down {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.Header().Set("Content-Type", ocispec.MediaTypeImageIndex)
				_, _ = io.WriteString(w, `{"schemaVersion":2,"manifests":[{"digest":"sha256:upstream","size":1}]}`)
			}))
			defer upstream.Close()

			projects, registries, mgr := &projecttesting.Controller{}, &registrytesting.Controller{}, &regtesting.Manager{}
			project.Ctl, registryCtl.Ctl, reg.Mgr = projects, registries, mgr
			rg := &model.Registry{ID: 1, Type: model.RegistryTypeDockerRegistry, URL: upstream.URL, Status: model.Healthy}
			testingmock.OnAnything(projects, "GetByName").Return(&proModels.Project{
				Name: "proxy", RegistryID: 1, Metadata: map[string]string{proModels.ProMetaProxyReferrerAPI: "true"},
			}, nil)
			testingmock.OnAnything(registries, "Get").Return(rg, nil)
			testingmock.OnAnything(mgr, "Get").Return(rg, nil)

			repo := "proxy/library/" + strings.ReplaceAll(failure, " ", "-")
			dig := "sha256:" + strings.Repeat("c", 64)
			ask := func(local string) (string, string) {
				setLocalReferrers(t, local)
				req := httptest.NewRequest(http.MethodGet, "/v2/"+repo+"/referrers/"+dig, nil)
				req = req.WithContext(lib.WithArtifactInfo(req.Context(), lib.ArtifactInfo{ProjectName: "proxy", Repository: repo, Reference: dig, Digest: dig}))
				rec := httptest.NewRecorder()
				ProxyReferrerMiddleware()(http.NotFoundHandler()).ServeHTTP(rec, req)
				require.Equal(t, http.StatusOK, rec.Code)
				return referrersOf(t, rec.Body.Bytes()), rec.Header().Get("X-Total-Count")
			}

			got, total := ask("sha256:old")
			assert.Equal(t, "sha256:upstream sha256:old", got)
			assert.Equal(t, "2", total)

			down = true
			if failure == "upstream marked unhealthy" {
				rg.Status = model.Unhealthy
			}
			for _, tc := range []struct{ name, local, want, total string }{
				{"unchanged", "sha256:old", "sha256:upstream sha256:old", "2"},
				{"one added", "sha256:old sha256:new", "sha256:upstream sha256:old sha256:new", "3"},
				{"one deleted", "sha256:new", "sha256:upstream sha256:new", "2"},
				{"all deleted", "", "sha256:upstream", "1"},
			} {
				got, total := ask(tc.local)
				assert.Equal(t, tc.want, got, tc.name)
				assert.Equal(t, tc.total, total, tc.name)
			}
		})
	}
}

func TestServeCachedReferrersMergesLocal(t *testing.T) {
	require.NoError(t, libCache.Initialize(libCache.Memory, ""))
	setLocalReferrers(t, "sha256:local")
	const upstreamOnly = `{"manifests":[{"digest":"sha256:upstream"}]}`
	next := []string{`</v2/proxy/app/referrers/sha256:cc?n=1&next=abc>; rel="next"`}
	for name, tc := range map[string]struct {
		query, content string
		header         map[string][]string
		want, total    string
	}{
		"last page":     {"", upstreamOnly, map[string][]string{"X-Total-Count": {"5"}}, "sha256:upstream sha256:local", "6"},
		"not last page": {"", upstreamOnly, map[string][]string{"X-Total-Count": {"5"}, "Link": next}, "sha256:upstream", "5"},
		"other type":    {"?artifactType=application/vnd.example.other", upstreamOnly, nil, "sha256:upstream", "1"},
		"cached by an older version": {"", `{"manifests":[{"digest":"sha256:upstream"},{"digest":"sha256:local"}]}`,
			map[string][]string{"X-Total-Count": {"2"}}, "sha256:upstream sha256:local", "2"},
	} {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/v2/proxy/app/referrers/sha256:cc"+tc.query, nil)
			require.NoError(t, libCache.Default().Save(context.Background(), referrerCacheKey(req.URL.RequestURI()), referrerCache{Content: []byte(tc.content), Header: tc.header}))
			rec := httptest.NewRecorder()
			art := lib.ArtifactInfo{ProjectName: "proxy", Repository: "proxy/app", Reference: "sha256:cc"}
			require.NoError(t, serveCachedReferrers(rec, req, art, io.ErrUnexpectedEOF))

			assert.Equal(t, tc.want, referrersOf(t, rec.Body.Bytes()))
			assert.Equal(t, tc.total, rec.Header().Get("X-Total-Count"))
		})
	}
}
