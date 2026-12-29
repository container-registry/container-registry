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

// Package helmrepository is a source-only registry adapter that serves the charts of a classic
// Helm chart repository as the OCI artifacts "helm push" would make of them.
package helmrepository

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/Masterminds/semver/v3"
	yaml "sigs.k8s.io/yaml/goyaml.v3"

	"github.com/goharbor/harbor/src/lib/spool"
)

const (
	maxIndexBytes = 100 << 20
	// maxPieceBytes bounds what is decoded at once: a small index, or one version of a large one.
	maxPieceBytes  = 1 << 20
	maxPieceValues = 50_000
	maxPieceDepth  = 32
	maxVersions    = 250_000
)

var errIndexLayout = errors.New("index.yaml has a layout that is only supported up to 1 MiB")

// release is one version of a chart. An index may list a version several times,
// and not every entry has to carry the right digest.
type release struct {
	Version string
	URLs    []string
	Digests []string // sha256 in hex; empty if no entry has one
}

// index maps a chart name to its versions, in the order of index.yaml.
type index map[string][]*release

type indexEntry struct {
	Version string   `yaml:"version"`
	URLs    []string `yaml:"urls"`
	Digest  string   `yaml:"digest"`
}

// parseIndex reads an index.yaml. The YAML decoder needs many times the size of
// its input, so a large index is cut into its versions and decoded one by one.
// What the result takes in memory is asked from take before it grows.
func parseIndex(r io.Reader, take func(int64) error) (index, error) {
	br := bufio.NewReaderSize(r, maxPieceBytes+1)
	head, err := br.Peek(maxPieceBytes + 1)
	switch {
	case err == nil:
		return splitIndex(br, take)
	case errors.Is(err, io.EOF):
		// decoded as a whole, a map may have only so many keys
		if idx, err := splitIndex(bufio.NewReaderSize(bytes.NewReader(head), len(head)+1), take); err == nil || errors.Is(err, errFull) {
			return idx, err
		}
		return decodeIndex(head, take)
	}
	return nil, err
}

func decodeIndex(raw []byte, take func(int64) error) (index, error) {
	var doc struct {
		Entries yaml.Node `yaml:"entries"`
	}
	if err := decodePiece(raw, &doc); err != nil {
		return nil, err
	}
	if doc.Entries.IsZero() {
		return nil, errors.New("not the index.yaml of a chart repository: it has no entries")
	}
	var charts map[string][]indexEntry
	if err := doc.Entries.Decode(&charts); err != nil {
		return nil, fmt.Errorf("index.yaml: %w", err)
	}
	b := builder{index: index{}, take: take}
	for chart, entries := range charts {
		if err := b.start(chart); err != nil {
			return nil, err
		}
		for _, e := range entries {
			if err := b.add(chart, e); err != nil {
				return nil, err
			}
		}
	}
	return b.index, b.settle()
}

// decodePiece refuses equal keys and aliases, with which a few KB can take gigabytes.
func decodePiece(raw []byte, v any) error {
	doc, err := spool.ParseYAML(raw, spool.YAMLLimit{Bytes: maxPieceBytes, Values: maxPieceValues}, spool.YAMLAllow{Depth: maxPieceDepth})
	if err == nil {
		err = doc.Decode(v)
	}
	if err != nil {
		return fmt.Errorf("index.yaml: %w", err)
	}
	return nil
}

// splitIndex reads the block layout every index generator writes: "entries:",
// below it the chart names at one indent, below each a list of versions.
func splitIndex(r *bufio.Reader, take func(int64) error) (index, error) {
	s := splitter{builder: builder{index: index{}, take: take}, chartIndent: -1}
	for {
		line, err := readLine(r)
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		if lineErr := s.line(line); lineErr != nil {
			return nil, lineErr
		}
		if err != nil {
			break
		}
	}
	if err := s.flush(); err != nil {
		return nil, err
	}
	if !s.found {
		return nil, errors.New("not the index.yaml of a chart repository: it has no entries")
	}
	return s.index, s.settle()
}

func readLine(r *bufio.Reader) ([]byte, error) {
	line, err := r.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return nil, fmt.Errorf("%w: index.yaml has a line of more than %d bytes", spool.ErrTooLarge, maxPieceBytes)
	}
	return line, err
}

type splitter struct {
	builder
	found       bool // the entries key
	inEntries   bool
	chart       string
	chartIndent int
	itemIndent  int
	item        []byte
}

func (s *splitter) line(line []byte) error {
	text := bytes.TrimLeft(line, " ")
	indent := len(line) - len(text)
	text = bytes.TrimRight(text, " \t\r\n")
	isItem := bytes.HasPrefix(text, []byte("- ")) || string(text) == "-"
	switch {
	case len(text) == 0 || text[0] == '#':
		// inside a version it may be text of a block scalar
		if len(s.item) == 0 || len(text) > 0 && indent == 0 {
			return nil
		}
	case indent == 0:
		if err := s.flush(); err != nil {
			return err
		}
		key, rest, _ := bytes.Cut(text, []byte(":"))
		s.inEntries = string(bytes.Trim(key, `"'`)) == "entries"
		if s.inEntries && (s.found || !isEmptyValue(rest)) {
			return errIndexLayout
		}
		s.found = s.found || s.inEntries
		return nil
	case !s.inEntries:
		return nil
	case indent == s.chartIndent && !isItem, s.chartIndent < 0:
		s.chartIndent = indent
		return s.startChart(text)
	case isItem && (indent == s.itemIndent || s.itemIndent < 0 && indent >= s.chartIndent):
		if err := s.flush(); err != nil {
			return err
		}
		s.itemIndent = indent
	case s.itemIndent < 0 || indent <= s.itemIndent:
		return errIndexLayout
	}
	if len(s.item)+len(line) > maxPieceBytes {
		return fmt.Errorf("%w: index.yaml has a version of chart %.60q with more than %d bytes", spool.ErrTooLarge, s.chart, maxPieceBytes)
	}
	s.item = append(s.item, line...)
	return nil
}

func isEmptyValue(raw []byte) bool {
	raw = bytes.TrimLeft(raw, " \t")
	return len(raw) == 0 || raw[0] == '#'
}

func (s *splitter) startChart(text []byte) error {
	if err := s.flush(); err != nil {
		return err
	}
	var key map[string][]indexEntry
	if err := decodePiece(text, &key); err != nil {
		return err
	}
	if len(key) != 1 {
		return errIndexLayout
	}
	for name, entries := range key {
		if len(entries) > 0 {
			return errIndexLayout
		}
		s.chart = name
	}
	s.itemIndent = -1
	return s.start(s.chart)
}

func (s *splitter) flush() error {
	if len(s.item) == 0 {
		return nil
	}
	var entries []indexEntry
	if err := decodePiece(s.item, &entries); err != nil {
		return err
	}
	s.item = s.item[:0]
	for _, e := range entries {
		if err := s.add(s.chart, e); err != nil {
			return err
		}
	}
	return nil
}

type builder struct {
	index index
	count int
	last  map[string]*release // versions of the chart that was started last
	take  func(int64) error
	owed  int64 // bytes not yet asked from take
}

// Rough costs in memory besides the texts, checked by TestParseIndexMemory.
const (
	chartCost   = 200
	releaseCost = 80
	textCost    = 20
)

func (b *builder) owe(bytes int) error {
	if b.owed += int64(bytes); b.owed < 64<<10 {
		return nil
	}
	return b.settle()
}

func (b *builder) settle() error {
	owed := b.owed
	b.owed = 0
	return b.take(owed)
}

// start notes a chart even if none of its versions can be used: its name is taken.
func (b *builder) start(chart string) error {
	if b.count++; b.count > maxVersions {
		return fmt.Errorf("%w: index.yaml has more than %d versions", spool.ErrTooLarge, maxVersions)
	}
	if _, ok := b.index[chart]; ok {
		return fmt.Errorf("index.yaml lists chart %.60q twice", chart)
	}
	b.index[chart], b.last = nil, map[string]*release{}
	return b.owe(chartCost + len(chart))
}

// add takes an entry over unless Helm skips it too or its version cannot be a tag.
func (b *builder) add(chart string, e indexEntry) error {
	if !usable(e) {
		return nil
	}
	if b.count++; b.count > maxVersions {
		return fmt.Errorf("%w: index.yaml has more than %d versions", spool.ErrTooLarge, maxVersions)
	}
	r := b.last[e.Version]
	if r == nil {
		if err := b.owe(releaseCost + len(e.Version)); err != nil {
			return err
		}
		r = &release{Version: e.Version}
		b.last[e.Version] = r
		b.index[chart] = append(b.index[chart], r)
	}
	// Helm reads the first address only
	r.URLs = appendNew(r.URLs, e.URLs[0])
	cost := textCost + len(e.URLs[0]) // counted for a repeated one too, which is on the safe side
	// one that is too long stays wrong when it is cut
	digest := strings.ToLower(strings.TrimPrefix(e.Digest, "sha256:"))
	if digest = strings.Clone(digest[:min(len(digest), maxDigestText)]); digest != "" {
		r.Digests = appendNew(r.Digests, digest)
		cost += textCost + len(digest)
	}
	return b.owe(cost)
}

func usable(e indexEntry) bool {
	_, err := semver.NewVersion(e.Version)
	return err == nil && tagPattern.MatchString(tagOf(e.Version)) && len(e.URLs) > 0 && e.URLs[0] != "" && len(e.URLs[0]) <= maxAddress
}

const (
	maxAddress    = 2048
	maxDigestText = 70
)

// maxRepeats bounds what is kept of a version that is listed many times.
const maxRepeats = 50

func appendNew(list []string, s string) []string {
	if len(list) == maxRepeats || slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// tagPattern is the tag grammar of the OCI distribution spec.
var tagPattern = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9._-]{0,127}$`)

// tagOf writes a version as Helm does: a tag cannot hold a "+", and SemVer has no "_".
func tagOf(version string) string { return strings.ReplaceAll(version, "+", "_") }

// tags lists the versions of a chart. A leading "v" is left out, because Helm looks for the
// newest version among strict SemVer tags only. It stays if the index has both forms.
func (i index) tags(chart string) []string {
	releases := i[chart]
	known := make(map[string]bool, len(releases))
	for _, r := range releases {
		known[r.Version] = true
	}
	tags := make([]string, 0, len(releases))
	for _, r := range releases {
		version := r.Version
		if bare := strings.TrimPrefix(version, "v"); !known[bare] {
			version = bare
		}
		tags = append(tags, tagOf(version))
	}
	return tags
}

// find returns the version a tag stands for, with or without its leading "v", or nil.
func (i index) find(chart, tag string) *release {
	version := strings.ReplaceAll(tag, "_", "+")
	other := "v" + version
	if bare, ok := strings.CutPrefix(version, "v"); ok {
		other = bare
	}
	var second *release
	for _, r := range i[chart] {
		switch r.Version {
		case version:
			return r
		case other:
			second = r
		}
	}
	return second
}
