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
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	commonhttp "github.com/goharbor/harbor/src/common/http"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

// chartNamed returns an archive whose content tells the repositories apart.
func chartNamed(t *testing.T, name, version, content string) []byte {
	t.Helper()
	return chartArchive(t, file{name + "/Chart.yaml", "apiVersion: v2\nname: " + name + "\nversion: " + version + "\n"}, file{name + "/values.yaml", content})
}

// chartRepo is a repository with the given charts, as name:version.
func chartRepo(t *testing.T, content string, charts ...string) (*repository, map[string][]byte) {
	t.Helper()
	files, index := map[string][]byte{}, "apiVersion: v1\nentries:\n"
	last := ""
	for _, c := range charts {
		name, version, _ := strings.Cut(c, ":")
		raw := chartNamed(t, name, version, content)
		files[name+"-"+version+".tgz"] = raw
		if name != last {
			index, last = index+"  "+name+":\n", name
		}
		index += fmt.Sprintf("  - version: %s\n    digest: %s\n    urls: [%s-%s.tgz]\n", version, sum(raw), name, version)
	}
	return newRepository(t, index, files), files
}

// newListAdapter serves the repositories in order. All have the host 127.0.0.1, so each gets a path.
func newListAdapter(t *testing.T, change func(*model.Registry), repos ...*repository) *adapter {
	t.Helper()
	a := newTestAdapter(t, repos[0])
	r := &model.Registry{ID: 7, Type: model.RegistryTypeHelmRepository}
	for i, repo := range repos {
		prefix := fmt.Sprintf("/r%d", i)
		repo.Config.Handler = http.StripPrefix(prefix, repo.Config.Handler)
		if i == 0 {
			r.URL = repo.URL + prefix
		} else {
			r.AdditionalURLs = append(r.AdditionalURLs, repo.URL+prefix)
		}
	}
	if change != nil {
		change(r)
	}
	b, err := newAdapter(r, a.records.cache)
	require.NoError(t, err)
	return b
}

func chartSum(t *testing.T, a *adapter, repository, tag string) string {
	t.Helper()
	man, _, err := a.PullManifest(repository, tag)
	require.NoError(t, err)
	layer := man.References()[1]
	_, body, err := a.PullBlob(repository, layer.Digest.String())
	require.NoError(t, err)
	require.NoError(t, body.Close())
	return layer.Digest.Encoded()
}

func TestSearchOrder(t *testing.T) {
	first, inFirst := chartRepo(t, "first", "app:1.0.0")
	second, inSecond := chartRepo(t, "second", "app:1.0.0", "app:2.0.0", "db:1.0.0")
	a := newListAdapter(t, nil, first, second)

	// the first repository that has a chart owns its short name
	assert.Equal(t, sum(inFirst["app-1.0.0.tgz"]), chartSum(t, a, "app", "1.0.0"))
	tags, err := a.ListTags("app")
	require.NoError(t, err)
	assert.Equal(t, []string{"1.0.0"}, tags, "a higher version of a later repository must not show up")
	exist, _, err := a.ManifestExist("app", "2.0.0")
	require.NoError(t, err)
	assert.False(t, exist)
	assert.Equal(t, sum(inSecond["db-1.0.0.tgz"]), chartSum(t, a, "db", "1.0.0"))

	// the long name always reaches its repository
	assert.Equal(t, sum(inSecond["app-1.0.0.tgz"]), chartSum(t, a, "127.0.0.1/r1/app", "1.0.0"))
	assert.Equal(t, sum(inSecond["app-2.0.0.tgz"]), chartSum(t, a, "127.0.0.1/r1/app", "2.0.0"))
	assert.Equal(t, sum(inFirst["app-1.0.0.tgz"]), chartSum(t, a, "127.0.0.1/r0/app", "1.0.0"))

	_, err = a.ListTags("nothing")
	assert.True(t, errors.IsNotFoundErr(err))
	for _, name := range []string{"127.0.0.1/r2/app", "charts.example.com/app", "x/app", "127.0.0.1/r1/x/app"} {
		_, err = a.ListTags(name)
		assert.True(t, errors.IsNotFoundErr(err), name)
		assert.ErrorContains(t, err, "is not in the list of this endpoint", name)
	}
}

func TestCapitalLettersKeepTheName(t *testing.T) {
	first, _ := chartRepo(t, "first", "App:1.0.0")
	second, _ := chartRepo(t, "second", "app:1.0.0")
	a := newListAdapter(t, nil, first, second)
	_, err := a.ListTags("app")
	assert.True(t, errors.IsNotFoundErr(err))
	assert.ErrorContains(t, err, "127.0.0.1/r0 spells chart App with capital letters")
	_, err = a.ListTags("127.0.0.1/r1/app")
	assert.NoError(t, err)
}

// A repository that cannot be read may hold the chart, so a later one must not answer in its place.
func TestSearchStopsAtAnUnreadableRepository(t *testing.T) {
	for name, c := range map[string]struct {
		breakIt func(*repository)
		found   bool
	}{
		"unreachable":          {func(r *repository) { r.down = true }, false},
		"no index":             {func(r *repository) { delete(r.files, "/index.yaml") }, false},
		"needs a login":        {func(r *repository) { r.fail = map[string]int{"/index.yaml": http.StatusUnauthorized} }, false},
		"a web page":           {func(r *repository) { r.files["/index.yaml"] = []byte("<html>") }, false},
		"an index of nothing":  {func(r *repository) { r.files["/index.yaml"] = []byte("apiVersion: v1\nentries: {}\n") }, true},
		"the chart but no use": {func(r *repository) { r.files["/index.yaml"] = []byte("apiVersion: v1\nentries:\n  app: []\n") }, false},
	} {
		t.Run(name, func(t *testing.T) {
			first, _ := chartRepo(t, "first", "app:1.0.0")
			second, _ := chartRepo(t, "second", "app:2.0.0")
			c.breakIt(first)
			a := newListAdapter(t, nil, first, second)
			tags, err := a.ListTags("app")
			if c.found {
				require.NoError(t, err)
				assert.Equal(t, []string{"2.0.0"}, tags)
			} else {
				assert.Error(t, err)
			}
			tags, err = a.ListTags("127.0.0.1/r1/app")
			require.NoError(t, err, "the long name does not need the others")
			assert.Equal(t, []string{"2.0.0"}, tags)
		})
	}
}

func TestRemovedRepository(t *testing.T) {
	first, _ := chartRepo(t, "first", "app:1.0.0")
	second, files := chartRepo(t, "second", "db:1.0.0")
	a := newListAdapter(t, nil, first, second)
	chartSum(t, a, "db", "1.0.0")
	man, dgst, err := a.PullManifest("db", "1.0.0")
	require.NoError(t, err)
	config := man.References()[0].Digest.String()
	registry := *a.registry
	registry.AdditionalURLs = nil
	b, err := newAdapter(&registry, a.records.cache)
	require.NoError(t, err)
	_, _, err = b.PullBlob("db", "sha256:"+sum(files["db-1.0.0.tgz"]))
	assert.True(t, errors.IsNotFoundErr(err), "a record does not outlive its repository")
	// what Harbor makes itself is still in memory
	_, _, err = b.PullBlob("db", config)
	assert.True(t, errors.IsNotFoundErr(err))
	_, _, err = b.PullManifest("db", dgst)
	assert.True(t, errors.IsNotFoundErr(err))
	_, _, err = b.PullManifest("db", "1.0.0")
	assert.True(t, errors.IsNotFoundErr(err))
}

func TestHealthOfAList(t *testing.T) {
	first, _ := chartRepo(t, "first", "app:1.0.0")
	second, _ := chartRepo(t, "second", "db:1.0.0")
	a := newListAdapter(t, nil, first, second)
	first.down = true
	status, err := a.HealthCheck()
	require.NoError(t, err)
	assert.Equal(t, model.Healthy, status)
	second.down = true
	status, err = a.HealthCheck()
	require.NoError(t, err)
	assert.Equal(t, model.Unhealthy, status)
}

// newInternet makes every public host answer from the given handler.
func newInternet(t *testing.T, h http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	oldTransport, oldIndexes := publicTransport, indexes
	t.Cleanup(func() { publicTransport, indexes = oldTransport, oldIndexes })
	indexes = newIndexCache()
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // a test server for any host
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
		},
	}
	publicTransport = func() http.RoundTripper { return tr }
}

func TestAnyPublicRepository(t *testing.T) {
	listed, _ := chartRepo(t, "listed", "app:1.0.0")
	other, files := chartRepo(t, "other", "app:2.0.0", "db:1.0.0")
	raw := files["app-2.0.0.tgz"]
	var logins int
	newInternet(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			logins++
		}
		switch {
		case r.Host == "charts.example.com" && strings.HasPrefix(r.URL.Path, "/stable/"):
			http.StripPrefix("/stable", other.Config.Handler).ServeHTTP(w, r)
		case r.Host == "page.example.com":
			_, _ = w.Write([]byte("<!doctype html>"))
		case r.Host == "down.example.com":
			http.Redirect(w, r, "http://charts.example.com/stable/index.yaml", http.StatusFound)
		case r.Host == "port.example.com":
			http.Redirect(w, r, "https://charts.example.com:8443/stable/index.yaml", http.StatusFound)
		case r.Host == "plain.example.com":
			_, _ = fmt.Fprintf(w, "entries:\n  app:\n  - version: 2.0.0\n    urls: ['http://charts.example.com/stable/app-2.0.0.tgz']\n")
		default:
			http.NotFound(w, r)
		}
	})
	off := newListAdapter(t, nil, listed)
	_, err := off.ListTags("charts.example.com/stable/app")
	assert.ErrorContains(t, err, "is not in the list of this endpoint")

	on := *off.registry
	on.AnyPublicRepository = true
	a, err := newAdapter(&on, off.records.cache)
	require.NoError(t, err)
	assert.Equal(t, sum(raw), chartSum(t, a, "charts.example.com/stable/app", "2.0.0"))
	assert.Zero(t, logins)
	_, err = a.ListTags("db")
	assert.True(t, errors.IsNotFoundErr(err), "the short name searches the list only")
	assert.Equal(t, []string{"1.0.0"}, mustTags(t, a, "app"))

	for _, name := range []string{"page.example.com/app", "nothing.example.com/app"} {
		_, err = a.ListTags(name)
		assert.True(t, errors.IsNotFoundErr(err), name)
	}
	_, err = a.ListTags("down.example.com/app")
	assert.ErrorContains(t, err, "redirects from https to http")
	_, err = a.ListTags("port.example.com/app")
	assert.ErrorContains(t, err, "only https on port 443")
	_, _, err = a.PullManifest("plain.example.com/app", "2.0.0")
	assert.ErrorContains(t, err, "only https on port 443")
	for _, name := range []string{"localhost/app", "10.0.0.1/app", "x/y/app", "1.2.3/app", "a..b/app"} {
		_, err = a.ListTags(name)
		assert.ErrorContains(t, err, "is not in the list of this endpoint", name)
	}

	// switched off again, its records are not served any more
	_, _, err = off.PullBlob("charts.example.com/stable/app", "sha256:"+sum(raw))
	assert.True(t, errors.IsNotFoundErr(err))
}

func mustTags(t *testing.T, a *adapter, name string) []string {
	t.Helper()
	tags, err := a.ListTags(name)
	require.NoError(t, err)
	return tags
}

func TestPublicTransportRefusesPrivateAddresses(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	resp, err := commonhttp.PublicTransport().RoundTrip(&http.Request{Method: http.MethodGet, URL: u, Header: http.Header{}})
	if resp != nil {
		resp.Body.Close()
	}
	assert.ErrorContains(t, err, "are blocked")
}

func TestPublicIndexesAreBounded(t *testing.T) {
	newInternet(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Host, "bad") {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("entries: {}\n"))
	})
	for i := range anyIndexesKept + 5 {
		for _, kind := range []string{"good", "bad"} {
			src := newPublicSource(fmt.Sprintf("%s%d.example.com", kind, i))
			_, _ = src.index()
		}
	}
	good := 0
	for _, e := range indexes.entries {
		if e.err == nil {
			good++
		}
	}
	assert.Equal(t, anyIndexesKept, good)
	assert.Len(t, indexes.entries, 2*anyIndexesKept+5, "a failure pushes no index out")
}

func TestPublicIndexesMakeRoomForListedOnes(t *testing.T) {
	setRoomWait(t, time.Millisecond)
	c, now := newIndexCache(), time.Now()
	c.now, c.limit = func() time.Time { return now }, 30
	put := func(url string, public bool) error {
		if err := c.take(t.Context(), 10, public); err != nil {
			return err
		}
		c.store(indexKey{url: url, public: public}, &cachedIndex{size: 10})
		now = now.Add(time.Millisecond)
		return nil
	}
	require.NoError(t, put("listed", false))
	now = now.Add(indexTTL + time.Second)
	require.NoError(t, put("any 1", true))
	require.NoError(t, put("any 2", true))
	assert.ErrorIs(t, put("any 3", true), errFull, "the listed one is idle, but not theirs to push out")
	require.NoError(t, put("listed 2", false))
	assert.NotContains(t, c.entries, indexKey{url: "listed"}, "the oldest goes, whoever it belongs to")
	assert.Contains(t, c.entries, indexKey{url: "any 1", public: true})
	now = now.Add(indexTTL + time.Second)
	require.NoError(t, put("any 4", true))
	assert.NotContains(t, c.entries, indexKey{url: "any 1", public: true})
	assert.Contains(t, c.entries, indexKey{url: "any 2", public: true})
	assert.Contains(t, c.entries, indexKey{url: "listed 2"})
	assert.Equal(t, int64(30), c.size)
}

func TestBusyIsNotRemembered(t *testing.T) {
	newInternet(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("entries: {}\n")) })
	src := newPublicSource("charts.example.com")
	e := indexes.failed(src.client, nil, errBusy)
	indexes.store(src.key, e)
	_, err := src.index()
	assert.NoError(t, err)
	// no room is remembered for the time of its Retry-After, so the next request does not download again
	noRoom := indexes.failed(src.client, nil, errFull)
	assert.Equal(t, 10*time.Second, noRoom.next.Sub(indexes.now()).Round(time.Second))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	full := make(chan struct{})
	_, err = acquire(ctx, full)
	assert.ErrorIs(t, err, errBusy)
}
