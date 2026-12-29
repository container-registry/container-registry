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
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

type upstream struct {
	*httptest.Server
	hits, notModified int
	status            int
	user              string
}

func newUpstream(t *testing.T) *upstream {
	u := &upstream{status: http.StatusOK}
	u.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u.hits++
		u.user, _, _ = r.BasicAuth()
		switch {
		case r.URL.Path != "/charts/index.yaml":
			w.WriteHeader(http.StatusTeapot)
		case u.status != http.StatusOK:
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(u.status)
		case r.Header.Get("If-None-Match") == `"1"`:
			u.notModified++
			w.WriteHeader(http.StatusNotModified)
		default:
			w.Header().Set("ETag", `"1"`)
			_, _ = w.Write([]byte(smallIndex))
		}
	}))
	t.Cleanup(u.Close)
	return u
}

func TestIndexCache(t *testing.T) {
	up := newUpstream(t)
	registry := &model.Registry{ID: 1, URL: up.URL + "/charts/", Credential: &model.Credential{AccessKey: "demo", AccessSecret: "x"}}
	client, err := newClient(registry)
	require.NoError(t, err)
	cache, now := newIndexCache(), time.Now()
	cache.now = func() time.Time { return now }
	get := func() (index, error) { return cache.get(keyOf(registry), client) }

	for range 3 {
		idx, err := get()
		require.NoError(t, err)
		assert.Len(t, idx["demo"], 2)
	}
	assert.Equal(t, 1, up.hits)
	assert.Equal(t, "demo", up.user)

	now = now.Add(indexTTL)
	idx, err := get()
	require.NoError(t, err)
	assert.Len(t, idx["demo"], 2)
	assert.Equal(t, 1, up.notModified)

	// upstream fails: the last index stays, and upstream is not asked for each request
	now, up.status = now.Add(indexTTL), http.StatusBadGateway
	for range 3 {
		idx, err = get()
		require.NoError(t, err)
		assert.Len(t, idx["demo"], 2)
	}
	assert.Equal(t, 3, up.hits)

	// upstream withdrew the login
	now, up.status = now.Add(indexRetry), http.StatusUnauthorized
	_, err = get()
	assert.ErrorContains(t, err, "/charts/index.yaml answered 401")

	now, up.status = now.Add(indexRetry), http.StatusTooManyRequests
	_, err = get()
	assert.True(t, errors.IsRateLimitError(err))
	assert.Equal(t, "7", errors.RetryAfter(err))

	// another login is another index
	up.status, registry.Credential = http.StatusOK, nil
	client, err = newClient(registry)
	require.NoError(t, err)
	_, err = get()
	require.NoError(t, err)
	assert.Empty(t, up.user)
	assert.Len(t, cache.entries, 2)
	now = now.Add(indexIdle + time.Second)
	_, err = get()
	require.NoError(t, err)
	assert.Len(t, cache.entries, 1, "an unused index is dropped")
}

// numbered is an upstream for each id, all with the same small index.
func numbered(t *testing.T, up *upstream, id int64) (indexKey, *client) {
	t.Helper()
	r := &model.Registry{ID: id, URL: up.URL + "/charts"}
	client, err := newClient(r)
	require.NoError(t, err)
	return keyOf(r), client
}

func TestIndexMemoryIsBounded(t *testing.T) {
	setRoomWait(t, time.Millisecond)
	up := newUpstream(t)
	cache, now := newIndexCache(), time.Now()
	cache.now = func() time.Time { return now }
	get := func(id int64) error {
		key, client := numbered(t, up, id)
		_, err := cache.get(key, client)
		return err
	}
	require.NoError(t, get(1))
	one := cache.size
	require.Positive(t, one)
	cache.limit = 2*one + one/2
	require.NoError(t, get(2))
	var hits int
	for i := range 2 {
		err := get(3)
		assert.ErrorIs(t, err, errFull, "both others are in use")
		assert.Equal(t, "10", errors.RetryAfter(err))
		if i == 0 {
			hits = up.hits
		}
	}
	assert.Equal(t, hits, up.hits, "no room is remembered for 10 s, nothing is downloaded again")
	assert.Equal(t, 2*one, cache.size, "a failed read gives its room back")

	// the ones in use are still refreshed, also while the memory is full
	now = now.Add(indexTTL)
	require.NoError(t, get(2))
	assert.Equal(t, 2*one, cache.size)
	now = now.Add(time.Second)
	require.NoError(t, get(3), "nobody used the first one for a while")
	assert.Equal(t, 2*one, cache.size)
	key, _ := numbered(t, up, 1)
	assert.NotContains(t, cache.entries, key)

	now = now.Add(2 * indexIdle)
	cache.mu.Lock()
	cache.dropIdle()
	cache.mu.Unlock()
	assert.Zero(t, cache.size)
}

func TestIndexAloneOverTheBound(t *testing.T) {
	up := newUpstream(t)
	cache := newIndexCache()
	cache.limit = 10
	key, client := numbered(t, up, 1)
	_, err := cache.get(key, client)
	assert.ErrorIs(t, err, errFull)
	assert.ErrorContains(t, err, "alone needs more than")
	assert.Equal(t, "10", errors.RetryAfter(err))
	hits := up.hits
	_, err = cache.get(key, client)
	assert.ErrorIs(t, err, errFull)
	assert.Equal(t, hits, up.hits)
}

func TestIndexesAreParsedOneAtATime(t *testing.T) {
	up := newUpstream(t)
	cache := newIndexCache()
	cache.turn <- struct{}{} // another one is being read
	done := make(chan error)
	go func() {
		key, client := numbered(t, up, 1)
		_, err := cache.get(key, client)
		done <- err
	}()
	select {
	case err := <-done:
		t.Fatalf("did not wait: %v", err)
	case <-time.After(200 * time.Millisecond):
	}
	<-cache.turn
	require.NoError(t, <-done)
	assert.Empty(t, cache.turn, "the turn is given back")

	cache.turn <- struct{}{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := (&reading{cache: cache}).start(ctx)
	assert.ErrorIs(t, err, errBusy)
	assert.Equal(t, "10", errors.RetryAfter(err))
}

func TestRetryWait(t *testing.T) {
	limited := func(after string) error {
		return errors.New(nil).WithCode(errors.RateLimitCode).WithRetryAfter(after)
	}
	assert.Equal(t, indexRetry, retryWait(limited("7")))
	assert.Equal(t, 2*time.Minute, retryWait(limited("120")))
	assert.Equal(t, maxRetryWait, retryWait(limited("9999999")))
	assert.Equal(t, indexRetry, retryWait(limited("Wed, 21 Oct 2026 07:28:00 GMT")))
	assert.Equal(t, indexRetry, retryWait(errors.New("x")))
}

func TestErrorsHideTheQuery(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://127.0.0.1:1/x?signature=secret", http.StatusFound)
	}))
	defer srv.Close()
	client, err := newClient(&model.Registry{URL: srv.URL})
	require.NoError(t, err)
	_, _, err = client.fetchIndex(t.Context(), nil, &reading{cache: newIndexCache()})
	assert.ErrorContains(t, err, "http://127.0.0.1:1/x")
	assert.NotContains(t, err.Error(), "secret")
}

func TestLoginStaysAtTheEndpoint(t *testing.T) {
	var got []string
	next := roundTripper(func(r *http.Request) (*http.Response, error) {
		user, _, _ := r.BasicAuth()
		got = append(got, r.URL.Scheme+"://"+r.URL.Host+" "+user)
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, nil
	})
	client, err := newClient(&model.Registry{URL: "https://charts.example.com/x"})
	require.NoError(t, err)
	login := &endpointLogin{next: next, base: client.base, user: "demo"}
	for _, target := range []string{"https://charts.example.com", "http://charts.example.com", "https://charts.example.com:444", "https://cdn.example.com"} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		_, err := login.RoundTrip(req) //nolint:bodyclose // http.NoBody
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"https://charts.example.com demo", "http://charts.example.com ", "https://charts.example.com:444 ", "https://cdn.example.com "}, got)
}

// A secret without an access ID is sent as it is, with an empty user name, which RFC 7617 allows.
func TestLoginWithoutAccessID(t *testing.T) {
	var user, password string
	var asked bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, asked = "", "", false
		if u, p, ok := r.BasicAuth(); ok {
			user, password, asked = u, p, true
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	client, err := newClient(&model.Registry{URL: srv.URL, Credential: &model.Credential{AccessSecret: "s3cret"}})
	require.NoError(t, err)
	resp, err := client.http.Get(srv.URL) //nolint:noctx // a test
	require.NoError(t, err)
	resp.Body.Close()
	assert.True(t, asked)
	assert.Empty(t, user)
	assert.Equal(t, "s3cret", password)

	client, err = newClient(&model.Registry{URL: srv.URL, Credential: &model.Credential{}})
	require.NoError(t, err)
	resp, err = client.http.Get(srv.URL) //nolint:noctx // a test
	require.NoError(t, err)
	resp.Body.Close()
	assert.False(t, asked, "no login at all sends none")
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestRedirectFromHTTPSToHTTPIsRefused(t *testing.T) {
	from := httptest.NewRequest(http.MethodGet, "https://charts.example.com", nil)
	to := httptest.NewRequest(http.MethodGet, "http://charts.example.com", nil)
	assert.Error(t, checkRedirect(to, []*http.Request{from}))
	assert.NoError(t, checkRedirect(from, []*http.Request{to}))
	assert.Error(t, checkRedirect(from, make([]*http.Request, maxRedirects)))
}

func setRoomWait(t *testing.T, d time.Duration) {
	old := roomWait
	roomWait = d
	t.Cleanup(func() { roomWait = old })
}

// An index goes as soon as no request asked for it lately, and a read that finds no room waits for that.
func TestRoomIsMadeForTheNextRead(t *testing.T) {
	var offset atomic.Int64
	start := time.Now()
	c := newIndexCache()
	c.now, c.limit = func() time.Time { return start.Add(time.Duration(offset.Load())) }, 30
	put := func(url string) error {
		if err := c.take(t.Context(), 10, false); err != nil {
			return err
		}
		c.store(indexKey{url: url}, &cachedIndex{size: 10})
		return nil
	}
	for i := range 6 { // one after the other, a few seconds apart
		require.NoError(t, put(fmt.Sprint(i)))
		offset.Add(int64(inUse + time.Second))
	}
	assert.Equal(t, int64(30), c.size)
	assert.NotContains(t, c.entries, indexKey{url: "0"}, "the oldest went")

	require.NoError(t, put("a"))
	require.NoError(t, put("b"))
	require.NoError(t, put("c")) // all three are in use now
	setRoomWait(t, 10*time.Second)
	got := make(chan error, 1)
	go func() { got <- c.take(t.Context(), 10, false) }()
	select {
	case err := <-got:
		t.Fatalf("it did not wait: %v", err)
	case <-time.After(300 * time.Millisecond):
	}
	offset.Add(int64(inUse + time.Second))
	require.NoError(t, <-got)
	assert.Equal(t, int64(30), c.size, "one went, the one that waited has its room")

	setRoomWait(t, time.Millisecond)
	c.mu.Lock()
	for k := range c.entries {
		c.entries[k].used = c.now()
	}
	c.mu.Unlock()
	assert.ErrorIs(t, c.take(t.Context(), 10, false), errFull, "all are in use and the time is up")

	setRoomWait(t, time.Hour)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	assert.ErrorIs(t, c.take(ctx, 10, false), errFull, "the client left")
}
