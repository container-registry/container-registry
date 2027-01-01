//go:build db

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
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/cache/redis"
)

func TestRedisOrder(t *testing.T) {
	address := os.Getenv("_REDIS_URL_CORE")
	if address == "" {
		address = "redis://localhost:6379/0"
	}
	c, err := cache.New(cache.Redis, cache.Address(address), cache.Prefix("cache:"))
	require.NoError(t, err)
	r := newRecords(c, time.Now().UnixNano())
	r.keep = 2
	set := r.key("order", "", "")
	t.Cleanup(func() { c.(*redis.Cache).Del(t.Context(), set) })
	for _, k := range []string{"a", "b", "a", "c"} { // a is written again, so b is the oldest
		require.NoError(t, r.put(t.Context(), r.key("test", "", k), k, time.Minute))
	}
	for k, want := range map[string]bool{"a": true, "b": false, "c": true} {
		var v string
		ok, err := r.fetch(t.Context(), r.key("test", "", k), &v)
		require.NoError(t, err)
		assert.Equal(t, want, ok, k)
	}
	size, err := c.(*redis.Cache).ZCard(t.Context(), set).Result()
	require.NoError(t, err)
	assert.Equal(t, int64(2), size)
}
