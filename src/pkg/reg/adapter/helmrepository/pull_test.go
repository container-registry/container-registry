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
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/opencontainers/go-digest"
	v1 "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/cache"
	"github.com/goharbor/harbor/src/lib/cache/memory"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

const demoChart = `apiVersion: v1
name: demo
version: 1.2.3+build.1
description: A demo
home: https://demo.example.com
sources: [https://git.example.com/demo]
maintainers:
- name: Ann
  email: ann@example.com
- name: Bob
annotations:
  license: Apache-2.0
  org.opencontainers.image.title: not the name
`

type file struct{ name, content string }

func chartArchive(t *testing.T, files ...file) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, f := range files {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: f.name, Size: int64(len(f.content)), Mode: 0o644, Typeflag: tar.TypeReg}))
		_, err := io.WriteString(tw, f.content)
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func demoArchive(t *testing.T) []byte {
	return chartArchive(t, file{"demo/values.yaml", "a: b\n"}, file{"demo/Chart.yaml", demoChart},
		file{"demo/requirements.yaml", "dependencies:\n- name: base\n  version: 1.0.0\n  repository: https://charts.example.com\n"},
		file{"demo/charts/base/Chart.yaml", "name: base\n"})
}

func sum(raw []byte) string {
	s := sha256.Sum256(raw)
	return hex.EncodeToString(s[:])
}

// repository is a chart repository with the paths of files; hits counts requests by path.
type repository struct {
	*httptest.Server
	files map[string][]byte
	hits  map[string]int
	down  bool
	gzip  bool         // says that its files are compressed, as some servers do for .tgz
	oci   http.Handler // for /v2/
	fail  map[string]int
}

func newRepository(t *testing.T, index string, files map[string][]byte) *repository {
	r := &repository{files: map[string][]byte{"/index.yaml": []byte(index)}, hits: map[string]int{}}
	for name, content := range files {
		r.files["/"+name] = content
	}
	r.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if r.oci != nil && strings.HasPrefix(req.URL.Path, "/v2/") {
			r.oci.ServeHTTP(w, req)
			return
		}
		r.hits[req.URL.Path]++
		content, ok := r.files[req.URL.Path]
		switch {
		case r.fail[req.URL.Path] != 0:
			w.WriteHeader(r.fail[req.URL.Path])
		case r.down:
			w.WriteHeader(http.StatusBadGateway)
		case !ok:
			w.WriteHeader(http.StatusNotFound)
		default:
			if r.gzip && strings.HasSuffix(req.URL.Path, ".tgz") {
				w.Header().Set("Content-Encoding", "gzip")
			}
			_, _ = w.Write(content)
		}
	}))
	t.Cleanup(r.Close)
	return r
}

func newTestAdapter(t *testing.T, r *repository) *adapter {
	t.Helper()
	oldIndexes, oldArtifacts := indexes, artifacts
	indexes, artifacts = newIndexCache(), newArtifactCache(maxArtifactMemory)
	t.Cleanup(func() { indexes, artifacts = oldIndexes, oldArtifacts })
	c, err := memory.New(cache.Options{Codec: cache.DefaultCodec()})
	require.NoError(t, err)
	a, err := newAdapter(&model.Registry{ID: 7, URL: r.URL}, c)
	require.NoError(t, err)
	return a
}

func entry(digest, url string) string {
	return fmt.Sprintf("  - version: 1.2.3+build.1\n    digest: %q\n    urls: [%q]\n", digest, url)
}

func indexOf(entries ...string) string {
	return "apiVersion: v1\nentries:\n  demo:\n" + strings.Join(entries, "")
}

func TestPullChart(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	a := newTestAdapter(t, r)

	tags, err := a.ListTags("demo")
	require.NoError(t, err)
	assert.Equal(t, []string{"1.2.3_build.1"}, tags)
	exist, desc, err := a.ManifestExist("demo", tags[0])
	require.NoError(t, err)
	require.True(t, exist)
	manifest, dgst, err := a.PullManifest("demo", tags[0])
	require.NoError(t, err)
	assert.Equal(t, desc.Digest.String(), dgst)
	_, byDigest, err := a.PullManifest("demo", dgst)
	require.NoError(t, err)
	assert.Equal(t, dgst, byDigest)
	assert.Equal(t, 1, r.hits["/demo.tgz"], "one download for all manifest requests")

	mediaType, payload, err := manifest.Payload()
	require.NoError(t, err)
	assert.Equal(t, v1.MediaTypeImageManifest, mediaType)
	assert.Len(t, payload, int(desc.Size))
	var m v1.Manifest
	require.NoError(t, json.Unmarshal(payload, &m))
	assert.Equal(t, map[string]string{
		originAnnotation:   "127.0.0.1",
		"license":          "Apache-2.0",
		v1.AnnotationTitle: "demo", v1.AnnotationVersion: "1.2.3+build.1", v1.AnnotationDescription: "A demo",
		v1.AnnotationURL: "https://demo.example.com", v1.AnnotationSource: "https://git.example.com/demo",
		v1.AnnotationAuthors: "Ann (ann@example.com), Bob",
	}, m.Annotations)

	config := pullBlob(t, a, m.Config)
	assert.Contains(t, string(config), `"dependencies":[{"name":"base"`, "requirements.yaml belongs to the config, as with helm push")
	require.Len(t, m.Layers, 1)
	assert.Equal(t, raw, pullBlob(t, a, m.Layers[0]))
	for _, d := range []string{m.Config.Digest.String(), dgst} {
		ok, err := a.BlobExist("demo", d)
		require.NoError(t, err)
		assert.True(t, ok)
	}
}

func pullBlob(t *testing.T, a *adapter, d v1.Descriptor) []byte {
	t.Helper()
	size, body, err := a.PullBlob("demo", d.Digest.String())
	require.NoError(t, err)
	defer body.Close()
	raw, err := io.ReadAll(body)
	require.NoError(t, err)
	assert.Equal(t, d.Size, size)
	assert.Equal(t, d.Digest.Encoded(), sum(raw))
	return raw
}

// The request for the config may reach another core, or this one much later.
func TestOnlyTheAddressIsShared(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	a := newTestAdapter(t, r)
	man, dgst, err := a.PullManifest("demo", "1.2.3_build.1")
	require.NoError(t, err)
	_, payload, err := man.Payload()
	require.NoError(t, err)
	var m v1.Manifest
	require.NoError(t, json.Unmarshal(payload, &m))

	rec, err := a.records.ofDigest(t.Context(), "demo", m.Config.Digest)
	require.NoError(t, err)
	shared, err := cache.DefaultCodec().Encode(rec)
	require.NoError(t, err)
	assert.Less(t, len(shared), 1000)
	assert.NotContains(t, string(shared), "A demo", "no content")

	artifacts, indexes = newArtifactCache(maxArtifactMemory), newIndexCache()
	delete(r.files, "/index.yaml")
	pullBlob(t, a, m.Config)
	_, again, err := a.PullManifest("demo", dgst)
	require.NoError(t, err)
	assert.Equal(t, dgst, again)
	assert.Equal(t, 2, r.hits["/demo.tgz"])

	artifacts = newArtifactCache(maxArtifactMemory)
	r.files["/demo.tgz"] = []byte("another")
	_, _, err = a.PullBlob("demo", m.Config.Digest.String())
	assert.ErrorContains(t, err, "is refused")
}

func TestRecordedAddressGone(t *testing.T) {
	raw := demoArchive(t)
	two := strings.TrimSuffix(indexOf(entry(sum(raw), "a.tgz")), "\n") + "\n" + entry(sum(raw), "b.tgz")
	r := newRepository(t, two, map[string][]byte{"a.tgz": raw, "b.tgz": raw})
	a := newTestAdapter(t, r)
	_, want, err := a.PullManifest("demo", "1.2.3_build.1")
	require.NoError(t, err)
	artifacts = newArtifactCache(maxArtifactMemory)
	delete(r.files, "/a.tgz")
	_, got, err := a.PullManifest("demo", "1.2.3_build.1")
	require.NoError(t, err, "the index has another address")
	assert.Equal(t, want, got)
}

func TestRecordsAreBounded(t *testing.T) {
	c, err := memory.New(cache.Options{Codec: cache.DefaultCodec()})
	require.NoError(t, err)
	r := newRecords(c, 1)
	r.keep = 8 // a version takes four
	id := func(i int) digest.Digest { return digest.FromString(fmt.Sprint(i)) }
	rel := func(i int) *release { return &release{Version: fmt.Sprint(i), Digests: []string{"x"}} }
	for i := range 3 {
		require.NoError(t, r.save(t.Context(), "demo", "", rel(i), &record{Digest: id(i), Config: id(10 + i), Layers: []layer{{Digest: id(20 + i)}}}, time.Hour))
	}
	for i, want := range []bool{false, true, true} {
		got, err := r.ofRelease(t.Context(), "demo", "", rel(i))
		require.NoError(t, err)
		assert.Equal(t, want, got != nil, i)
		for _, d := range []digest.Digest{id(i), id(10 + i), id(20 + i)} {
			got, err = r.ofDigest(t.Context(), "demo", d)
			require.NoError(t, err)
			assert.Equal(t, want, got != nil, i)
		}
	}
}

func TestArtifactMemoryIsBounded(t *testing.T) {
	c := newArtifactCache(25)
	art := &ociArtifact{Manifest: make([]byte, 6), ConfigRaw: make([]byte, 4)}
	c.put("a", art)
	c.put("b", art)
	c.put("b", art)
	assert.NotNil(t, c.get("a"))
	c.put("c", art)
	assert.Nil(t, c.get("b"), "the one not used for the longest time goes")
	assert.NotNil(t, c.get("a"))
	assert.Equal(t, 20, c.size)
	c.put("d", &ociArtifact{Manifest: make([]byte, 30)})
	assert.Empty(t, c.entries)
	assert.Zero(t, c.size)
}

func TestChartSentAsCompressed(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	r.gzip = true
	a := newTestAdapter(t, r)
	_, _, err := a.PullManifest("demo", "1.2.3_build.1")
	require.NoError(t, err)
	assert.Equal(t, raw, pullBlob(t, a, v1.Descriptor{Digest: digest.FromBytes(raw), Size: int64(len(raw))}))
}

// Helm's loader writes aliases out: unchecked, this archive of 2 KB takes gigabytes.
func TestAliasesInChartYAML(t *testing.T) {
	text := "apiVersion: v2\nname: demo\nversion: 1.2.3+build.1\nannotations:\n  a: &a " + strings.Repeat("a", 400_000) +
		"\n" + "sources: [" + strings.Repeat("*a, ", 100) + "]\n"
	raw := chartArchive(t, file{"demo/Chart.yaml", text})
	require.Less(t, len(raw), 2000)
	var err error
	got := allocated(func() { _, err = readMetadata(t.Context(), bytes.NewReader(raw)) })
	assert.ErrorContains(t, err, "aliases are not supported")
	assert.Less(t, got, uint64(30<<20))
}

// Clients pin these digests. If a Helm update changes one, every chart gets a new digest: do not just adapt the test.
func TestDigestStaysTheSame(t *testing.T) {
	meta, err := readMetadata(t.Context(), bytes.NewReader(demoArchive(t)))
	require.NoError(t, err)
	art, err := buildArtifact(meta, "charts.example.com/stable", layer{Digest: digest.Digest("sha256:" + strings.Repeat("a", 64)), Size: 42}, nil)
	require.NoError(t, err)
	assert.Equal(t, "sha256:b68acdfd247c4a472f4a1f2f3eb8139ebfdab89bcd11ca4c5b34021a7dd1fe99", art.Digest.String())
}

func TestDigestDoesNotDependOnTheIndex(t *testing.T) {
	raw := demoArchive(t)
	var digests []string
	for _, e := range []string{
		entry(sum(raw), "demo.tgz"),
		entry(sum(raw), "demo.tgz") + "    created: 2026-12-29T00:00:00Z\n    description: other\n",
		entry("", "demo.tgz"),
	} {
		a := newTestAdapter(t, newRepository(t, indexOf(e), map[string][]byte{"demo.tgz": raw}))
		_, d, err := a.PullManifest("demo", "1.2.3_build.1")
		require.NoError(t, err)
		digests = append(digests, d)
	}
	assert.Equal(t, digests[0], digests[1])
	assert.Equal(t, digests[0], digests[2])
}

func TestRepeatedVersions(t *testing.T) {
	raw := demoArchive(t)
	var wrong []string
	for i := range 8 { // as ingress-nginx 4.12.0-beta.0
		wrong = append(wrong, entry(sum([]byte{byte(i)}), "demo.tgz"))
	}
	other := []byte("not what the index says")
	for name, c := range map[string]struct {
		entries []string
		hits    int
		want    string
	}{
		"8 wrong digests, one address":  {append(wrong, entry(sum(raw), "demo.tgz")), 1, ""},
		"first address has other bytes": {[]string{entry(sum(raw), "other.tgz"), entry(sum(raw), "demo.tgz")}, 1, ""},
		"first address is gone":         {[]string{entry(sum(raw), "gone.tgz"), entry(sum(raw), "demo.tgz")}, 1, ""},
		"a digest missing in one entry": {[]string{entry("", "demo.tgz"), entry(sum(other), "demo.tgz")}, 1, "but index.yaml says"},
		"none is right":                 {wrong, 1, sum(raw) + ", but index.yaml says " + sum([]byte{0}) + " and 7 others"},
		"more addresses than are tried": {[]string{
			entry(sum(raw), "1.tgz"), entry(sum(raw), "2.tgz"), entry(sum(raw), "3.tgz"), entry(sum(raw), "4.tgz"),
			entry(sum(raw), "5.tgz"), entry(sum(raw), "demo.tgz")}, 0, "1 more addresses not tried"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRepository(t, indexOf(c.entries...), map[string][]byte{"demo.tgz": raw, "other.tgz": other})
			a := newTestAdapter(t, r)
			for range 2 {
				_, _, err := a.ManifestExist("demo", "1.2.3_build.1")
				if c.want == "" {
					assert.NoError(t, err)
				} else {
					assert.True(t, errors.IsErr(err, errors.PreconditionCode))
					assert.ErrorContains(t, err, c.want)
				}
			}
			assert.Equal(t, c.hits, r.hits["/demo.tgz"], "the outcome is remembered")
		})
	}
}

func TestRefusedCharts(t *testing.T) {
	big := strings.Repeat("a: b\n", maxPieceValues+1)
	for name, c := range map[string]struct {
		raw  []byte
		want string
	}{
		"web page":          {[]byte("<html>"), "no gzip archive"},
		"no Chart.yaml":     {chartArchive(t, file{"demo/values.yaml", ""}), "Chart.yaml file is missing"},
		"another chart":     {chartArchive(t, file{"x/Chart.yaml", "apiVersion: v2\nname: other\nversion: 1.2.3+build.1\n"}), "holds chart other"},
		"another version":   {chartArchive(t, file{"x/Chart.yaml", "apiVersion: v2\nname: demo\nversion: 1.2.4\n"}), "holds chart demo 1.2.4"},
		"costly Chart.yaml": {chartArchive(t, file{"x/Chart.yaml", big}), "values"},
		"many Chart.yaml":   {chartArchive(t, file{"x/Chart.yaml", ""}, file{"x/Chart.yaml", ""}, file{"x/Chart.yaml", ""}, file{"x/Chart.yaml", ""}, file{"x/Chart.yaml", ""}), "several times"},
	} {
		a := newTestAdapter(t, newRepository(t, indexOf(entry("", "demo.tgz")), map[string][]byte{"demo.tgz": c.raw}))
		_, _, err := a.PullManifest("demo", "1.2.3_build.1")
		assert.True(t, errors.IsErr(err, errors.PreconditionCode), name)
		assert.ErrorContains(t, err, c.want, name)
	}
}

func TestUpstreamFailureIsNotRemembered(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	a := newTestAdapter(t, r)
	_, err := a.ListTags("demo")
	require.NoError(t, err)
	r.down = true
	_, _, err = a.ManifestExist("demo", "1.2.3_build.1")
	assert.ErrorContains(t, err, "/demo.tgz answered 502")
	assert.False(t, errors.IsErr(err, errors.PreconditionCode))
	r.down = false
	exist, _, err := a.ManifestExist("demo", "1.2.3_build.1")
	require.NoError(t, err)
	assert.True(t, exist)
}

func TestDeadAddress(t *testing.T) {
	a := newTestAdapter(t, newRepository(t, indexOf(entry(sum(nil), "demo.tgz")), nil))
	for range 2 {
		exist, _, err := a.ManifestExist("demo", "1.2.3_build.1")
		assert.False(t, exist)
		assert.True(t, errors.IsNotFoundErr(err))
		assert.ErrorContains(t, err, "is listed, but its file is gone")
	}
}

func TestNotFound(t *testing.T) {
	raw := demoArchive(t)
	a := newTestAdapter(t, newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), nil))
	for _, ref := range []string{"9.9.9", "latest", "sha256:" + strings.Repeat("0", 64)} {
		exist, _, err := a.ManifestExist("demo", ref)
		assert.NoError(t, err, ref)
		assert.False(t, exist, ref)
	}
	_, err := a.ListTags("missing")
	assert.True(t, errors.IsNotFoundErr(err))
	_, _, err = a.PullBlob("demo", "sha256:"+strings.Repeat("0", 64))
	assert.True(t, errors.IsNotFoundErr(err))
	_, _, err = a.PullBlob("demo", "sha256:x")
	assert.True(t, errors.IsErr(err, errors.BadRequestCode))
}

func TestChartIsFoundWithoutItsRecord(t *testing.T) {
	raw := demoArchive(t)
	a := newTestAdapter(t, newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw}))
	size, body, err := a.PullBlob("demo", "sha256:"+sum(raw))
	require.NoError(t, err)
	defer body.Close()
	assert.Equal(t, int64(len(raw)), size)
}

func TestLayerThatChangedUpstreamFails(t *testing.T) {
	raw := demoArchive(t)
	r := newRepository(t, indexOf(entry(sum(raw), "demo.tgz")), map[string][]byte{"demo.tgz": raw})
	a := newTestAdapter(t, r)
	_, _, err := a.PullManifest("demo", "1.2.3_build.1")
	require.NoError(t, err)
	changed := bytes.Clone(raw)
	changed[len(changed)-1]++
	r.files["/demo.tgz"] = changed
	_, body, err := a.PullBlob("demo", "sha256:"+sum(raw))
	require.NoError(t, err)
	defer body.Close()
	_, err = io.ReadAll(body)
	assert.ErrorContains(t, err, "changed")
	r.files["/demo.tgz"] = raw[1:]
	_, _, err = a.PullBlob("demo", "sha256:"+sum(raw)) //nolint:bodyclose // there is no body
	assert.ErrorContains(t, err, "bytes instead of")
}

func TestResolveAddress(t *testing.T) {
	c, err := newClient(&model.Registry{URL: "https://charts.example.com/stable/?token=x"})
	require.NoError(t, err)
	for raw, want := range map[string]string{
		"demo.tgz":                      "https://charts.example.com/stable/demo.tgz?token=x",
		"charts/demo.tgz":               "https://charts.example.com/stable/charts/demo.tgz?token=x",
		"/demo.tgz":                     "https://charts.example.com/demo.tgz?token=x",
		"https://cdn.example.com/a?b=c": "https://cdn.example.com/a?b=c",
	} {
		got, err := c.resolve(raw)
		require.NoError(t, err)
		assert.Equal(t, want, got.String())
	}
	for _, raw := range []string{"file:///etc/passwd", "ftp://x/y", "http://[", "//cdn.example.com\x7f"} {
		_, err := c.resolve(raw)
		assert.Error(t, err, raw)
	}
}

func TestHealthCheck(t *testing.T) {
	for content, want := range map[string]string{indexOf(): model.Healthy, "<html>": model.Unhealthy, "": model.Unhealthy} {
		status, err := newTestAdapter(t, newRepository(t, content, nil)).HealthCheck()
		require.NoError(t, err)
		assert.Equal(t, want, status, content)
	}
	r := newRepository(t, indexOf(), nil)
	r.down = true
	status, err := newTestAdapter(t, r).HealthCheck()
	require.NoError(t, err)
	assert.Equal(t, model.Unhealthy, status)
}
