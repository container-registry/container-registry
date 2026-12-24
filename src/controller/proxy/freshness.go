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
	"fmt"
	"hash/fnv"
	"time"

	"github.com/goharbor/harbor/src/lib"
	"github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/orm"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
)

// now is replaced in tests
var now = time.Now

// detach is replaced in tests, which have no database
var detach = orm.Copy

// tagCheck records the upstream digest of a tag and when it was asked for.
type tagCheck struct {
	Digest    string    `json:"digest"`
	CheckedAt time.Time `json:"checked_at"`
}

// upstreamMiss records when upstream answered 404 for a reference.
type upstreamMiss struct {
	CheckedAt time.Time `json:"checked_at"`
}

// recordScope keys records by project ID and upstream URL, so a recreated project or a changed endpoint starts clean.
func recordScope(projectID int64, upstream string) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(upstream))
	return fmt.Sprintf("%d:%x", projectID, h.Sum64())
}

func tagCheckKey(scope, repo, tag string) string {
	return fmt.Sprintf("proxycache:checked:%s:%s:%s", scope, repo, tag)
}

func upstreamMissKey(scope, repo, ref string) string {
	return fmt.Sprintf("proxycache:miss:%s:%s:%s", scope, repo, ref)
}

// keepsTagChecks reports whether tag checks are recorded; without them every pull asks upstream.
func (c *controller) keepsTagChecks(p *proModels.Project) bool {
	return c.cache != nil && p != nil && p.ProxyCacheRefreshWindow().Enabled()
}

// lastTagCheck returns the last recorded upstream digest of a tag and whether it is inside the refresh window.
func (c *controller) lastTagCheck(ctx context.Context, p *proModels.Project, upstream string, repo, tag string) (string, bool) {
	if !c.keepsTagChecks(p) {
		return "", false
	}
	var rec tagCheck
	if !c.fetchRecord(ctx, tagCheckKey(recordScope(p.ProjectID, upstream), repo, tag), &rec) || rec.Digest == "" {
		return "", false
	}
	return rec.Digest, p.ProxyCacheRefreshWindow().Fresh(rec.CheckedAt, now())
}

// upstreamStillHas asks upstream whether tag still has dig, for projects without tag records.
func upstreamStillHas(remote RemoteInterface, remoteRepo, tag, dig string) bool {
	exist, desc, err := remote.ManifestExist(remoteRepo, tag)
	if err != nil || !exist || desc == nil || desc.Digest == "" {
		return true
	}
	return string(desc.Digest) == dig
}

// tagStillUpstream reports whether dig is still the last recorded upstream digest of tag, checked right before a fill writes the tag.
func (c *controller) tagStillUpstream(ctx context.Context, p *proModels.Project, upstream string, repo, tag, dig string) bool {
	if c.cache == nil || p == nil {
		return true
	}
	var rec tagCheck
	if !c.fetchRecord(ctx, tagCheckKey(recordScope(p.ProjectID, upstream), repo, tag), &rec) || rec.Digest == "" {
		return true
	}
	return rec.Digest == dig
}

// saveTagCheck records the digest upstream answered to a check sent at asked, unless a later check already answered.
func (c *controller) saveTagCheck(ctx context.Context, p *proModels.Project, upstream string, repo, tag, dig string, asked time.Time) {
	if !c.keepsTagChecks(p) {
		// a record from before caching was turned off must not come back when it is turned on again
		c.clearTagCheck(ctx, p, upstream, repo, tag)
		return
	}
	if dig == "" {
		return
	}
	key := tagCheckKey(recordScope(p.ProjectID, upstream), repo, tag)
	var last tagCheck
	if c.fetchRecord(ctx, key, &last) && last.CheckedAt.After(asked) {
		return
	}
	// kept past the window so an unreachable upstream can still be answered with the last digest
	ttl := p.ProxyCacheRefreshWindow().TTL()
	if ttl > 0 {
		ttl += manifestListCacheInterval
	}
	c.saveRecord(ctx, key, tagCheck{Digest: dig, CheckedAt: asked}, ttl)
}

// recentMiss reports whether upstream answered 404 for ref inside the miss window.
func (c *controller) recentMiss(ctx context.Context, p *proModels.Project, upstream string, repo, ref string) bool {
	if c.cache == nil || p == nil || !p.ProxyCacheMissWindow().Enabled() {
		return false
	}
	var rec upstreamMiss
	if !c.fetchRecord(ctx, upstreamMissKey(recordScope(p.ProjectID, upstream), repo, ref), &rec) {
		return false
	}
	return p.ProxyCacheMissWindow().Fresh(rec.CheckedAt, now())
}

func (c *controller) saveMiss(ctx context.Context, p *proModels.Project, upstream string, repo, ref string) {
	if c.cache == nil || p == nil || !p.ProxyCacheMissWindow().Enabled() {
		return
	}
	// the reference is client-chosen, so a -1 window still gets a bounded record
	ttl := p.ProxyCacheMissWindow().TTL()
	if ttl == 0 {
		ttl = manifestListCacheInterval
	}
	c.saveRecord(ctx, upstreamMissKey(recordScope(p.ProjectID, upstream), repo, ref), upstreamMiss{CheckedAt: now()}, ttl)
}

func (c *controller) clearTagCheck(ctx context.Context, p *proModels.Project, upstream string, repo, tag string) {
	if c.cache != nil && p != nil {
		c.deleteRecord(ctx, tagCheckKey(recordScope(p.ProjectID, upstream), repo, tag))
	}
}

func (c *controller) clearMiss(ctx context.Context, p *proModels.Project, upstream string, repo, ref string) {
	if c.cache != nil && p != nil {
		c.deleteRecord(ctx, upstreamMissKey(recordScope(p.ProjectID, upstream), repo, ref))
	}
}

// dropDeletedIndex reports whether a fill stored the index dig before, and forgets the cached original if that copy is gone.
func (c *controller) dropDeletedIndex(ctx context.Context, repo, dig string) bool {
	if c.cache == nil || dig == "" {
		return false
	}
	var stored string
	if !c.fetchRecord(ctx, trimmedManifestKey(repo, dig), &stored) {
		return false
	}
	a, err := c.local.GetManifest(ctx, lib.ArtifactInfo{Repository: repo, Digest: stored})
	if err != nil {
		log.Warningf("failed to look up the stored index %s@%s: %v", repo, stored, err)
	}
	if err == nil && a == nil {
		orig := lib.ArtifactInfo{Repository: repo, Digest: dig}
		c.deleteRecord(ctx, manifestListKey(repo, orig))
		c.deleteRecord(ctx, manifestListContentTypeKey(repo, orig))
		c.deleteRecord(ctx, trimmedManifestKey(repo, dig))
	}
	return true
}

// restoreTag tags the stored index dig, so that later pulls of the tag find it locally. A skipped one is retried by the next pull.
func (c *controller) restoreTag(ctx context.Context, p *proModels.Project, upstream string, art lib.ArtifactInfo, dig string) {
	GoCacheFill("restore-tag:"+art.Repository, func() {
		bCtx := detach(ctx)
		if !c.tagStillUpstream(bCtx, p, upstream, art.Repository, art.Tag, dig) {
			return
		}
		stored := lib.ArtifactInfo{ProjectName: art.ProjectName, Repository: art.Repository, Digest: dig}
		if err := c.EnsureTag(bCtx, stored, art.Tag); err != nil {
			log.Debugf("failed to tag the cached index %s@%s as %s: %v", art.Repository, dig, art.Tag, err)
		}
	})
}

func (c *controller) deleteRecord(ctx context.Context, key string) {
	if err := c.cache.Delete(ctx, key); err != nil && !errors.Is(err, cache.ErrNotFound) {
		log.Warningf("failed to delete proxy cache record %s: %v", key, err)
	}
}

func (c *controller) fetchRecord(ctx context.Context, key string, v any) bool {
	err := c.cache.Fetch(ctx, key, v)
	if err == nil {
		return true
	}
	if !errors.Is(err, cache.ErrNotFound) {
		log.Warningf("failed to read proxy cache record %s, asking upstream: %v", key, err)
	}
	return false
}

func (c *controller) saveRecord(ctx context.Context, key string, v any, ttl time.Duration) {
	var exp []time.Duration
	if ttl > 0 { // no expiration argument keeps the record forever on every backend
		exp = append(exp, ttl)
	}
	if err := c.cache.Save(ctx, key, v, exp...); err != nil {
		log.Warningf("failed to save proxy cache record %s: %v", key, err)
	}
}
