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

// Package pulllink links the manifest requests of one client pull in the
// shared cache, so each audit row can say which pull it belongs to. A
// missing note only leaves a row less detailed; it never drops one.
package pulllink

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/log"
)

// ttl bounds how long a HEAD or an index GET names the requests that follow it.
const ttl = time.Minute

// Link is what an index GET on the same token says about a manifest it names.
type Link struct {
	IndexDigest string
	Tag         string
	Platform    string
}

// Store returns the cache shared by all core instances, nil when none is set up.
var Store = cache.Default

// tagQueue is the redis client inside the shared cache: Cache has no atomic take, its list ops do.
type tagQueue interface {
	TxPipelined(ctx context.Context, fn func(redis.Pipeliner) error) ([]redis.Cmder, error)
	LPop(ctx context.Context, key string) *redis.StringCmd
}

// memMu makes a take atomic on a memory cache, which only this process sees.
var memMu sync.Mutex

// NoteTag queues the tag client resolved to digest with a HEAD, one entry per HEAD.
func NoteTag(ctx context.Context, client, digest, tag string) {
	key := tagKey(client, digest)
	var err error
	switch c := Store().(type) {
	case nil:
		return
	case tagQueue:
		_, err = c.TxPipelined(ctx, func(p redis.Pipeliner) error {
			p.RPush(ctx, key, tag)
			p.Expire(ctx, key, ttl)
			return nil
		})
	default:
		memMu.Lock()
		defer memMu.Unlock()
		var tags []string
		_ = c.Fetch(ctx, key, &tags)
		err = c.Save(ctx, key, append(tags, tag), ttl)
	}
	if err != nil {
		log.G(ctx).Debugf("pull audit tag not saved: %v", err)
	}
}

// TakeTag returns one tag a HEAD queued for client and digest, so each HEAD names one GET.
func TakeTag(ctx context.Context, client, digest string) string {
	key := tagKey(client, digest)
	switch c := Store().(type) {
	case nil:
		return ""
	case tagQueue:
		tag, _ := c.LPop(ctx, key).Result()
		return tag
	default:
		memMu.Lock()
		defer memMu.Unlock()
		var tags []string
		if c.Fetch(ctx, key, &tags) != nil || len(tags) == 0 {
			return ""
		}
		_ = c.Save(ctx, key, tags[1:], ttl)
		return tags[0]
	}
}

func tagKey(client, digest string) string {
	return "cache:pull:tag:" + client + "|" + digest
}

// NoteIndex links each manifest an index names to that index for the rest of the token's pull.
func NoteIndex(ctx context.Context, token, repo, indexDigest, tag string, body []byte) {
	if token == "" {
		return
	}
	var index struct {
		Manifests []struct {
			Digest   string `json:"digest"`
			Platform *struct {
				OS           string `json:"os"`
				Architecture string `json:"architecture"`
				Variant      string `json:"variant"`
			} `json:"platform"`
		} `json:"manifests"`
	}
	if json.Unmarshal(body, &index) != nil {
		return
	}
	for _, m := range index.Manifests {
		link := Link{IndexDigest: indexDigest, Tag: tag}
		if p := m.Platform; p != nil && p.OS != "" {
			link.Platform = p.OS + "/" + p.Architecture
			if p.Variant != "" {
				link.Platform += "/" + p.Variant
			}
		}
		save(ctx, childKey(token, repo, m.Digest), link)
	}
}

// Find returns the link an index GET on the same token left for digest.
func Find(ctx context.Context, token, repo, digest string) (Link, bool) {
	var link Link
	c := Store()
	if token == "" || c == nil {
		return link, false
	}
	return link, c.Fetch(ctx, childKey(token, repo, digest), &link) == nil
}

func childKey(token, repo, digest string) string {
	return "pull:child:" + token + "|" + repo + "|" + digest
}

func save(ctx context.Context, key string, value any) {
	c := Store()
	if c == nil {
		return
	}
	if err := c.Save(ctx, key, value, ttl); err != nil {
		log.G(ctx).Debugf("pull audit link not saved: %v", err)
	}
}
