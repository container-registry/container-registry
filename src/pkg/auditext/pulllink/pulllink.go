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
	"time"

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

// NoteTag remembers that client resolved tag to digest with a HEAD.
func NoteTag(ctx context.Context, client, digest, tag string) {
	save(ctx, "pull:tag:"+client+"|"+digest, tag)
}

// TakeTag returns the tag client resolved to digest and forgets it, so it names one GET.
func TakeTag(ctx context.Context, client, digest string) string {
	var tag string
	key := "pull:tag:" + client + "|" + digest
	if c := Store(); c != nil && c.Fetch(ctx, key, &tag) == nil {
		_ = c.Delete(ctx, key)
	}
	return tag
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
