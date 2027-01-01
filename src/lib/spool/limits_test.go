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

package spool

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/flate"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	goyaml "sigs.k8s.io/yaml/goyaml.v2"
	yamlnode "sigs.k8s.io/yaml/goyaml.v3"
)

func TestUnmarshalYAMLLimits(t *testing.T) {
	const many = 100_001
	for name, doc := range map[string]string{
		"text over the limit":   "a: " + strings.Repeat("a", 5<<20),
		"flow list":             "a: [" + strings.Repeat("a,", many) + "a]",
		"block list":            "a:\n" + strings.Repeat("- a\n", many),
		"nested list":           strings.Repeat("- ", many) + "a",
		"nested list with tabs": strings.Repeat("-\t", many) + "a",
		"nested keys":           strings.Repeat("? ", many) + "a",
		"CR lines":              strings.Repeat("a: b\r", many),
		"NEL lines":             strings.Repeat("a: b\u0085", many),
		"LS lines":              strings.Repeat("a: b\u2028", many),
		"PS lines":              strings.Repeat("a: b\u2029", many),
	} {
		var v any
		assert.ErrorIs(t, UnmarshalYAML([]byte(doc), &v, YAMLLimit{Bytes: 5 << 20, Values: 100_000}), ErrTooLarge, name)
	}
}

func TestUnmarshalYAMLRefuses(t *testing.T) {
	const alias, tag, directive, document = "aliases", "tags", "directives", "more than one"
	long := strings.Repeat("a", 100_000)
	for doc, want := range map[string]string{
		"a: &a b\nc: *a\n":            alias,
		"a: &a [*a]\n":                alias,
		"a: &a b\n*a : c\n":           alias,
		"a: &a {b: c}\nd: {<<: *a}\n": alias,
		"[&a " + long + strings.Repeat(", *a", 1000) + "]":          alias,
		"x: &a 0." + strings.Repeat("1", 1<<20) + "\ny: [*a, *a]\n": alias,
		"x: &a " + long + "\ny: &a b\nz: [*a, *a]\n":                alias,
		"a: &a [x, x]\nb: &b [*a, *a]\nc: [*b, *b]\n":               alias,
		`{k: &q ", z: '", l: *q, m: "', n: b"}`:                     alias, // the quotes open only after the anchor
		"[foo &a# , &b c, *b\n]":                                    alias,
		"a: !foo b\n":                                               tag,
		"!foo\na: b\n":                                              tag,
		"[a,!foo b]\n":                                              tag,
		"a: !<tag:x,1:y> b\n":                                       tag,
		"a: ! b\n":                                                  tag,
		"a: !!str b\n":                                              tag,
		"a: !!binary aGk=\n":                                        tag,
		"a: !!bin%61ry aGk=\n":                                      tag,
		"a: &a !!binary aGk=\nb: *a\n":                              tag,
		"a: !example/other {}\n":                                    tag,
		"a: !ok/x b\n":                                              tag,
		"%TAG !a! tag:" + long + "\n---\n[" + strings.Repeat("!a!b c,", 100) + "]": directive,
		"\ufeff%YAML 1.1\n---\na: b\n":                                             directive,
		"a: b\n...\n%TAG ! x\n---\nc\n":                                            directive,
		"a: b\r%TAG ! x\r":                                                         directive,
		"a: b\u0085%TAG ! x\n":                                                     directive,
		"a: b\u2028%TAG ! x\n":                                                     directive,
		"a: b\u2029%TAG ! x\n":                                                     directive,
		"\xff\xfe%\x00T\x00":                                                       "UTF-16",
		"\xfe\xff\x00a":                                                            "UTF-16",
		"a: b\n---\nc: [&a x, *a]\n":                                               document,
		"---\n---\na: b\n":                                                         document,
		"a: b\n--- c\n":                                                            document,
		"a: b\n...\nc: d\n":                                                        document,
		"a: b\u2028---\u2028c: d":                                                  document,
	} {
		var v any
		err := UnmarshalYAML([]byte(doc), &v, YAMLLimit{Bytes: 5 << 20, Values: 10_000})
		assert.ErrorContains(t, err, want, "%.60q", doc)
	}
}

func TestUnmarshalYAMLAccepts(t *testing.T) {
	for doc, want := range map[string]any{
		"---\na: b\n":                            map[string]any{"a": "b"},
		"\ufeff--- # x\na: b\n":                  map[string]any{"a": "b"},
		"# x\n\n---\na: b\n---\n":                map[string]any{"a": "b"},
		"a: b\n...\n# x\n":                       map[string]any{"a": "b"},
		"a: |\n  ---\n  %TAG\n  &x *x !x\n":      map[string]any{"a": "---\n%TAG\n&x *x !x\n"},
		"image: demo:%TAG%\n":                    map[string]any{"image": "demo:%TAG%"},
		"a: Q &A for *all* !important wow!\n":    map[string]any{"a": "Q &A for *all* !important wow!"},
		"a: \"&x *x !x\"\nb: '&x *x !x' # &x *x": map[string]any{"a": "&x *x !x", "b": "&x *x !x"},
		"a: &unused b\n":                         map[string]any{"a": "b"},
		"":                                       nil,
	} {
		var v any
		assert.NoError(t, UnmarshalYAML([]byte(doc), &v, YAMLLimit{Bytes: 1000, Values: 100}), "%q", doc)
		assert.Equal(t, want, v, "%q", doc)
	}
	var v any
	assert.ErrorContains(t, UnmarshalYAML([]byte("a: [b *c"), &v, YAMLLimit{Bytes: 1000, Values: 100}), "yaml:", "a fault is reported as one")
}

// aliasedDoc has a step for each alias.
func aliasedDoc(aliases int, text string) string {
	var b strings.Builder
	b.WriteString("--- !example/plan\nname: demo\nowner: !example/person\n  name: Ann\nsteps:\n")
	for i := range aliases {
		fmt.Fprintf(&b, `- !example/step
  name: step%[1]d
  before: &id%03[1]d !example/check
    any:
    - ! 'yes'
    - '%[2]s'
  after: *id%03[1]d
`, i, text)
	}
	return b.String()
}

func TestParseYAML(t *testing.T) {
	limit := YAMLLimit{Bytes: 4 << 20, Values: 200_000}
	allow := YAMLAllow{
		Tags:    []string{"!example/plan", "!example/person", "!example/step", "!example/check", "!binary"},
		Aliases: 64, AliasBytes: 4 << 10, Depth: 16,
	}
	var files strings.Builder
	files.WriteString("name: demo\nfiles:\n")
	for i := range 65_000 {
		fmt.Fprintf(&files, "- some/path/%d.txt\n", i)
	}
	var keys strings.Builder
	for i := range maxYAMLKeys + 1 {
		fmt.Fprintf(&keys, "k%d: a\n", i)
	}
	long, pad := strings.Repeat("a", 5000), "\npad: "+strings.Repeat("a", 100_000)+"\n"
	const tagged = "--- !example/"
	for name, c := range map[string]struct{ doc, want string }{
		"plain":                  {"name: demo\n", ""},
		"23 aliases":             {aliasedDoc(23, "1.0"), ""},
		"64 aliases":             {aliasedDoc(64, "1.0"), ""},
		"65 aliases":             {aliasedDoc(65, "1.0"), "more than 64 YAML aliases"},
		"65,000 files":           {files.String(), ""},
		"binary with one mark":   {"name: demo\ntext: !binary |-\n  aGVsbG8=\n", ""},
		"aliased value of 5 KB":  {"a: &a " + long + "\nb: *a" + pad, "aliased YAML value"},
		"aliased list of 5 KB":   {"a: &a [" + strings.Repeat("aaaaaaaaa,", 500) + "]\nb: *a" + pad, "aliased YAML value"},
		"more than twice":        {"a: &a " + long[:4000] + "\nb: [*a, *a]\n", "aliases written out"},
		"aliased long number":    {"a: &a 0." + strings.Repeat("1", 3<<20) + "\nb: [" + strings.Repeat("*a, ", 60) + "]\n", "ErrTooLarge"},
		"nested aliases":         {"a: &a [x]\nb: &b [*a]\nc: *b" + pad, "inside an aliased value"},
		"alias of itself":        {"a: &a [*a]" + pad, "inside an aliased value"},
		"nested too deep":        {strings.Repeat("[", 17) + strings.Repeat("]", 17), "deeper than 16"},
		"too many keys":          {keys.String(), "more than 1000 keys"},
		"1000 equal keys":        {"{" + strings.Repeat("a: b, ", 1000) + "}", "occurs twice"},
		"two lists as keys":      {"? [a]\n: b\n? [c]\n: d\n", "occurs twice"}, // the decoder compares no deeper
		"same key in two maps":   {"name: demo\na: {name: x}\n", ""},
		"other tag":              {tagged + "other\nname: demo\n", "tag"},
		"longer tag":             {tagged + "plan2\nname: demo\n", "tag"},
		"!!binary":               {"name: !!binary aGk=\n", "tag"},
		"!!binary, full":         {"name: !<tag:yaml.org,2002:binary> aGk=\n", "tag"},
		"!!binary, escaped":      {"name: !!bin%61ry aGk=\n", "tag"},
		"tag on an aliased list": {"a: &a !x [b]\nb: *a\n", "tag"},
		"directive":              {"%TAG !a! tag:x\n---\nname: demo\n", "directives"},
		"second document":        {"name: demo\n---\na: b\n", "more than one"},
	} {
		doc, err := ParseYAML([]byte(c.doc), limit, allow)
		if c.want == "ErrTooLarge" {
			assert.ErrorIs(t, err, ErrTooLarge, name)
			assert.Nil(t, doc, name)
			continue
		}
		if c.want != "" {
			assert.ErrorContains(t, err, c.want, name)
			assert.Nil(t, doc, name)
			continue
		}
		var v struct {
			Name  string `yaml:"name"`
			Steps []struct {
				Name string `yaml:"name"`
			} `yaml:"steps"`
		}
		if assert.NoError(t, err, name) && assert.NoError(t, doc.Decode(&v), name) {
			assert.Equal(t, "demo", v.Name, name)
		}
	}
	doc, err := ParseYAML(nil, limit, allow)
	require.NoError(t, err)
	var v any
	require.NoError(t, doc.Decode(&v))
	require.Nil(t, v)
}

func decodedValues(v any) int {
	n := 1
	switch v := v.(type) {
	case []any:
		for _, item := range v {
			n += decodedValues(item)
		}
	case map[any]any:
		for key, value := range v {
			n += decodedValues(key) + decodedValues(value)
		}
	}
	return n
}

// A second parser, the only one that shows its nodes, says what a random document holds.
func TestCheckYAMLOnRandomDocuments(t *testing.T) {
	parts := []string{"a", "b", ":", ": ", " ", "  ", "\n", "\n", "\r", "- ", "-\t", "? ", ",", "[", "]", "{", "}", "'", `"`, "|\n", "#", "\u0085", "\u2028",
		"!!str ", "!x ", "---\n", "...\n", "%", "&a ", "*a", "&b ", "*b ", "&", "*", "!"}
	rnd := rand.New(rand.NewPCG(1, 2))
	accepted, refused := 0, 0
	for range 300_000 {
		var b strings.Builder
		for range 1 + rnd.IntN(16) {
			b.WriteString(parts[rnd.IntN(len(parts))])
		}
		raw := []byte(b.String())
		var doc, same any
		var node yamlnode.Node
		// "{}: a" is a map as a key for one parser, and ends after "{}" for the other
		if goyaml.Unmarshal(raw, &doc) != nil || yamlnode.Unmarshal(raw, &node) != nil || node.Decode(&same) != nil {
			continue
		}
		var holds func(n *yamlnode.Node) (anchor, other bool)
		holds = func(n *yamlnode.Node) (anchor, other bool) {
			anchor, other = n.Anchor != "", n.Kind == yamlnode.AliasNode || n.Style&yamlnode.TaggedStyle != 0
			for _, child := range n.Content {
				a, o := holds(child)
				anchor, other = anchor || a, other || o
			}
			return anchor, other
		}
		anchor, other := holds(&node)
		limit := YAMLLimit{Bytes: 1000, Values: 1000}
		if _, err := ScanYAML(raw, limit); err != nil {
			continue
		}
		err := CheckYAML(raw, limit)
		if other {
			refused++
			require.Error(t, err, "%q", raw)
			continue
		}
		if err != nil {
			require.True(t, anchor || bytes.ContainsRune(raw, '!'), "%q: %v", raw, err)
			continue
		}
		accepted++
		// a mark starts at most three values: a map, its key and its value
		if values := decodedValues(doc); values > 3 {
			_, err = ScanYAML(raw, YAMLLimit{Bytes: 1000, Values: (values-1)/3 - 1})
			require.ErrorIs(t, err, ErrTooLarge, "%q has %d values", raw, values)
		}
	}
	require.Greater(t, accepted, 10_000)
	require.Greater(t, refused, 1000)
}

func TestLimitsAtTheEndsOfTheirRange(t *testing.T) {
	for limit, ok := range map[int64]bool{math.MaxInt64: true, 0: false, -5: false} {
		_, err := ReadLimited(strings.NewReader("a"), limit)
		_, workErr := io.ReadAll(NewWork(t.Context(), limit).Reader(strings.NewReader("a")))
		if ok {
			assert.NoError(t, err)
			assert.NoError(t, workErr)
		} else {
			assert.ErrorIs(t, err, ErrTooLarge)
			assert.ErrorIs(t, workErr, ErrTooLarge)
		}
	}
}

// sparseEntry is a tar entry (pax sparse 1.0) of 2 KiB that reads as size zero bytes.
func sparseEntry(size int64) []byte {
	block := func(name string, flag byte, body string) []byte {
		b := make([]byte, 512+(len(body)+511)/512*512)
		copy(b, name)
		copy(b[100:], "0000644\x000000000\x000000000\x00")
		copy(b[124:], fmt.Sprintf("%011o\x0000000000000\x00", len(body)))
		b[156] = flag
		copy(b[257:], "ustar\x0000")
		copy(b[148:], "        ")
		sum := 0
		for _, c := range b[:512] {
			sum += int(c)
		}
		copy(b[148:], fmt.Sprintf("%06o\x00 ", sum))
		copy(b[512:], body)
		return b
	}
	records := ""
	for _, kv := range []string{"GNU.sparse.major=1", "GNU.sparse.minor=0", "GNU.sparse.name=big", fmt.Sprintf("GNU.sparse.realsize=%d", size)} {
		records += fmt.Sprintf("%d %s\n", len(kv)+4, kv) // every record is 10 to 99 bytes long
	}
	return append(block("pax", tar.TypeXHeader, records), block("big", tar.TypeReg, "0\n"+strings.Repeat("\x00", 510))...)
}

func gzipped(t *testing.T, raw []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err := zw.Write(raw)
	require.NoError(t, err)
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// paxHeaders is a tar of n headers of 1000 KiB and no content.
func paxHeaders(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for range n {
		require.NoError(t, tw.WriteHeader(&tar.Header{Typeflag: tar.TypeXGlobalHeader, Name: "pax",
			PAXRecords: map[string]string{"comment": strings.Repeat("a", 1000<<10)}}))
	}
	require.NoError(t, tw.Close())
	return buf.Bytes()
}

// skippable is a zip member, deflated, of n zstd frames of 1 MiB that yield nothing.
func skippable(t *testing.T, n int) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.CreateHeader(&zip.FileHeader{Name: "demo.zst", Method: zip.Deflate})
	require.NoError(t, err)
	for range n {
		_, err = w.Write(append([]byte{0x50, 0x2a, 0x4d, 0x18, 0, 0, 0x10, 0}, make([]byte, 1<<20)...))
		require.NoError(t, err)
	}
	require.NoError(t, z.Close())
	return buf.Bytes()
}

// emptyBlocks is a zip member of n deflate blocks that yield nothing.
func emptyBlocks(t *testing.T, n int) []byte {
	t.Helper()
	data := append(bytes.Repeat([]byte{0, 0, 0, 0xff, 0xff}, n), 1, 0, 0, 0xff, 0xff)
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.CreateRaw(&zip.FileHeader{Name: "demo.json", Method: zip.Deflate, CompressedSize64: uint64(len(data))})
	require.NoError(t, err)
	_, err = w.Write(data)
	require.NoError(t, err)
	require.NoError(t, z.Close())
	return buf.Bytes()
}

// readTarGz reads every entry of a .tar.gz to its end.
func readTarGz(w *Work, raw []byte) error {
	zr, err := gzip.NewReader(w.Reader(bytes.NewReader(raw)))
	if err != nil {
		return err
	}
	tr := tar.NewReader(w.Reader(zr))
	for {
		if _, err := tr.Next(); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if _, err := io.Copy(io.Discard, w.Reader(tr)); err != nil {
			return err
		}
	}
}

// readMember reads the one member of a zip, through zstd if it is named so.
func readMember(w *Work, raw []byte) error {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return err
	}
	data, err := zr.File[0].OpenRaw()
	if err != nil {
		return err
	}
	out := w.Reader(flate.NewReader(w.Reader(data)))
	if strings.HasSuffix(zr.File[0].Name, ".zst") {
		dec, err := zstd.NewReader(out, zstd.WithDecoderConcurrency(1))
		if err != nil {
			return err
		}
		defer dec.Close()
		out = w.Reader(dec)
	}
	_, err = io.Copy(io.Discard, out)
	return err
}

func TestWorkLimits(t *testing.T) {
	const limit = 8 << 20
	for name, c := range map[string]struct {
		read func(*Work, []byte) error
		raw  []byte
		ok   bool
	}{
		"small sparse entry":           {readTarGz, gzipped(t, sparseEntry(1<<20)), true},
		"sparse entry of 1 TB":         {readTarGz, gzipped(t, sparseEntry(1<<40)), false},
		"4 MB of tar headers":          {readTarGz, gzipped(t, paxHeaders(t, 4)), true},
		"12 MB of tar headers":         {readTarGz, gzipped(t, paxHeaders(t, 12)), false},
		"4 MB of zstd skippable data":  {readMember, skippable(t, 4), true},
		"12 MB of zstd skippable data": {readMember, skippable(t, 12), false},
		"4 MB of empty blocks":         {readMember, emptyBlocks(t, 4<<20/5), true},
		"12 MB of empty blocks":        {readMember, emptyBlocks(t, 12<<20/5), false},
	} {
		w := NewWork(t.Context(), limit)
		err := c.read(w, c.raw)
		if c.ok {
			assert.NoError(t, err, name)
			assert.NoError(t, w.Err(), name)
		} else {
			assert.ErrorIs(t, err, ErrTooLarge, name)
			assert.ErrorIs(t, w.Err(), ErrTooLarge, name)
		}
	}
}

func TestWorkIsOneBudgetForAllReaders(t *testing.T) {
	w := NewWork(t.Context(), 10)
	raw, err := io.ReadAll(w.Reader(strings.NewReader("12345")))
	require.NoError(t, err)
	require.Len(t, raw, 5)
	raw, err = io.ReadAll(w.Reader(strings.NewReader("12345")))
	require.NoError(t, err, "a budget used up to the last byte is enough")
	require.Len(t, raw, 5)
	_, err = io.ReadAll(w.Reader(strings.NewReader("1")))
	require.ErrorIs(t, err, ErrTooLarge)
	_, err = w.Reader(strings.NewReader("")).Read(make([]byte, 1))
	require.ErrorIs(t, err, ErrTooLarge, "it stays used up")
}

type emptyReader struct{ reads int }

func (e *emptyReader) Read([]byte) (int, error) { e.reads++; return 0, nil }

func TestWorkStopsWithoutProgress(t *testing.T) {
	src := &emptyReader{}
	_, err := io.Copy(io.Discard, NewWork(t.Context(), 1).Reader(src))
	require.ErrorIs(t, err, io.ErrNoProgress)
	require.Equal(t, maxEmptyReads, src.reads)
}

type zeros struct{ onRead func() }

func (z zeros) Read(p []byte) (int, error) { z.onRead(); clear(p); return len(p), nil }

func TestWorkEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	reads := 0
	w := NewWork(ctx, 1<<40)
	_, err := io.Copy(io.Discard, w.Reader(zeros{func() {
		if reads++; reads == 3 {
			cancel()
		}
	}}))
	require.ErrorIs(t, err, context.Canceled)
	require.ErrorIs(t, w.Err(), context.Canceled)
	require.Equal(t, 3, reads)
}

func TestWorkReaderAt(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	w := NewWork(ctx, 10)
	r := w.ReaderAt(strings.NewReader("0123456789"))
	p := make([]byte, 5)
	for range 2 {
		_, err := r.ReadAt(p, 5)
		require.NoError(t, err)
		require.Equal(t, "56789", string(p))
	}
	_, err := r.ReadAt(p, 0)
	require.ErrorIs(t, err, ErrTooLarge)

	r = NewWork(ctx, 10).ReaderAt(strings.NewReader("0123456789"))
	cancel()
	_, err = r.ReadAt(p, 0)
	require.ErrorIs(t, err, context.Canceled)
}

func TestReadLimited(t *testing.T) {
	raw, err := ReadLimited(strings.NewReader("1234"), 4)
	require.NoError(t, err)
	require.Equal(t, "1234", string(raw))
	_, err = ReadLimited(strings.NewReader("12345"), 4)
	require.ErrorIs(t, err, ErrTooLarge)
}

// The index of Bitnami, the largest known: 26.4 MB and 1.11 million values on 2026-12-28.
// The test has a tenth of it, and a tenth of the limits.
func TestCheckYAMLAcceptsTwiceTheLargestHelmIndex(t *testing.T) {
	var b strings.Builder
	b.WriteString("apiVersion: v1\nentries:\n  demo:\n")
	for i := range 11_500 {
		fmt.Fprintf(&b, "  - annotations:\n      images: |\n        - name: demo\n          image: docker.io/library/demo:1.2.%d-debian-12-r1\n        - name: exporter\n          image: docker.io/library/exporter:1.2.%d\n      licenses: Apache-2.0\n    apiVersion: v2\n    appVersion: 1.2.%d\n    created: \"2026-12-28T00:00:00.000000000Z\"\n    description: Demo is a server & a client for *all*.\n    digest: %064d\n    name: demo\n    urls:\n    - oci://registry.example.com/library/demo:1.2.%d\n    version: 1.2.%d\n", i, i, i, i, i, i)
	}
	require.Greater(t, b.Len(), 2*2_640_000)
	raw := []byte(b.String())
	_, err := ScanYAML(raw, YAMLLimit{Bytes: 10 << 20, Values: 2 * 111_000})
	require.ErrorIs(t, err, ErrTooLarge, "it has twice the values")
	require.NoError(t, CheckYAML(raw, YAMLLimit{Bytes: 10 << 20, Values: 250_000}))
}
