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
