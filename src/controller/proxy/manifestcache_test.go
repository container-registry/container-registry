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

package proxy

import (
	"context"
	"fmt"
	"testing"

	"github.com/docker/distribution"
	"github.com/docker/distribution/manifest"
	"github.com/docker/distribution/manifest/manifestlist"
	"github.com/docker/distribution/manifest/schema2"
	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/lib"
	testcache "github.com/goharbor/harbor/src/testing/lib/cache"
	"github.com/goharbor/harbor/src/testing/mock"

	v1 "github.com/opencontainers/image-spec/specs-go/v1"
)

const ociManifest = `{ 
	"schemaVersion": 2,
	"mediaType": "application/vnd.oci.image.manifest.v1+json",
	"config": {
			"mediaType": "application/vnd.example.config.v1+json",
			"digest": "sha256:5891b5b522d5df086d0ff0b110fbd9d21bb4fc7163af34d08286a2e846f6be03",
			"size": 123
	},
	"layers": [
			{
				"mediaType": "application/vnd.example.data.v1.tar+gzip",
				"digest": "sha256:e258d248fda94c63753607f7c4494ee0fcbe92f1a76bfdac795c9d84101eb317",
				"size": 1234
			}
	],
	"annotations": {
			"com.example.key1": "value1"
	}
}`

type CacheTestSuite struct {
	suite.Suite
	mCache      *ManifestCache
	mListCache  *ManifestListCache
	local       localInterfaceMock
	oldListWait int
	oldWait     int
	oldSleepSec int
}

func (suite *CacheTestSuite) SetupSuite() {
	suite.local = localInterfaceMock{}
	suite.mListCache = &ManifestListCache{local: &suite.local}
	suite.mCache = &ManifestCache{local: &suite.local}
	suite.oldListWait = maxManifestListWait
	suite.oldWait = maxManifestWait
	suite.oldSleepSec = sleepIntervalSec
	maxManifestListWait = 1
	maxManifestWait = 1
	sleepIntervalSec = 0
}

func (suite *CacheTestSuite) TearDownSuite() {
	maxManifestListWait = suite.oldListWait
	maxManifestWait = suite.oldWait
	sleepIntervalSec = suite.oldSleepSec
}
func (suite *CacheTestSuite) TestUpdateManifestList() {
	ctx := context.Background()
	amdDig := "sha256:1a9ec845ee94c202b2d5da74a24f0ed2058318bfa9879fa541efaecba272e86b"
	armDig := "sha256:92c7f9c92844bbbb5d0a101b22f7c2a7949e40f8ea90c8b3bc396879d95e899a"
	manifestList := manifestlist.ManifestList{
		Versioned: manifest.Versioned{
			SchemaVersion: 2,
			MediaType:     manifestlist.MediaTypeManifestList,
		},
		Manifests: []manifestlist.ManifestDescriptor{
			{
				Descriptor: distribution.Descriptor{
					Digest:    digest.Digest(amdDig),
					Size:      3253,
					MediaType: schema2.MediaTypeManifest,
				},
				Platform: manifestlist.PlatformSpec{
					Architecture: "amd64",
					OS:           "linux",
				},
			}, {
				Descriptor: distribution.Descriptor{
					Digest:    digest.Digest(armDig),
					Size:      3253,
					MediaType: schema2.MediaTypeManifest,
				},
				Platform: manifestlist.PlatformSpec{
					Architecture: "arm",
					OS:           "linux",
				},
			},
		},
	}
	manList := &manifestlist.DeserializedManifestList{
		ManifestList: manifestList,
	}
	artInfo1 := lib.ArtifactInfo{
		Repository: "library/hello-world",
		Digest:     amdDig,
		Tag:        "",
	}
	ar := &artifact.Artifact{}
	suite.local.On("GetManifest", ctx, artInfo1).Return(ar, nil)
	suite.local.On("GetManifest", ctx, mock.Anything).Return(nil, nil)

	newMan, err := suite.mListCache.updateManifestList(ctx, "library/hello-world", manList)
	suite.Require().Nil(err)
	suite.Assert().Equal(len(newMan.References()), 1)
}

func (suite *CacheTestSuite) TestPushManifestList() {
	ctx := context.Background()
	amdDig := "sha256:1a9ec845ee94c202b2d5da74a24f0ed2058318bfa9879fa541efaecba272e86b"
	armDig := "sha256:92c7f9c92844bbbb5d0a101b22f7c2a7949e40f8ea90c8b3bc396879d95e899a"
	manifestList := manifestlist.ManifestList{
		Versioned: manifest.Versioned{
			SchemaVersion: 2,
			MediaType:     manifestlist.MediaTypeManifestList,
		},
		Manifests: []manifestlist.ManifestDescriptor{
			{
				Descriptor: distribution.Descriptor{
					Digest:    digest.Digest(amdDig),
					Size:      3253,
					MediaType: schema2.MediaTypeManifest,
				},
				Platform: manifestlist.PlatformSpec{
					Architecture: "amd64",
					OS:           "linux",
				},
			}, {
				Descriptor: distribution.Descriptor{
					Digest:    digest.Digest(armDig),
					Size:      3253,
					MediaType: schema2.MediaTypeManifest,
				},
				Platform: manifestlist.PlatformSpec{
					Architecture: "arm",
					OS:           "linux",
				},
			},
		},
	}
	manList := &manifestlist.DeserializedManifestList{
		ManifestList: manifestList,
	}
	repo := "library/hello-world"
	artInfo1 := lib.ArtifactInfo{
		Repository: repo,
		Digest:     amdDig,
		Tag:        "",
	}
	ar := &artifact.Artifact{}
	_, payload, err := manList.Payload()
	suite.Nil(err)
	originDigest := digest.FromBytes(payload)

	suite.local.On("GetManifest", ctx, artInfo1).Return(ar, nil)
	suite.local.On("GetManifest", ctx, mock.Anything).Return(nil, nil)

	suite.local.On("PushManifest", repo, originDigest, mock.Anything).Return(fmt.Errorf("wrong digest"))
	suite.local.On("PushManifest", repo, mock.Anything, mock.Anything).Return(nil)
	suite.local.On("UpdatePullTime", ctx, mock.Anything).Return(nil)

	err = suite.mListCache.push(ctx, lib.ArtifactInfo{Repository: repo, Digest: string(originDigest)}, manList, nil)
	suite.Require().Nil(err)
	suite.local.AssertCalled(suite.T(), "UpdatePullTime", ctx, mock.Anything)
}

func (suite *CacheTestSuite) TestManifestCache_CacheContent() {
	defer suite.local.AssertExpectations(suite.T())

	manifest := ociManifest
	man, desc, err := distribution.UnmarshalManifest(v1.MediaTypeImageManifest, []byte(manifest))
	suite.Require().NoError(err)

	ctx := context.Background()
	repo := "library/hello-world"

	artInfo := lib.ArtifactInfo{
		Repository: repo,
		Digest:     string(desc.Digest),
		Tag:        "latest",
	}

	suite.local.On("CheckDependencies", ctx, artInfo.Repository, man).Once().Return([]distribution.Descriptor{})
	suite.local.On("PushManifest", artInfo.Repository, artInfo.Digest, man).Once().Return(nil)
	suite.local.On("PushManifest", artInfo.Repository, artInfo.Tag, man).Once().Return(nil)

	suite.mCache.CacheContent(ctx, repo, man, artInfo, nil, "", nil)
}

func (suite *CacheTestSuite) TestManifestCache_push_succeeds() {
	defer suite.local.AssertExpectations(suite.T())

	manifest := ociManifest
	man, desc, err := distribution.UnmarshalManifest(v1.MediaTypeImageManifest, []byte(manifest))
	suite.Require().NoError(err)

	repo := "library/hello-world"

	artInfo := lib.ArtifactInfo{
		Repository: repo,
		Digest:     string(desc.Digest),
		Tag:        "latest",
	}

	suite.local.On("PushManifest", artInfo.Repository, artInfo.Digest, man).Once().Return(nil)
	suite.local.On("PushManifest", artInfo.Repository, artInfo.Tag, man).Once().Return(nil)

	err = suite.mCache.push(context.Background(), artInfo, man, nil)
	suite.Assert().NoError(err)
}

func (suite *CacheTestSuite) TestManifestCache_push_fails() {
	defer suite.local.AssertExpectations(suite.T())

	manifest := ociManifest
	man, desc, err := distribution.UnmarshalManifest(v1.MediaTypeImageManifest, []byte(manifest))
	suite.Require().NoError(err)

	repo := "library/hello-world"

	artInfo := lib.ArtifactInfo{
		Repository: repo,
		Digest:     string(desc.Digest),
		Tag:        "latest",
	}

	digestErr := fmt.Errorf("error during manifest push referencing digest")
	tagErr := fmt.Errorf("error during manifest push referencing tag")
	suite.local.On("PushManifest", artInfo.Repository, artInfo.Digest, man).Once().Return(digestErr)
	suite.local.On("PushManifest", artInfo.Repository, artInfo.Tag, man).Once().Return(tagErr)

	err = suite.mCache.push(context.Background(), artInfo, man, nil)
	suite.Assert().Error(err)
	wrappedErr, isWrappedErr := err.(interface{ Unwrap() []error })
	suite.Assert().True(isWrappedErr)
	errs := wrappedErr.Unwrap()
	suite.Assert().Len(errs, 2)
	suite.Assert().Contains(errs, digestErr)
	suite.Assert().Contains(errs, tagErr)
}

func twoPlatformList(t *testing.T) (*manifestlist.DeserializedManifestList, string, string) {
	t.Helper()
	amdDig := "sha256:1a9ec845ee94c202b2d5da74a24f0ed2058318bfa9879fa541efaecba272e86b"
	armDig := "sha256:92c7f9c92844bbbb5d0a101b22f7c2a7949e40f8ea90c8b3bc396879d95e899a"
	desc := func(dig, arch string) manifestlist.ManifestDescriptor {
		return manifestlist.ManifestDescriptor{
			Descriptor: distribution.Descriptor{Digest: digest.Digest(dig), Size: 3253, MediaType: schema2.MediaTypeManifest},
			Platform:   manifestlist.PlatformSpec{Architecture: arch, OS: "linux"},
		}
	}
	list, err := manifestlist.FromDescriptors([]manifestlist.ManifestDescriptor{desc(amdDig, "amd64"), desc(armDig, "arm")})
	if err != nil {
		t.Fatal(err)
	}
	return list, amdDig, armDig
}

// A GET by tag must leave the cached index tagged, not only reachable by digest.
func TestManifestListCache_PushTagsIndexOnTagGet(t *testing.T) {
	oldWait, oldSleep := maxManifestListWait, sleepIntervalSec
	maxManifestListWait, sleepIntervalSec = 1, 0
	defer func() { maxManifestListWait, sleepIntervalSec = oldWait, oldSleep }()

	ctx := context.Background()
	repo := "hub/library/busybox"
	list, amdDig, armDig := twoPlatformList(t)
	_, payload, err := list.Payload()
	if err != nil {
		t.Fatal(err)
	}
	origDig := string(digest.FromBytes(payload))

	local := &localInterfaceMock{}
	// only the amd64 child is cached, so the pushed index is trimmed and has a new digest
	local.On("GetManifest", ctx, lib.ArtifactInfo{Repository: repo, Digest: amdDig}).Return(&artifact.Artifact{}, nil)
	local.On("GetManifest", ctx, lib.ArtifactInfo{Repository: repo, Digest: armDig}).Return(nil, nil)
	local.On("GetManifest", ctx, mock.Anything).Return(nil, nil)
	local.On("PushManifest", repo, mock.Anything, mock.Anything).Return(nil)
	local.On("UpdatePullTime", ctx, mock.Anything).Return(nil)

	c := testcache.NewCache(t)
	var trimmedDig string
	c.On("Save", ctx, trimmedManifestKey(repo, origDig), mock.Anything).Run(func(args mock.Arguments) {
		trimmedDig = args.String(2)
	}).Return(nil).Once()

	m := &ManifestListCache{local: local, cache: c}
	if err := m.push(ctx, lib.ArtifactInfo{Repository: repo, Digest: origDig, Tag: "latest"}, list, nil); err != nil {
		t.Fatal(err)
	}
	if trimmedDig == "" || trimmedDig == origDig {
		t.Fatalf("trimmed digest not cached under the original digest, got %q", trimmedDig)
	}
	local.AssertCalled(t, "PushManifest", repo, trimmedDig, mock.Anything)
	local.AssertCalled(t, "PushManifest", repo, "latest", mock.Anything)
	local.AssertNotCalled(t, "PushManifest", repo, origDig, mock.Anything)
}

// A GET by digest pushes by the trimmed digest only, and an untagged ctx must not write an empty-digest key.
func TestManifestListCache_PushDigestGetDoesNotTag(t *testing.T) {
	oldWait, oldSleep := maxManifestListWait, sleepIntervalSec
	maxManifestListWait, sleepIntervalSec = 1, 0
	defer func() { maxManifestListWait, sleepIntervalSec = oldWait, oldSleep }()

	ctx := context.Background()
	repo := "hub/library/busybox"
	list, _, _ := twoPlatformList(t)
	_, payload, err := list.Payload()
	if err != nil {
		t.Fatal(err)
	}
	origDig := string(digest.FromBytes(payload))

	local := &localInterfaceMock{}
	local.On("GetManifest", ctx, mock.Anything).Return(&artifact.Artifact{}, nil).Times(2)
	local.On("GetManifest", ctx, mock.Anything).Return(nil, nil)
	local.On("PushManifest", repo, mock.Anything, mock.Anything).Return(nil)
	local.On("UpdatePullTime", ctx, mock.Anything).Return(nil)

	c := testcache.NewCache(t)
	c.On("Save", ctx, trimmedManifestKey(repo, origDig), origDig).Return(nil).Once()

	m := &ManifestListCache{local: local, cache: c}
	if err := m.push(ctx, lib.ArtifactInfo{Repository: repo, Digest: origDig}, list, nil); err != nil {
		t.Fatal(err)
	}
	local.AssertCalled(t, "PushManifest", repo, origDig, mock.Anything)
	local.AssertNumberOfCalls(t, "PushManifest", 1)
}

// An index that is already cached is not pushed again, but its pull time is still updated.
func TestManifestListCache_PushAlreadyCachedUpdatesPullTime(t *testing.T) {
	oldWait, oldSleep := maxManifestListWait, sleepIntervalSec
	maxManifestListWait, sleepIntervalSec = 1, 0
	defer func() { maxManifestListWait, sleepIntervalSec = oldWait, oldSleep }()

	ctx := context.Background()
	repo := "hub/library/busybox"
	list, _, _ := twoPlatformList(t)
	_, payload, err := list.Payload()
	if err != nil {
		t.Fatal(err)
	}
	origDig := string(digest.FromBytes(payload))
	cached := &artifact.Artifact{}
	cached.Digest = origDig

	local := &localInterfaceMock{}
	local.On("GetManifest", ctx, mock.Anything).Return(cached, nil)
	local.On("UpdatePullTime", ctx, lib.ArtifactInfo{Repository: repo, Digest: origDig}).Return(nil).Once()

	m := &ManifestListCache{local: local}
	if err := m.push(ctx, lib.ArtifactInfo{Repository: repo, Digest: origDig}, list, nil); err != nil {
		t.Fatal(err)
	}
	local.AssertNotCalled(t, "PushManifest", mock.Anything, mock.Anything, mock.Anything)
	local.AssertExpectations(t)
}

func TestCacheTestSuite(t *testing.T) {
	suite.Run(t, &CacheTestSuite{})
}

// A fill whose digest is no longer the tag's upstream digest stores its manifest by digest only.
func TestManifestCache_PushStaleFillKeepsTag(t *testing.T) {
	man, desc, err := distribution.UnmarshalManifest(v1.MediaTypeImageManifest, []byte(ociManifest))
	require.NoError(t, err)
	repo := "library/hello-world"
	art := lib.ArtifactInfo{Repository: repo, Digest: string(desc.Digest), Tag: "latest"}

	local := &localInterfaceMock{}
	local.On("PushManifest", repo, art.Digest, man).Once().Return(nil)
	m := &ManifestCache{local: local}
	require.NoError(t, m.push(context.Background(), art, man, func(context.Context) bool { return false }))
	local.AssertExpectations(t)
	local.AssertNotCalled(t, "PushManifest", repo, "latest", man)
}

// An index fill whose digest is no longer the tag's upstream digest stores the index by digest only.
func TestManifestListCache_PushStaleFillKeepsTag(t *testing.T) {
	oldWait, oldSleep := maxManifestListWait, sleepIntervalSec
	maxManifestListWait, sleepIntervalSec = 1, 0
	defer func() { maxManifestListWait, sleepIntervalSec = oldWait, oldSleep }()

	ctx := context.Background()
	repo := "hub/library/busybox"
	list, _, _ := twoPlatformList(t)
	_, payload, err := list.Payload()
	if err != nil {
		t.Fatal(err)
	}
	origDig := string(digest.FromBytes(payload))

	local := &localInterfaceMock{}
	local.On("GetManifest", ctx, mock.Anything).Return(&artifact.Artifact{}, nil).Times(2)
	local.On("GetManifest", ctx, mock.Anything).Return(nil, nil)
	local.On("PushManifest", repo, origDig, mock.Anything).Once().Return(nil)
	local.On("UpdatePullTime", ctx, mock.Anything).Return(nil)
	c := testcache.NewCache(t)
	c.On("Save", ctx, trimmedManifestKey(repo, origDig), origDig).Return(nil).Once()

	m := &ManifestListCache{local: local, cache: c}
	stale := func(context.Context) bool { return false }
	if err := m.push(ctx, lib.ArtifactInfo{Repository: repo, Digest: origDig, Tag: "latest"}, list, stale); err != nil {
		t.Fatal(err)
	}
	local.AssertExpectations(t)
	local.AssertNotCalled(t, "PushManifest", repo, "latest", mock.Anything)
}
