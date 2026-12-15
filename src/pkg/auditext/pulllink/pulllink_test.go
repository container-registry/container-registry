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


package pulllink

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/cache"
	_ "github.com/goharbor/harbor/src/lib/cache/memory"
	_ "github.com/goharbor/harbor/src/lib/cache/redis"
)

func useMemory(t *testing.T) {
	c, err := cache.New(cache.Memory)
	require.NoError(t, err)
	orig := Store
	Store = func() cache.Cache { return c }
	t.Cleanup(func() { Store = orig })
}

func TestTagNamesOneGet(t *testing.T) {
	useMemory(t)
	ctx := context.Background()
	NoteTag(ctx, "alice|10.0.0.1|lib/app", "sha256:i", "1.0")
	assert.Equal(t, "1.0", TakeTag(ctx, "alice|10.0.0.1|lib/app", "sha256:i"))
	assert.Empty(t, TakeTag(ctx, "alice|10.0.0.1|lib/app", "sha256:i"))
}

func TestIndexLinksItsManifestsOnItsToken(t *testing.T) {
	useMemory(t)
	ctx := context.Background()
	body := []byte(`{"manifests":[{"digest":"sha256:a","platform":{"os":"linux","architecture":"arm64","variant":"v8"}},{"digest":"sha256:s"}]}`)
	NoteIndex(ctx, "jti1", "lib/app", "sha256:i", "1.0", body)

	link, ok := Find(ctx, "jti1", "lib/app", "sha256:a")
	assert.True(t, ok)
	assert.Equal(t, Link{IndexDigest: "sha256:i", Tag: "1.0", Platform: "linux/arm64/v8"}, link)
	link, ok = Find(ctx, "jti1", "lib/app", "sha256:a")
	assert.True(t, ok, "repeat pulls on the token stay linked")
	assert.Equal(t, "sha256:i", link.IndexDigest)
	link, ok = Find(ctx, "jti1", "lib/app", "sha256:s")
	assert.True(t, ok)
	assert.Empty(t, link.Platform)

	_, ok = Find(ctx, "jti2", "lib/app", "sha256:a")
	assert.False(t, ok, "another token pulls directly")
	_, ok = Find(ctx, "", "lib/app", "sha256:a")
	assert.False(t, ok, "basic auth has no token")
}

func TestNoCacheNoLink(t *testing.T) {
	orig := Store
	Store = func() cache.Cache { return nil }
	t.Cleanup(func() { Store = orig })
	ctx := context.Background()
	NoteTag(ctx, "c", "d", "t")
	NoteIndex(ctx, "jti", "r", "sha256:i", "", []byte(`{"manifests":[{"digest":"sha256:a"}]}`))
	assert.Empty(t, TakeTag(ctx, "c", "d"))
	_, ok := Find(ctx, "jti", "r", "sha256:a")
	assert.False(t, ok)
}

func TestTwoCoresTakeEachTagOnce(t *testing.T) {
	addr := os.Getenv("_REDIS_URL_CORE")
	if addr == "" {
		t.Skip("no redis")
	}
	// two clients on one redis stand for two cores, taken in turn
	var cores [2]cache.Cache
	for i := range cores {
		c, err := cache.New(cache.Redis, cache.Address(addr), cache.Prefix("cache:"))
		require.NoError(t, err)
		cores[i] = c
	}
	var turn atomic.Int64
	orig := Store
	Store = func() cache.Cache { return cores[turn.Add(1)%2] }
	t.Cleanup(func() { Store = orig })

	ctx := context.Background()
	client := fmt.Sprintf("alice|10.0.0.1|lib/two-cores|%d", time.Now().UnixNano())
	var heads []string
	for range 43 {
		heads = append(heads, "v1", "v1", "latest")
	}
	var wg sync.WaitGroup
	for _, tag := range heads {
		wg.Go(func() { NoteTag(ctx, client, "sha256:i", tag) })
	}
	wg.Wait()
	rows := make([]string, len(heads))
	for i := range heads {
		wg.Go(func() { rows[i] = TakeTag(ctx, client, "sha256:i") })
	}
	wg.Wait()
	assert.ElementsMatch(t, heads, rows, "each HEAD names exactly one GET")
	assert.Empty(t, TakeTag(ctx, client, "sha256:i"), "a later pull by digest finds no hint")
}
