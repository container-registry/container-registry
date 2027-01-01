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

package cosign

import (
	"context"
	"errors"
	"fmt"
	"testing"

	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/artifact"
	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg/accessory"
	"github.com/goharbor/harbor/src/pkg/accessory/model"
	pkgartifact "github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/distribution"
	artifacttesting "github.com/goharbor/harbor/src/testing/controller/artifact"
	ormtesting "github.com/goharbor/harbor/src/testing/lib/orm"
	accessorytesting "github.com/goharbor/harbor/src/testing/pkg/accessory"
)

func TestCreateAccessory(t *testing.T) {
	const (
		repo          = "library/hello-world"
		subjectDigest = "sha256:e5785cb0c62cebbed4965129bae371f0589cadd6d84798fb58c2c5f9e237efd9"
	)
	art := &artifact.Artifact{Artifact: pkgartifact.Artifact{ID: 2, RepositoryName: repo, Digest: "sha256:signature", Size: 1024}}
	subjectArt := &artifact.Artifact{Artifact: pkgartifact.Artifact{ID: 1}}
	errDB := errors.New("db down")

	cases := []struct {
		name       string
		layerType  string
		subjectErr error
		createErr  error
		wantCreate bool
		wantErr    error
	}{
		{name: "no signature layer", layerType: ocispec.MediaTypeImageLayerGzip},
		{name: "signature", layerType: mediaTypeCosignLayer, wantCreate: true},
		{name: "subject missing", layerType: mediaTypeCosignLayer, subjectErr: liberrors.NotFoundError(nil), wantCreate: true},
		{name: "subject lookup fails", layerType: mediaTypeCosignLayer, subjectErr: errDB, wantErr: errDB},
		{name: "already recorded", layerType: mediaTypeCosignLayer, createErr: liberrors.ConflictError(nil), wantCreate: true},
		{name: "create fails", layerType: mediaTypeCosignLayer, createErr: errDB, wantCreate: true, wantErr: errDB},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctl, mgr := &artifacttesting.Controller{}, &accessorytesting.Manager{}
			oldCtl, oldMgr := artifact.Ctl, accessory.Mgr
			artifact.Ctl, accessory.Mgr = ctl, mgr
			t.Cleanup(func() { artifact.Ctl, accessory.Mgr = oldCtl, oldMgr })

			manifest, _, err := distribution.UnmarshalManifest(ocispec.MediaTypeImageManifest, fmt.Appendf(nil,
				`{"schemaVersion":2,"config":{"mediaType":%q,"size":2,"digest":%q},"layers":[{"mediaType":%q,"size":2,"digest":%q}]}`,
				ocispec.MediaTypeImageConfig, subjectDigest, tc.layerType, subjectDigest))
			require.NoError(t, err)

			want := model.AccessoryData{
				ArtifactID: 2, SubArtifactID: 1, SubArtifactRepo: repo, SubArtifactDigest: subjectDigest,
				Size: 1024, Digest: "sha256:signature", Type: model.TypeCosignSignature,
			}
			if tc.layerType == mediaTypeCosignLayer {
				found := subjectArt
				if tc.subjectErr != nil {
					found, want.SubArtifactID = nil, 0
				}
				ctl.On("GetByReference", mock.Anything, repo, subjectDigest, mock.Anything).Return(found, tc.subjectErr).Once()
			}
			if tc.wantCreate {
				mgr.On("Create", mock.Anything, want).Return(int64(1), tc.createErr).Once()
			}

			ctx := orm.NewContext(context.Background(), &ormtesting.FakeOrmer{})
			require.ErrorIs(t, CreateAccessory(ctx, art, manifest, subjectDigest), tc.wantErr)
			ctl.AssertExpectations(t)
			mgr.AssertExpectations(t)
		})
	}
}
