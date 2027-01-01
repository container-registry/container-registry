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

package subject

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/docker/distribution/manifest/schema2"
	"github.com/opencontainers/go-digest"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/proxycachesecret"
	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/lib"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg/accessory"
	"github.com/goharbor/harbor/src/pkg/accessory/model"
	pkgartifact "github.com/goharbor/harbor/src/pkg/artifact"
	artifacttesting "github.com/goharbor/harbor/src/testing/controller/artifact"
	ormtesting "github.com/goharbor/harbor/src/testing/lib/orm"
	accessorytesting "github.com/goharbor/harbor/src/testing/pkg/accessory"
)

func TestCreateAccessory(t *testing.T) {
	const repo = "library/hello-world"
	subjectDigest := digest.FromString("subject")
	art := &artifact.Artifact{Artifact: pkgartifact.Artifact{ID: 2, RepositoryName: repo, Digest: "sha256:signature", Size: 1024}}
	subjectArt := &artifact.Artifact{Artifact: pkgartifact.Artifact{ID: 1}}
	nydusLayers := []ocispec.Descriptor{{Annotations: map[string]string{layerAnnotationNydusBootstrap: "true"}}}
	errDB := errors.New("db down")

	cases := []struct {
		name         string
		configType   string
		artifactType string
		layers       []ocispec.Descriptor
		noSubject    bool
		subjectErr   error
		createErr    error
		proxyCache   bool
		wantType     string
		wantErr      error
	}{
		{name: "no subject", noSubject: true},
		{name: "unknown type", configType: "application/vnd.example", wantType: model.TypeSubject},
		{name: "oci image", configType: ocispec.MediaTypeImageConfig, wantType: model.TypeSubject},
		{name: "nydus", configType: schema2.MediaTypeImageConfig, layers: nydusLayers, wantType: model.TypeNydusAccelerator},
		{name: "notation", configType: mediaTypeNotationLayer, wantType: model.TypeNotationSignature},
		{name: "cosign config", configType: mediaTypeCosignConfig, wantType: model.TypeCosignSignature},
		{name: "artifact type wins", configType: mediaTypeNotationLayer, artifactType: mediaTypeCosignArtifactType, wantType: model.TypeCosignSignature},
		{name: "sbom", configType: mediaTypeHarborSBOM, wantType: model.TypeHarborSBOM},
		{name: "buildkit", artifactType: mediaTypeBuildKitAttestation, wantType: model.TypeInTotoAttestation},
		{name: "proxy cache", configType: mediaTypeNotationLayer, proxyCache: true, wantType: model.TypeNotationSignature},
		{name: "subject missing", configType: mediaTypeNotationLayer, subjectErr: liberrors.NotFoundError(nil), wantType: model.TypeNotationSignature},
		{name: "subject lookup fails", subjectErr: errDB, wantErr: errDB},
		{name: "already recorded", configType: mediaTypeNotationLayer, createErr: liberrors.ConflictError(nil), wantType: model.TypeNotationSignature},
		{name: "create fails", configType: mediaTypeNotationLayer, createErr: errDB, wantType: model.TypeNotationSignature, wantErr: errDB},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctl, mgr := &artifacttesting.Controller{}, &accessorytesting.Manager{}
			oldCtl, oldMgr := artifact.Ctl, accessory.Mgr
			artifact.Ctl, accessory.Mgr = ctl, mgr
			t.Cleanup(func() { artifact.Ctl, accessory.Mgr = oldCtl, oldMgr })

			ctx := orm.NewContext(context.Background(), &ormtesting.FakeOrmer{})
			mf := &ocispec.Manifest{ArtifactType: tc.artifactType, Config: ocispec.Descriptor{MediaType: tc.configType}, Layers: tc.layers}
			want := model.AccessoryData{
				ArtifactID: 2, SubArtifactID: 1, SubArtifactRepo: repo, SubArtifactDigest: subjectDigest.String(),
				Size: 1024, Digest: "sha256:signature", Type: tc.wantType, Source: sourceLocal,
			}
			if tc.proxyCache {
				ctx = security.NewContext(ctx, proxycachesecret.NewSecurityContext(repo))
				want.Source = sourceProxyCache
			}
			if !tc.noSubject {
				mf.Subject = &ocispec.Descriptor{Digest: subjectDigest}
				found := subjectArt
				if tc.subjectErr != nil {
					found, want.SubArtifactID = nil, 0
				}
				ctl.On("GetByReference", mock.Anything, repo, subjectDigest.String(), mock.Anything).Return(found, tc.subjectErr).Once()
			}
			if tc.wantType != "" {
				mgr.On("Create", mock.Anything, want).Return(int64(1), tc.createErr).Once()
			}

			require.ErrorIs(t, CreateAccessory(ctx, art, mf), tc.wantErr)
			ctl.AssertExpectations(t)
			mgr.AssertExpectations(t)
		})
	}
}

func TestMiddlewareCreateFails(t *testing.T) {
	ctl, mgr := &artifacttesting.Controller{}, &accessorytesting.Manager{}
	oldCtl, oldMgr := artifact.Ctl, accessory.Mgr
	artifact.Ctl, accessory.Mgr = ctl, mgr
	t.Cleanup(func() { artifact.Ctl, accessory.Mgr = oldCtl, oldMgr })

	ctl.On("GetByReference", mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(&artifact.Artifact{}, nil)
	mgr.On("Create", mock.Anything, mock.Anything).Return(int64(0), errors.New("db down")).Once()
	mgr.On("List", mock.Anything, mock.Anything).Return(nil, nil).Maybe()

	ctx := orm.NewContext(context.Background(), &ormtesting.FakeOrmer{})
	ctx = lib.WithArtifactInfo(ctx, lib.ArtifactInfo{Repository: "library/hello-world", Reference: "latest"})
	body := strings.NewReader(`{"subject":{"digest":"` + digest.FromString("subject").String() + `"}}`)
	req := httptest.NewRequest(http.MethodPut, "/v2/library/hello-world/manifests/latest", body).WithContext(ctx)
	res := httptest.NewRecorder()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) })

	Middleware()(next).ServeHTTP(res, req)

	require.Equal(t, http.StatusInternalServerError, res.Code)
	require.Empty(t, res.Header().Get("OCI-Subject"))
	mgr.AssertExpectations(t)
}
