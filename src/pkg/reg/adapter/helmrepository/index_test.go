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
	"fmt"
	"io"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const smallIndex = `apiVersion: v1
entries:
  demo:
  - apiVersion: v2
    description: |
      - not: a version
      demo:
    digest: AAAA
    name: demo
    urls:
    - demo-1.10.0+build.1.tgz
    - https://mirror.example.com/demo.tgz
    version: 1.10.0+build.1
  - version: v1.9.0
    digest: sha256:bbbb
    urls: [demo-1.9.0.tgz]
  - version: not-a-version
    urls: [x.tgz]
  - version: 1.8.0
  "other":
    # a comment
    - version: v2.0.0
      urls: [a.tgz]
    - version: 2.0.0
      urls: [b.tgz]
  empty: []
generated: "2026-12-29T00:00:00Z"
`

func unlimited(int64) error { return nil }

// pad makes an index large enough to be split.
func pad(raw string) string {
	return raw + "# " + strings.Repeat(strings.Repeat("x", 1000)+"\n# ", maxPieceBytes/1000+1) + "\n"
}

func TestParseIndexSmallAndSplitAgree(t *testing.T) {
	want := index{
		"demo": {
			{Version: "1.10.0+build.1", URLs: []string{"demo-1.10.0+build.1.tgz"}, Digests: []string{"aaaa"}},
			{Version: "v1.9.0", URLs: []string{"demo-1.9.0.tgz"}, Digests: []string{"bbbb"}},
		},
		"empty": nil,
		"other": {{Version: "v2.0.0", URLs: []string{"a.tgz"}}, {Version: "2.0.0", URLs: []string{"b.tgz"}}},
	}
	for name, raw := range map[string]string{
		"small": smallIndex, "split": pad(smallIndex), "split, CRLF": pad(strings.ReplaceAll(smallIndex, "\n", "\r\n")),
		"split, document mark": "---\n" + pad(smallIndex),
	} {
		got, err := parseIndex(strings.NewReader(raw), unlimited)
		require.NoError(t, err, name)
		assert.Equal(t, want, got, name)
	}
}

func TestParseIndexMergesRepeatedVersions(t *testing.T) {
	var b strings.Builder
	b.WriteString("entries:\n  demo:\n")
	for i := range 9 { // as ingress-nginx 4.12.0-beta.0: the last one is right
		fmt.Fprintf(&b, "  - version: 1.0.0\n    digest: d%d\n    urls: [demo.tgz]\n", i)
	}
	b.WriteString("  - version: 1.0.0\n    urls: [second.tgz]\n")
	for _, raw := range []string{b.String(), pad(b.String())} {
		got, err := parseIndex(strings.NewReader(raw), unlimited)
		require.NoError(t, err)
		require.Len(t, got["demo"], 1)
		assert.Equal(t, []string{"demo.tgz", "second.tgz"}, got["demo"][0].URLs)
		assert.Len(t, got["demo"][0].Digests, 9)
	}
}

func TestParseIndexWithoutCharts(t *testing.T) {
	for _, raw := range []string{"entries: {}\n", "entries:\n", pad("entries:\n"), "apiVersion: v1\nentries:\ngenerated: x\n"} {
		got, err := parseIndex(strings.NewReader(raw), unlimited)
		require.NoError(t, err)
		assert.Empty(t, got)
	}
}

func TestParseIndexRefuses(t *testing.T) {
	item := "  - version: 1.0.0\n    urls: [a.tgz]\n"
	for name, c := range map[string]struct{ raw, want string }{
		"web page":            {"<html><body>login</body></html>", "index.yaml"},
		"no entries":          {"apiVersion: v1\n", "has no entries"},
		"no entries, large":   {pad("apiVersion: v1\n"), "has no entries"},
		"broken":              {"entries:\n  demo: [\n", "index.yaml"},
		"flow, large":         {pad("entries: {demo: []}\n"), "layout"},
		"entries twice":       {pad("entries:\n  demo:\n" + item + "entries:\n"), "layout"},
		"map for a list":      {pad("entries:\n  demo:\n    a: b\n"), "layout"},
		"outdented":           {pad("entries:\n    demo:\n" + item + "   x: y\n"), "layout"},
		"huge version":        {"entries:\n  demo:\n  - version: 1.0.0\n    x: |\n" + strings.Repeat("      "+strings.Repeat("x", 1000)+"\n", 1100), "more than 1048576 bytes"},
		"huge line":           {"entries:\n  demo:\n  - version: 1.0.0\n    x: " + strings.Repeat("x", maxPieceBytes+10), "line of more than"},
		"many values":         {"entries:\n  demo:\n  - version: 1.0.0\n    x: [" + strings.Repeat("a,", maxPieceValues+1) + "]\n", "values"},
		"many values, large":  {pad("entries:\n  demo:\n  - version: 1.0.0\n    x: [" + strings.Repeat("a,", maxPieceValues+1) + "]\n"), "values"},
		"too many of version": {"entries:\n  demo:\n" + strings.Repeat("  - {version: 1.0.0, urls: [a]}\n", maxVersions+1), "versions"},
	} {
		_, err := parseIndex(strings.NewReader(c.raw), unlimited)
		assert.ErrorContains(t, err, c.want, name)
	}
}

// allocated returns how much f allocates in all.
func allocated(f func()) uint64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// The decoder keeps an error for each pair of equal keys: unchecked, 20 KB of them take 3.5 GB.
func TestParseIndexRefusesEqualKeys(t *testing.T) {
	const n = 900 // below the limit for the keys of one map
	item := "  - version: 1.0.0\n    urls: [a.tgz]\n"
	for name, raw := range map[string]string{
		"charts":                 "entries:\n" + strings.Repeat("  a:\n", n),
		"charts, large":          pad("entries:\n" + strings.Repeat("  a:\n", n)),
		"charts, flow":           "entries: {" + strings.Repeat("a: [], ", n) + "}\n",
		"keys of a chart, large": pad("entries:\n" + "  a: {" + strings.Repeat("b: c, ", n) + "}\n"),
		"keys of a version":      "entries:\n" + "  a:\n" + item + strings.Repeat("    x: y\n", n),
		"a version, large":       pad("entries:\n" + "  a:\n" + item + strings.Repeat("    x: y\n", n)),
		"outside the entries":    strings.Repeat("x: y\n", n) + "entries: {}\n",
	} {
		var err error
		got := allocated(func() { _, err = parseIndex(strings.NewReader(raw), unlimited) })
		assert.ErrorContains(t, err, "twice", name)
		assert.Less(t, got, uint64(30<<20), name)
	}
}

// Through an alias each version would keep its own copy of one long text.
func TestParseIndexRefusesAliases(t *testing.T) {
	item := "  - version: 0.0.0\n    digest: &d " + strings.Repeat("A", 100_000) + "\n    urls: [a.tgz]\n"
	for i := range 200 {
		item += fmt.Sprintf("  - version: 1.0.%d\n    digest: *d\n    urls: [a.tgz]\n", i)
	}
	flow := "entries: {a: [{version: 1.0.0, digest: &d AA, urls: [a]}, {version: 1.0.1, digest: *d, urls: [a]}]}\n"
	for name, raw := range map[string]string{"small": "entries:\n  a:\n" + item, "large": pad("entries:\n  a:\n" + item), "flow": flow} {
		var err error
		got := allocated(func() { _, err = parseIndex(strings.NewReader(raw), unlimited) })
		assert.Error(t, err, name)
		assert.Less(t, got, uint64(30<<20), name)
	}
}

func TestParseIndexTakesManyCharts(t *testing.T) {
	var b strings.Builder
	b.WriteString("entries:\n")
	for i := range 5000 {
		fmt.Fprintf(&b, "  c%d:\n  - version: 1.0.0\n    urls: [a.tgz]\n", i)
	}
	require.Less(t, b.Len(), maxPieceBytes)
	got, err := parseIndex(strings.NewReader(b.String()), unlimited)
	require.NoError(t, err)
	assert.Len(t, got, 5000)
}

func TestParseIndexStopsWhenMemoryIsFull(t *testing.T) {
	var b strings.Builder
	b.WriteString("entries:\n  demo:\n")
	for i := range 5000 {
		fmt.Fprintf(&b, "  - version: 1.0.%d\n    urls: [a.tgz]\n", i)
	}
	for name, raw := range map[string]string{"small": b.String(), "large": pad(b.String()), "one chart": "entries:\n  demo: []\n"} {
		_, err := parseIndex(strings.NewReader(raw), func(int64) error { return errFull })
		assert.ErrorIs(t, err, errFull, name)
	}
}

// Bitnami's index has 27 MB; decoded as a whole it takes far more than 300 MB.
func TestParseIndexMemory(t *testing.T) {
	entry := "  - annotations:\n      images: |\n" + strings.Repeat("        - name: demo\n          image: docker.io/library/demo:1.2.3\n", 8) + "    urls: [a.tgz]\n"
	const n = 20_000
	digest := strings.Repeat("a", 64)
	r, w := io.Pipe()
	go func() {
		_, _ = io.WriteString(w, "entries:\n  demo:\n")
		for i := range n {
			_, _ = fmt.Fprintf(w, "%s    version: 1.0.%d\n    digest: %s\n", entry, i, digest)
		}
		w.Close()
	}()
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	var taken int64
	got, err := parseIndex(r, func(n int64) error { taken += n; return nil })
	require.NoError(t, err)
	runtime.GC()
	runtime.ReadMemStats(&after)
	assert.Len(t, got["demo"], n)
	assert.Less(t, int64(after.HeapAlloc)-int64(before.HeapAlloc), int64(20<<20), "kept")
	assert.InEpsilon(t, int64(after.HeapAlloc)-int64(before.HeapAlloc), taken, 0.3, "the estimate")
	runtime.KeepAlive(got)
}

func TestTagsAndFind(t *testing.T) {
	idx, err := parseIndex(strings.NewReader(smallIndex), unlimited)
	require.NoError(t, err)
	assert.Equal(t, []string{"1.10.0_build.1", "1.9.0"}, idx.tags("demo"))
	assert.Equal(t, []string{"v2.0.0", "2.0.0"}, idx.tags("other"))
	assert.Empty(t, idx.tags("missing"))
	for tag, want := range map[string]string{
		"1.10.0_build.1": "1.10.0+build.1", "v1.10.0_build.1": "1.10.0+build.1", "1.9.0": "v1.9.0", "v1.9.0": "v1.9.0",
	} {
		assert.Equal(t, want, idx.find("demo", tag).Version, tag)
	}
	assert.Equal(t, "2.0.0", idx.find("other", "2.0.0").Version)
	assert.Equal(t, "v2.0.0", idx.find("other", "v2.0.0").Version)
	assert.Nil(t, idx.find("demo", "1.9"))
	assert.Nil(t, idx.find("missing", "1.9.0"))
}
