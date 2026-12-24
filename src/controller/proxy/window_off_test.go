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

package proxy

import (
	"maps"
	"testing"
	"time"

	"github.com/docker/distribution"
	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/errors"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	testproxy "github.com/goharbor/harbor/src/testing/controller/proxy"
)

// forOff runs f for a project without durations, as 2.16.1 left it, and for one with both set to 0.
func forOff(t *testing.T, f func(t *testing.T, p *proModels.Project)) {
	for name, meta := range map[string]map[string]string{
		"unset": nil,
		"zero":  {proModels.ProMetaProxyCacheRefreshDuration: "0", proModels.ProMetaProxyCacheMissDuration: "0"},
	} {
		t.Run(name, func(t *testing.T) { f(t, proxyProject(meta)) })
	}
}

func TestOffTagPullAsksEveryTime(t *testing.T) {
	forOff(t, func(t *testing.T, p *proModels.Project) {
		r := newFreshnessRig(t)
		r.localDigest(digestA)
		r.upstreamDigest(digestA)
		for n := 1; n <= 3; n++ {
			useLocal, err := r.pull(p, tagArt)
			require.NoError(t, err)
			require.True(t, useLocal)
			require.Equal(t, n, r.heads())
		}
		r.upstreamDigest(digestB)
		useLocal, err := r.pull(p, tagArt)
		require.NoError(t, err)
		require.False(t, useLocal, "a moved tag is fetched at once")

		r.upstreamMissing()
		_, err = r.pull(p, tagArt)
		require.True(t, errors.IsNotFoundErr(err), "a removed tag is gone at once")

		r.upstreamDown()
		useLocal, err = r.pull(p, tagArt)
		require.NoError(t, err)
		require.True(t, useLocal)
	})
}

func TestOffRemembersNo404(t *testing.T) {
	forOff(t, func(t *testing.T, p *proModels.Project) {
		r := newFreshnessRig(t)
		r.localDigest("")
		r.upstreamMissing()
		for n := 1; n <= 3; n++ {
			_, err := r.pull(p, tagArt)
			require.True(t, errors.IsNotFoundErr(err))
			require.Equal(t, n, r.heads())
		}
	})
}

func TestOffIndexPull(t *testing.T) {
	forOff(t, func(t *testing.T, p *proModels.Project) {
		r := newIndexRig(t, true)
		r.fill(tagArt)
		byDigest := lib.ArtifactInfo{ProjectName: "hub", Repository: tagArt.Repository, Digest: r.dig}
		for n, art := range []lib.ArtifactInfo{tagArt, byDigest, tagArt, byDigest} {
			got, err := r.serve(p, art)
			require.NoError(t, err)
			require.Equal(t, r.dig, got)
			require.Equal(t, n+1, r.heads())
		}

		r.upstreamDown()
		got, err := r.serve(p, tagArt)
		require.NoError(t, err)
		require.Equal(t, "local", got)
		_, err = r.serve(p, byDigest)
		require.Error(t, err)

		r.deleteAll()
		_, err = r.serve(p, tagArt)
		require.Error(t, err)
		r.upstreamMissing()
		for _, art := range []lib.ArtifactInfo{tagArt, byDigest} {
			_, err = r.serve(p, art)
			require.True(t, errors.IsNotFoundErr(err))
		}
		r.upstreamDigest(digestB)
		got, err = r.serve(p, tagArt)
		require.NoError(t, err)
		require.Empty(t, got)
	})
}

// A deleted index that did not change upstream is fetched and stored again, not answered from Redis.
func TestOffDeletedIndexIsFetchedAgain(t *testing.T) {
	forOff(t, func(t *testing.T, p *proModels.Project) {
		for _, trimmed := range []bool{false, true} {
			r := newIndexRig(t, trimmed)
			byDigest := lib.ArtifactInfo{ProjectName: "hub", Repository: tagArt.Repository, Digest: r.dig}
			for _, art := range []lib.ArtifactInfo{tagArt, byDigest} {
				children := maps.Clone(r.content)
				r.fill(tagArt)
				r.deleteAll()
				got, err := r.serve(p, art)
				require.NoError(t, err)
				require.Empty(t, got)
				r.content = children
			}
			require.Equal(t, 2, r.heads())
		}
	})
}

// A record from before caching was turned off must not serve an old digest once it is on again.
func TestOffDropsTheOldRecord(t *testing.T) {
	r := newIndexRig(t, false)
	on := newProjectDefaults()
	_, err := r.serve(on, tagArt)
	require.NoError(t, err)
	r.fill(tagArt)

	r.upstreamDigest(digestB)
	_, err = r.serve(proxyProject(nil), tagArt)
	require.NoError(t, err)
	r.clock = r.clock.Add(time.Hour)
	got, err := r.serve(on, tagArt)
	require.NoError(t, err)
	require.Empty(t, got)
	require.Equal(t, 2, r.heads())
}

func TestUpstreamStillHas(t *testing.T) {
	for _, tc := range []struct {
		name  string
		exist bool
		desc  *distribution.Descriptor
		err   error
		want  bool
	}{
		{"same digest", true, &distribution.Descriptor{Digest: digest.Digest(digestA)}, nil, true},
		{"tag moved", true, &distribution.Descriptor{Digest: digest.Digest(digestB)}, nil, false},
		{"head failed", false, nil, errors.New("boom"), true},
		{"tag gone", false, nil, nil, true},
		{"no digest header", true, &distribution.Descriptor{}, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			remote := &testproxy.RemoteInterface{}
			remote.On("ManifestExist", "library/app", "latest").Return(tc.exist, tc.desc, tc.err).Once()
			require.Equal(t, tc.want, upstreamStillHas(remote, "library/app", "latest", digestA))
			remote.AssertExpectations(t)
		})
	}
}
