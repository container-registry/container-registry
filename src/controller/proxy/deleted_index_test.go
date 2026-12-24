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
	"context"
	"maps"
	"testing"
	"time"

	"github.com/docker/distribution"
	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/controller/tag"
	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/errors"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
)

// indexRig fills one index through the real cache handler, over a local store keyed by tag and digest.
type indexRig struct {
	*freshnessRig
	localInterface
	list    distribution.Manifest
	ct      string
	dig     string // what upstream serves
	stored  string // what Harbor stores, another digest when the index is trimmed
	content map[string]*artifact.Artifact
}

func newIndexRig(t *testing.T, trimmed bool) *indexRig {
	oldWait, oldSleep := maxManifestListWait, sleepIntervalSec
	maxManifestListWait, sleepIntervalSec = 1, 0
	t.Cleanup(func() { maxManifestListWait, sleepIntervalSec = oldWait, oldSleep })

	list, amdDig, armDig := twoPlatformList(t)
	ct, payload, err := list.Payload()
	require.NoError(t, err)
	r := &indexRig{freshnessRig: newFreshnessRig(t), list: list, ct: ct, dig: string(digest.FromBytes(payload)), content: map[string]*artifact.Artifact{}}
	r.child(amdDig)
	if !trimmed {
		r.child(armDig)
	}
	r.ctl.local = r
	r.upstreamDigest(r.dig)
	return r
}

func (r *indexRig) GetManifest(_ context.Context, art lib.ArtifactInfo) (*artifact.Artifact, error) {
	return r.content[getReference(art)], nil
}

func (r *indexRig) PushManifest(_ string, ref string, man distribution.Manifest) error {
	_, payload, err := man.Payload()
	r.stored = string(digest.FromBytes(payload))
	a := &artifact.Artifact{}
	a.Digest = r.stored
	r.content[ref] = a
	return err
}

func (r *indexRig) UpdatePullTime(context.Context, lib.ArtifactInfo) error { return nil }

func (r *indexRig) child(dig string) {
	a := &artifact.Artifact{}
	a.Digest = dig
	r.content[dig] = a
}

func (r *indexRig) fill(art lib.ArtifactInfo) {
	art.Digest = r.dig
	(&ManifestListCache{local: r, cache: r.ctl.cache}).CacheContent(context.Background(), "", r.list, art, nil, r.ct, nil)
}

// deleteAll is what deleting the repository does to the local store.
func (r *indexRig) deleteAll() { r.content = map[string]*artifact.Artifact{} }

func (r *indexRig) serve(p *proModels.Project, art lib.ArtifactInfo) (string, error) {
	ok, man, err := r.ctl.UseLocalManifest(context.Background(), art, r.remote, p, testUpstream)
	if err != nil || !ok {
		return "", err
	}
	if man == nil {
		return "local", nil
	}
	return man.Digest, nil
}

func forBothIndexes(t *testing.T, f func(t *testing.T, r *indexRig, p *proModels.Project)) {
	for name, trimmed := range map[string]bool{"full": false, "trimmed": true} {
		t.Run(name, func(t *testing.T) {
			r := newIndexRig(t, trimmed)
			p := proxyProject(map[string]string{proModels.ProMetaProxyCacheRefreshDuration: "-1"})
			got, err := r.serve(p, tagArt)
			require.NoError(t, err)
			require.Empty(t, got)
			r.fill(tagArt)
			require.Equal(t, trimmed, r.stored != r.dig)
			got, err = r.serve(p, tagArt)
			require.NoError(t, err)
			require.Equal(t, r.dig, got)
			require.Equal(t, 1, r.heads(), "a stored index inside the window needs no upstream call")
			f(t, r, p)
		})
	}
}

func TestDeletedIndexThenMovedUpstream(t *testing.T) {
	forBothIndexes(t, func(t *testing.T, r *indexRig, p *proModels.Project) {
		r.deleteAll()
		r.upstreamDigest(digestB)
		got, err := r.serve(p, tagArt)
		require.NoError(t, err)
		require.Empty(t, got, "the old index must not be served")
		require.Equal(t, 1, r.heads())
	})
}

func TestDeletedIndexThenRemovedUpstream(t *testing.T) {
	forBothIndexes(t, func(t *testing.T, r *indexRig, p *proModels.Project) {
		r.deleteAll()
		r.upstreamMissing()
		_, err := r.serve(p, tagArt)
		require.True(t, errors.IsNotFoundErr(err))
	})
}

func TestDeletedIndexUpstreamDown(t *testing.T) {
	forBothIndexes(t, func(t *testing.T, r *indexRig, p *proModels.Project) {
		r.deleteAll()
		r.upstreamDown()
		for range 2 {
			_, err := r.serve(p, tagArt)
			require.Error(t, err)
		}
	})
}

func TestDeletedIndexDigestPullAsksUpstream(t *testing.T) {
	forBothIndexes(t, func(t *testing.T, r *indexRig, p *proModels.Project) {
		byDigest := lib.ArtifactInfo{ProjectName: "hub", Repository: tagArt.Repository, Digest: r.dig}
		r.upstreamMissing()
		_, err := r.serve(p, byDigest)
		require.NoError(t, err)
		require.Zero(t, r.heads(), "a stored index is served by digest without an upstream call")

		r.deleteAll()
		_, err = r.serve(p, byDigest)
		require.True(t, errors.IsNotFoundErr(err))
	})
}

// A deleted index is fetched once more, and pulls during that fill do not each ask upstream.
func TestDeletedIndexIsFilledAgain(t *testing.T) {
	r := newIndexRig(t, false)
	p := newProjectDefaults()
	_, err := r.serve(p, tagArt)
	require.NoError(t, err)
	children := maps.Clone(r.content)
	r.fill(tagArt)

	r.deleteAll()
	got, err := r.serve(p, tagArt)
	require.NoError(t, err)
	require.Empty(t, got, "an unchanged index is fetched again, so that it is stored again")
	require.Equal(t, 2, r.heads())

	art := tagArt
	art.Digest = r.dig
	// the fill has saved the original and waits for the children
	r.ctl.saveOriginal(t, art, r.list, r.ct)
	for range 5 {
		got, err = r.serve(p, tagArt)
		require.NoError(t, err)
		require.Equal(t, r.dig, got)
	}
	require.Equal(t, 2, r.heads(), "pulls during the fill use the record")

	r.content = children
	r.fill(tagArt)
	_, err = r.serve(p, tagArt)
	require.NoError(t, err)
	require.Equal(t, 2, r.heads())
}

func (c *controller) saveOriginal(t *testing.T, art lib.ArtifactInfo, man distribution.Manifest, ct string) {
	_, payload, err := man.Payload()
	require.NoError(t, err)
	require.NoError(t, c.cache.Save(context.Background(), manifestListKey(art.Repository, art), payload))
	require.NoError(t, c.cache.Save(context.Background(), manifestListContentTypeKey(art.Repository, art), ct))
}

type tagRecorder struct {
	tag.Controller
	ensured chan string
}

func (r *tagRecorder) Ensure(_ context.Context, _, _ int64, name string) (int64, error) {
	r.ensured <- name
	return 0, errors.New("nothing to update in this test")
}

func recordTags(t *testing.T) *tagRecorder {
	tags := &tagRecorder{ensured: make(chan string, 1)}
	origCtl, origDetach := tag.Ctl, detach
	tag.Ctl, detach = tags, context.WithoutCancel
	t.Cleanup(func() {
		waitCacheFills()
		tag.Ctl, detach = origCtl, origDetach
	})
	return tags
}

// waitCacheFills returns once every background task has given its slot back.
func waitCacheFills() {
	for range cap(cacheFillSem) {
		cacheFillSem <- struct{}{}
	}
	for range cap(cacheFillSem) {
		<-cacheFillSem
	}
}

// A restore that runs after the tag moved upstream must not bring the old index back.
func TestStaleRestoreKeepsTag(t *testing.T) {
	r := newIndexRig(t, false)
	p := newProjectDefaults()
	r.fill(tagArt)
	delete(r.content, tagArt.Tag)
	r.ctl.saveTagCheck(context.Background(), p, testUpstream, tagArt.Repository, tagArt.Tag, digestB, r.clock)

	tags := recordTags(t)
	r.ctl.restoreTag(context.Background(), p, testUpstream, tagArt, r.dig)
	waitCacheFills()
	require.Empty(t, tags.ensured)
}

// An index stored under one tag gets its missing tag back after one upstream check.
func TestMissingTagOfStoredIndexIsRestored(t *testing.T) {
	r := newIndexRig(t, true)
	p := newProjectDefaults()
	_, err := r.serve(p, tagArt)
	require.NoError(t, err)
	r.fill(tagArt)
	delete(r.content, tagArt.Tag)

	tags := recordTags(t)

	got, err := r.serve(p, tagArt)
	require.NoError(t, err)
	require.Equal(t, r.dig, got)
	require.Equal(t, 2, r.heads(), "a missing tag asks upstream")
	select {
	case name := <-tags.ensured:
		require.Equal(t, tagArt.Tag, name)
	case <-time.After(5 * time.Second):
		t.Fatal("the tag was not restored")
	}
}
