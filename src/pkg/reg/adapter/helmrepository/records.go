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

package helmrepository

import (
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"sync"
	"time"

	"github.com/opencontainers/go-digest"
	goredis "github.com/redis/go-redis/v9"

	"github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/cache/redis"
	"github.com/goharbor/harbor/src/lib/errors"
)

const (
	releaseTTL = 7 * 24 * time.Hour
	// publicTTL is for repositories a client names.
	publicTTL = 24 * time.Hour
	// artifactExtra keeps an artifact longer than the release that names it.
	artifactExtra = time.Hour
	// uncheckedTTL is for a version without a digest in the index: only its content tells that it changed.
	uncheckedTTL = indexTTL
	refusalTTL   = indexTTL
	// maxRecordKeys bounds what one endpoint keeps in Redis, about a thousand versions. The oldest go first.
	maxRecordKeys = 5000
	maxRefusal    = 2000
)

// record says what became of a version that was asked for and where its content
// is. What Harbor makes itself, as the manifest, is made again from there.
type record struct {
	Origin         string // of the chart repository
	Chart, Version string
	URL            string // of the chart
	Digest         digest.Digest
	Size           int64 // of the manifest
	Config         digest.Digest
	Layers         []layer
}

// release is what the index must say for the same artifact.
func (r *record) release() *release {
	rel := &release{Version: r.Version, URLs: []string{r.URL}}
	for _, l := range r.Layers {
		if l.URL != "" {
			rel.Digests = append(rel.Digests, l.Digest.Encoded())
		}
	}
	return rel
}

// records keeps them in the shared cache: the request for a blob may reach
// another core than the one for its manifest.
type records struct {
	cache      cache.Cache
	order      keyOrder
	registryID int64
	keep       int64
}

func newRecords(c cache.Cache, registryID int64) *records {
	r := &records{cache: c, registryID: registryID, keep: maxRecordKeys, order: &memoryOrder{}}
	if shared, ok := c.(*redis.Cache); ok {
		r.order = redisOrder{shared.Client}
	}
	return r
}

func (r *records) key(kind, repository, id string) string {
	return "helmrepository:" + strconv.FormatInt(r.registryID, 10) + ":" + kind + ":" + repository + ":" + id
}

// outcome is what became of a release: an artifact or the reason there is none.
type outcome struct {
	Digest  digest.Digest
	Refusal string
	Gone    bool // the refusal is that upstream has no file
}

// fingerprint changes whenever the index says something else about a release.
func fingerprint(origin string, rel *release) string {
	raw, _ := json.Marshal([]any{origin, rel}) // strings only
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// ofRelease returns the record of the artifact built for a release, or nil.
func (r *records) ofRelease(ctx context.Context, repository, origin string, rel *release) (*record, error) {
	var o outcome
	if ok, err := r.fetch(ctx, r.key("release", repository, fingerprint(origin, rel)), &o); !ok {
		return nil, err
	}
	if o.Refusal != "" {
		return nil, (&refusal{error: errors.New(o.Refusal), gone: o.Gone}).coded()
	}
	return r.ofDigest(ctx, repository, o.Digest)
}

// ofDigest returns the record that a manifest, config or layer digest belongs to, or nil.
func (r *records) ofDigest(ctx context.Context, repository string, d digest.Digest) (*record, error) {
	manifest := d
	if _, err := r.fetch(ctx, r.key("blob", repository, d.String()), &manifest); err != nil {
		return nil, err
	}
	rec := &record{}
	if ok, err := r.fetch(ctx, r.key("artifact", repository, manifest.String()), rec); !ok {
		return nil, err
	}
	return rec, nil
}

func (r *records) fetch(ctx context.Context, key string, v any) (bool, error) {
	err := r.cache.Fetch(ctx, key, v)
	if errors.Is(err, cache.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

func (r *records) save(ctx context.Context, repository, origin string, rel *release, rec *record, ttl time.Duration) error {
	if err := r.put(ctx, r.key("artifact", repository, rec.Digest.String()), rec, ttl+artifactExtra); err != nil {
		return err
	}
	blobs := []digest.Digest{rec.Config}
	for _, l := range rec.Layers {
		blobs = append(blobs, l.Digest)
	}
	for _, d := range blobs {
		if err := r.put(ctx, r.key("blob", repository, d.String()), rec.Digest, ttl+artifactExtra); err != nil {
			return err
		}
	}
	if len(rel.Digests) == 0 {
		ttl = uncheckedTTL
	}
	return r.put(ctx, r.key("release", repository, fingerprint(origin, rel)), outcome{Digest: rec.Digest}, ttl)
}

func (r *records) forget(ctx context.Context, repository string, d digest.Digest) error {
	return r.cache.Delete(ctx, r.key("artifact", repository, d.String()))
}

func (r *records) saveRefusal(ctx context.Context, repository, origin string, rel *release, no *refusal) error {
	text := no.Error()
	return r.put(ctx, r.key("release", repository, fingerprint(origin, rel)), outcome{Refusal: text[:min(len(text), maxRefusal)], Gone: no.gone}, refusalTTL)
}

func (r *records) put(ctx context.Context, key string, value any, ttl time.Duration) error {
	oldest, err := r.order.add(ctx, r.key("order", "", ""), key, r.keep)
	if err != nil {
		return err
	}
	for _, k := range oldest {
		if err := r.cache.Delete(ctx, k); err != nil {
			return err
		}
	}
	return r.cache.Save(ctx, key, value, ttl)
}

// keyOrder remembers when keys were written.
type keyOrder interface {
	// add notes a key as the newest of a set and takes out the oldest ones past keep.
	add(ctx context.Context, set, key string, keep int64) ([]string, error)
}

type redisOrder struct{ *goredis.Client }

func (o redisOrder) add(ctx context.Context, set, key string, keep int64) ([]string, error) {
	pipe := o.TxPipeline()
	pipe.ZAdd(ctx, set, goredis.Z{Score: float64(time.Now().UnixMicro()), Member: key})
	pipe.Expire(ctx, set, releaseTTL+artifactExtra)
	count := pipe.ZCard(ctx, set)
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}
	if count.Val() <= keep {
		return nil, nil
	}
	popped, err := o.ZPopMin(ctx, set, count.Val()-keep).Result()
	keys := make([]string, 0, len(popped))
	for _, z := range popped {
		if k, ok := z.Member.(string); ok {
			keys = append(keys, k)
		}
	}
	return keys, err
}

// memoryOrder is for a cache in memory, as in tests, which has a single set.
type memoryOrder struct {
	mu   sync.Mutex
	keys []string
}

func (o *memoryOrder) add(_ context.Context, _, key string, keep int64) ([]string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i:i], o.keys[i+1:]...)
			break
		}
	}
	o.keys = append(o.keys, key)
	past := max(int64(len(o.keys))-keep, 0)
	oldest := o.keys[:past:past]
	o.keys = o.keys[past:]
	return oldest, nil
}

// artifactCache keeps the artifacts built last in this process, so that one
// pull reads its chart once for the manifest and the config.
type artifactCache struct {
	mu      sync.Mutex
	entries map[string]*list.Element
	order   *list.List // newest first
	size    int
	limit   int
}

type keptArtifact struct {
	key string
	art *ociArtifact
}

const maxArtifactMemory = 32 << 20

var artifacts = newArtifactCache(maxArtifactMemory)

func newArtifactCache(limit int) *artifactCache {
	return &artifactCache{entries: map[string]*list.Element{}, order: list.New(), limit: limit}
}

func (c *artifactCache) get(key string) *ociArtifact {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[key]
	if e == nil {
		return nil
	}
	c.order.MoveToFront(e)
	return e.Value.(*keptArtifact).art
}

func (c *artifactCache) put(key string, art *ociArtifact) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[key]; e != nil {
		c.drop(e)
	}
	c.entries[key] = c.order.PushFront(&keptArtifact{key: key, art: art})
	c.size += art.bytes()
	for c.size > c.limit {
		c.drop(c.order.Back())
	}
}

func (c *artifactCache) drop(e *list.Element) {
	kept := c.order.Remove(e).(*keptArtifact)
	delete(c.entries, kept.key)
	c.size -= kept.art.bytes()
}
