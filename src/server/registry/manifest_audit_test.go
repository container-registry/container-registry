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


package registry

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/v2token"
	"github.com/goharbor/harbor/src/lib/cache"
	_ "github.com/goharbor/harbor/src/lib/cache/memory"
	"github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/auditext/pulllink"
)

const (
	indexDigest = "sha256:1111111111111111111111111111111111111111111111111111111111111111"
	amd64Digest = "sha256:2222222222222222222222222222222222222222222222222222222222222222"
	otherDigest = "sha256:3333333333333333333333333333333333333333333333333333333333333333"
	indexType   = "application/vnd.oci.image.index.v1+json"
	imageType   = "application/vnd.oci.image.manifest.v1+json"
)

var indexBody = []byte(`{"manifests":[{"digest":"` + amd64Digest + `","platform":{"os":"linux","architecture":"amd64"}}]}`)

func sharedCache(t *testing.T) {
	c, err := cache.New(cache.Memory)
	require.NoError(t, err)
	orig := pulllink.Store
	pulllink.Store = func() cache.Cache { return c }
	t.Cleanup(func() { pulllink.Store = orig })
}

// manifestRequest is a request from alice on the bearer token jti, or by basic auth when jti is empty.
func manifestRequest(method, repo, reference, remote, jti string) *http.Request {
	req := httptest.NewRequest(method, "/v2/"+repo+"/manifests/"+reference, nil)
	req.RemoteAddr = remote
	sc := security.Context(v2token.New(context.Background(), "alice", jti, nil))
	return req.WithContext(security.NewContext(req.Context(), sc))
}

func TestAuditPullDockerFlow(t *testing.T) {
	sharedCache(t)
	index := &artifact.Artifact{RepositoryName: "lib/app", Digest: indexDigest, ManifestMediaType: indexType}
	child := &artifact.Artifact{RepositoryName: "lib/app", Digest: amd64Digest, ManifestMediaType: imageType}

	// HEAD by tag is never audited but remembers the tag
	_, _, audit := auditPull(manifestRequest(http.MethodHead, "lib/app", "1.0", "10.0.0.1:4000", "head"), index, "1.0", nil)
	assert.False(t, audit)

	// GET of the index by digest is audited under the tag, on another token and connection
	tag, link, audit := auditPull(manifestRequest(http.MethodGet, "lib/app", indexDigest, "10.0.0.1:4001", "pull"), index, indexDigest, indexBody)
	assert.True(t, audit)
	assert.Equal(t, "1.0", tag)
	assert.Nil(t, link)

	// the platform manifest after its index is a row of its own that names the index
	want := &pulllink.Link{IndexDigest: indexDigest, Tag: "1.0", Platform: "linux/amd64"}
	for i := range 2 {
		_, link, audit = auditPull(manifestRequest(http.MethodGet, "lib/app", amd64Digest, fmt.Sprintf("10.0.0.1:%d", 4002+i), "pull"), child, amd64Digest, nil)
		assert.True(t, audit)
		assert.Equal(t, want, link)
	}

	// the same manifest on another token, or by basic auth, is a direct pull
	_, link, audit = auditPull(manifestRequest(http.MethodGet, "lib/app", amd64Digest, "10.0.0.1:4009", "other"), child, amd64Digest, nil)
	assert.True(t, audit)
	assert.Nil(t, link)
	_, link, audit = auditPull(manifestRequest(http.MethodGet, "lib/app", amd64Digest, "10.0.0.1:4010", ""), child, amd64Digest, nil)
	assert.True(t, audit)
	assert.Nil(t, link)
}

func TestAuditPullConcurrentMultiArch(t *testing.T) {
	sharedCache(t)
	const n = 128
	index := &artifact.Artifact{RepositoryName: "lib/race", Digest: indexDigest, ManifestMediaType: indexType}
	child := &artifact.Artifact{RepositoryName: "lib/race", Digest: amd64Digest, ManifestMediaType: imageType}
	var rows, linked atomic.Int64
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			remote, jti := "10.0.0.9:1", fmt.Sprintf("jti-%d", i)
			auditPull(manifestRequest(http.MethodHead, "lib/race", "1.0", remote, "head-"+jti), index, "1.0", nil)
			if _, _, audit := auditPull(manifestRequest(http.MethodGet, "lib/race", indexDigest, remote, jti), index, indexDigest, indexBody); audit {
				rows.Add(1)
			}
			_, link, audit := auditPull(manifestRequest(http.MethodGet, "lib/race", amd64Digest, remote, jti), child, amd64Digest, nil)
			if audit {
				rows.Add(1)
			}
			if link != nil && link.IndexDigest == indexDigest && link.Platform == "linux/amd64" {
				linked.Add(1)
			}
		})
	}
	wg.Wait()
	assert.Equal(t, int64(2*n), rows.Load(), "one row per manifest GET")
	assert.Equal(t, int64(n), linked.Load(), "every child names its index")
}

func TestAuditPullWithoutCacheStillAudits(t *testing.T) {
	orig := pulllink.Store
	pulllink.Store = func() cache.Cache { return nil }
	t.Cleanup(func() { pulllink.Store = orig })
	index := &artifact.Artifact{RepositoryName: "lib/nocache", Digest: indexDigest, ManifestMediaType: indexType}
	child := &artifact.Artifact{RepositoryName: "lib/nocache", Digest: amd64Digest, ManifestMediaType: imageType}
	_, _, audit := auditPull(manifestRequest(http.MethodGet, "lib/nocache", "1.0", "10.0.0.2:1", "t"), index, "1.0", indexBody)
	assert.True(t, audit)
	_, link, audit := auditPull(manifestRequest(http.MethodGet, "lib/nocache", amd64Digest, "10.0.0.2:1", "t"), child, amd64Digest, nil)
	assert.True(t, audit)
	assert.Nil(t, link)
}

func TestAuditPullUsesATagHintOnce(t *testing.T) {
	sharedCache(t)
	art := &artifact.Artifact{RepositoryName: "lib/once", Digest: otherDigest, ManifestMediaType: imageType}
	_, _, _ = auditPull(manifestRequest(http.MethodHead, "lib/once", "2.0", "10.0.0.3:4000", "a"), art, "2.0", nil)
	tag, _, _ := auditPull(manifestRequest(http.MethodGet, "lib/once", otherDigest, "10.0.0.3:4001", "b"), art, otherDigest, nil)
	assert.Equal(t, "2.0", tag)
	// a later pull by digest alone is not the tag pull
	tag, _, audit := auditPull(manifestRequest(http.MethodGet, "lib/once", otherDigest, "10.0.0.3:4002", "c"), art, otherDigest, nil)
	assert.True(t, audit)
	assert.Empty(t, tag)
}

func TestAuditPullByTagAndReplication(t *testing.T) {
	sharedCache(t)
	art := &artifact.Artifact{RepositoryName: "lib/single", Digest: otherDigest, ManifestMediaType: imageType}
	tag, _, audit := auditPull(manifestRequest(http.MethodGet, "lib/single", "2.0", "10.0.0.3:1", "a"), art, "2.0", nil)
	assert.True(t, audit)
	assert.Empty(t, tag, "a pull by tag carries its tag already")

	req := manifestRequest(http.MethodGet, "lib/single", "2.0", "10.0.0.3:1", "a")
	req.Header.Set("User-Agent", common.UserAgent)
	_, _, audit = auditPull(req, art, "2.0", nil)
	assert.False(t, audit)
}

func TestAuditPullByTagConsumesTheHint(t *testing.T) {
	sharedCache(t)
	art := &artifact.Artifact{RepositoryName: "lib/bytag", Digest: otherDigest, ManifestMediaType: imageType}
	_, _, _ = auditPull(manifestRequest(http.MethodHead, "lib/bytag", "3.0", "10.0.0.4:4000", "a"), art, "3.0", nil)
	_, _, _ = auditPull(manifestRequest(http.MethodGet, "lib/bytag", "3.0", "10.0.0.4:4001", "b"), art, "3.0", nil)
	tag, _, audit := auditPull(manifestRequest(http.MethodGet, "lib/bytag", otherDigest, "10.0.0.4:4002", "c"), art, otherDigest, nil)
	assert.True(t, audit)
	assert.Empty(t, tag, "the HEAD hint went with the GET by tag")
}

func TestAuditPullTagHintNamesEveryPullInFlight(t *testing.T) {
	for _, n := range []int{2, 128} {
		t.Run(fmt.Sprintf("%d pulls", n), func(t *testing.T) {
			sharedCache(t)
			repo := fmt.Sprintf("lib/inflight%d", n)
			index := &artifact.Artifact{RepositoryName: repo, Digest: indexDigest, ManifestMediaType: indexType}
			child := &artifact.Artifact{RepositoryName: repo, Digest: amd64Digest, ManifestMediaType: imageType}
			remote := "10.0.0.5:1"
			// every HEAD lands before any GET, as when N nodes behind one NAT resolve at once
			var wg sync.WaitGroup
			for i := range n {
				wg.Go(func() {
					auditPull(manifestRequest(http.MethodHead, repo, "1.0", remote, fmt.Sprintf("head-%d", i)), index, "1.0", nil)
				})
			}
			wg.Wait()
			// GETs in a fixed order keep the result independent of scheduling
			var tagged, childTagged int
			for i := range n {
				jti := fmt.Sprintf("pull-%d", i)
				if tag, _, _ := auditPull(manifestRequest(http.MethodGet, repo, indexDigest, remote, jti), index, indexDigest, indexBody); tag == "1.0" {
					tagged++
				}
				if _, link, _ := auditPull(manifestRequest(http.MethodGet, repo, amd64Digest, remote, jti), child, amd64Digest, nil); link != nil && link.Tag == "1.0" {
					childTagged++
				}
			}
			assert.Equal(t, n, tagged, "every index row names its tag")
			assert.Equal(t, n, childTagged, "every child row names the tag")
		})
	}
}

func TestAuditPullTwoTagsOnOneIndex(t *testing.T) {
	sharedCache(t)
	index := &artifact.Artifact{RepositoryName: "lib/twotags", Digest: indexDigest, ManifestMediaType: indexType}
	remote := "10.0.0.6:1"
	// v1 and v2 name the same index, pulled at once by one user+IP: nothing ties a HEAD to its GET
	_, _, _ = auditPull(manifestRequest(http.MethodHead, "lib/twotags", "v1", remote, "h1"), index, "v1", nil)
	_, _, _ = auditPull(manifestRequest(http.MethodHead, "lib/twotags", "v2", remote, "h2"), index, "v2", nil)
	for _, jti := range []string{"p1", "p2"} {
		tag, _, _ := auditPull(manifestRequest(http.MethodGet, "lib/twotags", indexDigest, remote, jti), index, indexDigest, indexBody)
		assert.Contains(t, []string{"v1", "v2"}, tag, "a row names a tag of this digest, maybe the other pull's")
	}
}

func TestAuditPullChildSharedByTwoIndexes(t *testing.T) {
	sharedCache(t)
	const index2Digest = "sha256:4444444444444444444444444444444444444444444444444444444444444444"
	index1 := &artifact.Artifact{RepositoryName: "lib/shared", Digest: indexDigest, ManifestMediaType: indexType}
	index2 := &artifact.Artifact{RepositoryName: "lib/shared", Digest: index2Digest, ManifestMediaType: indexType}
	child := &artifact.Artifact{RepositoryName: "lib/shared", Digest: amd64Digest, ManifestMediaType: imageType}
	index2Body := []byte(`{"manifests":[{"digest":"` + amd64Digest + `","platform":{"os":"linux","architecture":"amd64","variant":"v3"}}]}`)
	get := func(art *artifact.Artifact, body []byte) *pulllink.Link {
		_, link, _ := auditPull(manifestRequest(http.MethodGet, "lib/shared", art.Digest, "10.0.0.7:1", "tok"), art, art.Digest, body)
		return link
	}

	// each child GET names the index fetched last before it on the token
	get(index1, indexBody)
	assert.Equal(t, indexDigest, get(child, nil).IndexDigest)
	get(index2, index2Body)
	link := get(child, nil)
	assert.Equal(t, index2Digest, link.IndexDigest)
	assert.Equal(t, "linux/amd64/v3", link.Platform, "platform comes from the same index as the digest")

	// both indexes first, one child GET: it names the later index, never a blend of the two
	get(index1, indexBody)
	get(index2, index2Body)
	assert.Equal(t, &pulllink.Link{IndexDigest: index2Digest, Platform: "linux/amd64/v3"}, get(child, nil))
}

func TestAuditPullChildNeverTakesAnotherRepoOrToken(t *testing.T) {
	sharedCache(t)
	index := &artifact.Artifact{RepositoryName: "lib/a", Digest: indexDigest, ManifestMediaType: indexType}
	_, _, _ = auditPull(manifestRequest(http.MethodGet, "lib/a", indexDigest, "10.0.0.8:1", "tok"), index, indexDigest, indexBody)

	childB := &artifact.Artifact{RepositoryName: "lib/b", Digest: amd64Digest, ManifestMediaType: imageType}
	_, link, _ := auditPull(manifestRequest(http.MethodGet, "lib/b", amd64Digest, "10.0.0.8:1", "tok"), childB, amd64Digest, nil)
	assert.Nil(t, link, "same token, other repo")
	childA := &artifact.Artifact{RepositoryName: "lib/a", Digest: amd64Digest, ManifestMediaType: imageType}
	_, link, _ = auditPull(manifestRequest(http.MethodGet, "lib/a", amd64Digest, "10.0.0.8:1", "other"), childA, amd64Digest, nil)
	assert.Nil(t, link, "same repo, other token")
}

func TestAuditPullRowsCarryTheTagsOfTheHeads(t *testing.T) {
	for _, tc := range []struct {
		rounds     int
		headsFirst bool
	}{{1, true}, {43, true}, {43, false}} {
		t.Run(fmt.Sprintf("%d pulls, heads first %v", 3*tc.rounds, tc.headsFirst), func(t *testing.T) {
			sharedCache(t)
			index := &artifact.Artifact{RepositoryName: "lib/multiset", Digest: indexDigest, ManifestMediaType: indexType}
			var heads []string
			for range tc.rounds {
				heads = append(heads, "v1", "v1", "latest")
			}
			head := func(i int) {
				auditPull(manifestRequest(http.MethodHead, "lib/multiset", heads[i], "10.0.0.10:1", fmt.Sprintf("head-%d", i)), index, heads[i], nil)
			}
			rows := make([]string, len(heads))
			var wg sync.WaitGroup
			if tc.headsFirst {
				for i := range heads {
					wg.Go(func() { head(i) })
				}
				wg.Wait()
			}
			for i := range heads {
				wg.Go(func() {
					if !tc.headsFirst {
						head(i)
					}
					rows[i], _, _ = auditPull(manifestRequest(http.MethodGet, "lib/multiset", indexDigest, "10.0.0.10:1", fmt.Sprintf("pull-%d", i)), index, indexDigest, indexBody)
				})
			}
			wg.Wait()
			assert.ElementsMatch(t, heads, rows, "rows carry exactly the tags the HEADs resolved")
		})
	}
}
