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
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	liberrors "github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

// indexKey holds everything that decides what an endpoint answers, so a changed login never reads the old index.
type indexKey struct {
	id                      int64
	url, user, password, ca string
	insecure                bool
}

func keyOf(r *model.Registry) indexKey {
	key := indexKey{id: r.ID, url: r.URL, ca: r.CACertificate, insecure: r.Insecure}
	if r.Credential != nil {
		key.user, key.password = r.Credential.AccessKey, r.Credential.AccessSecret
	}
	return key
}

type cachedIndex struct {
	index   index // nil after a failure with nothing to fall back to
	version *indexVersion
	size    int64
	err     error
	next    time.Time // of the refresh
	used    time.Time
}

// indexCache keeps the parsed indexes in this process. Redis would add nothing:
// a chart that is not stored yet needs upstream anyway.
type indexCache struct {
	mu      sync.Mutex
	entries map[indexKey]*cachedIndex
	size    int64 // of all entries and of the index that is read
	limit   int64
	turn    chan struct{} // to parse, one at a time
	flights singleflight.Group
	now     func() time.Time
}

const (
	maxIndexMemory = 128 << 20 // of all indexes of this process
	turnWait       = 10 * time.Second
	roomRetry      = 10 * time.Second // see errFull
)

// Neither says anything about upstream, so neither is remembered.
var (
	errFull = liberrors.ServiceUnavailableError(errors.New("the indexes of chart repositories in use take all the memory they may")).WithRetryAfter("10")
	errBusy = liberrors.ServiceUnavailableError(errors.New("other indexes of chart repositories are being read")).WithRetryAfter("10")
)

// reading is one index on its way into the cache.
type reading struct {
	cache *indexCache
	taken int64
	turn  bool
}

func (r *reading) start(ctx context.Context) error {
	timer := time.NewTimer(turnWait)
	defer timer.Stop()
	select {
	case r.cache.turn <- struct{}{}:
		r.turn = true
		return nil
	case <-timer.C:
	case <-ctx.Done():
	}
	return errBusy
}

func (r *reading) take(bytes int64) error {
	if r.taken+bytes > r.cache.limit {
		return fmt.Errorf("the index of this chart repository alone needs more than the %d MB that all indexes may take: %w", r.cache.limit>>20, errFull)
	}
	if err := r.cache.take(bytes); err != nil {
		return err
	}
	r.taken += bytes
	return nil
}

func (r *reading) end() {
	if r.turn {
		<-r.cache.turn
	}
}

// take makes room for bytes and drops indexes for it that nobody used lately.
func (c *indexCache) take(bytes int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	for c.size+bytes > c.limit {
		if !c.dropOldest() {
			return errFull
		}
	}
	c.size += bytes
	return nil
}

func (c *indexCache) dropOldest() bool {
	var oldest *indexKey
	for k, e := range c.entries {
		if e.size > 0 && c.spare(k, e) && (oldest == nil || e.used.Before(c.entries[*oldest].used)) {
			oldest = &k
		}
	}
	if oldest == nil {
		return false
	}
	c.drop(*oldest)
	return true
}

// spare reports whether an index may go when another one needs its room.
func (c *indexCache) spare(_ indexKey, e *cachedIndex) bool { return c.now().Sub(e.used) > indexTTL }

func (c *indexCache) drop(key indexKey) {
	c.size -= c.entries[key].size
	delete(c.entries, key)
}

func newIndexCache() *indexCache {
	return &indexCache{entries: map[indexKey]*cachedIndex{}, limit: maxIndexMemory, turn: make(chan struct{}, 1), now: time.Now}
}

// get returns the index of a chart repository, refreshed when it is due. While
// upstream fails, the last index is served.
func (c *indexCache) get(key indexKey, up *client) (index, error) {
	if e := c.lookup(key); e != nil && c.now().Before(e.next) {
		return e.index, e.err
	}
	v, _, _ := c.flights.Do(fmt.Sprintf("%#v", key), func() (any, error) {
		old := c.lookup(key)
		if old != nil && c.now().Before(old.next) { // the flight before this one did it
			return old, nil
		}
		e := c.refresh(up, old)
		c.store(key, e)
		return e, nil
	})
	e := v.(*cachedIndex)
	return e.index, e.err
}

func (c *indexCache) lookup(key indexKey) *cachedIndex {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := c.entries[key]
	if e != nil {
		e.used = c.now()
	}
	return e
}

func (c *indexCache) store(key indexKey, e *cachedIndex) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e.used = c.now()
	if old := c.entries[key]; old != nil {
		c.drop(key)
	}
	c.entries[key] = e
	c.dropIdle()
	// nobody may ask again, and an index can take 20 MB
	time.AfterFunc(indexIdle+indexTTL, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		c.dropIdle()
	})
}

func (c *indexCache) dropIdle() {
	for k, e := range c.entries {
		if c.now().Sub(e.used) > indexIdle {
			c.drop(k)
		}
	}
}

func (c *indexCache) give(bytes int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.size -= bytes
}

// again returns the old index as a new entry.
func (c *indexCache) again(old *cachedIndex, version *indexVersion, wait time.Duration) *cachedIndex {
	c.give(-old.size)
	return &cachedIndex{index: old.index, version: version, size: old.size, next: c.now().Add(wait)}
}

// retryWait is how long upstream is left alone after a failure.
func retryWait(err error) time.Duration {
	seconds, _ := strconv.Atoi(liberrors.RetryAfter(err))
	return min(max(time.Duration(seconds)*time.Second, indexRetry), maxRetryWait)
}

func (c *indexCache) refresh(up *client, old *cachedIndex) *cachedIndex {
	ctx, cancel := context.WithTimeout(context.Background(), indexTimeout)
	defer cancel()
	var version *indexVersion
	if old != nil && old.index != nil {
		version = old.version
	}
	r := &reading{cache: c}
	defer r.end()
	idx, version, err := up.fetchIndex(ctx, version, r)
	if err != nil || idx == nil {
		c.give(r.taken)
	}
	switch {
	case err == nil && idx == nil:
		return c.again(old, version, indexTTL)
	case err == nil:
		return &cachedIndex{index: idx, version: version, size: r.taken, next: c.now().Add(indexTTL)}
	case old != nil && old.index != nil && !refused(err):
		log.Warningf("failed to refresh the index of chart repository %s, serving the last one: %v", up.base.Redacted(), err)
		return c.again(old, old.version, retryWait(err))
	case errors.Is(err, errBusy): // the turn of another read says nothing about this repository
		return &cachedIndex{err: err, next: c.now()}
	case errors.Is(err, errFull): // as long as the Retry-After of the answer, so that nobody downloads the index meanwhile
		return &cachedIndex{err: err, next: c.now().Add(roomRetry)}
	}
	return &cachedIndex{err: err, next: c.now().Add(retryWait(err))}
}
