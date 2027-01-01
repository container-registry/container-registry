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
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"sigs.k8s.io/yaml"
	goyaml "sigs.k8s.io/yaml/goyaml.v2"
	yamlnode "sigs.k8s.io/yaml/goyaml.v3"
)

// ReadLimited reads r to its end and fails with ErrTooLarge past limit bytes.
func ReadLimited(r io.Reader, limit int64) ([]byte, error) {
	limit = min(max(limit, 0), math.MaxInt64-1)
	raw, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(raw)) > limit {
		return nil, fmt.Errorf("%w: more than %d bytes", ErrTooLarge, limit)
	}
	return raw, err
}

// Work is one budget of bytes for all readers of a check. With a reader around
// the packed source and one around what comes out of it, neither empty blocks
// nor sparse tar entries go uncounted. Not for concurrent use.
type Work struct {
	ctx         context.Context
	limit, left int64
	err         error
}

// NewWork returns a budget of limit bytes that also ends with ctx.
func NewWork(ctx context.Context, limit int64) *Work {
	limit = min(max(limit, 0), math.MaxInt64-1)
	return &Work{ctx: ctx, limit: limit, left: limit}
}

// Err returns what stopped the work, for callers whose library hides it.
func (w *Work) Err() error { return w.err }

// Reader returns r with every byte read from it taken from the budget.
func (w *Work) Reader(r io.Reader) io.Reader { return &workReader{w: w, r: r} }

// ReaderAt is Reader for a source that is read at offsets, as a zip file is.
func (w *Work) ReaderAt(r io.ReaderAt) io.ReaderAt { return &workReaderAt{w: w, r: r} }

// open reports whether the budget and the context allow another read.
func (w *Work) open() error {
	if w.err == nil {
		w.err = w.ctx.Err()
	}
	return w.err
}

// spend takes a read of n bytes from the budget.
func (w *Work) spend(n int, err error) (int, error) {
	w.left -= int64(n)
	if w.left < 0 && w.err == nil {
		w.err = fmt.Errorf("%w: unpacks to more than %d bytes", ErrTooLarge, w.limit)
	}
	if w.err != nil {
		return 0, w.err
	}
	return n, err
}

// maxEmptyReads is how often in a row a reader may return nothing, as in bufio.
const maxEmptyReads = 100

type workReader struct {
	w     *Work
	r     io.Reader
	empty int
}

func (r *workReader) Read(p []byte) (int, error) {
	if err := r.w.open(); err != nil || len(p) == 0 {
		return 0, err
	}
	// one byte past the budget tells a full one from an exceeded one
	n, err := r.r.Read(p[:min(int64(len(p)), r.w.left+1)])
	if r.empty++; n > 0 || err != nil {
		r.empty = 0
	}
	if r.empty == maxEmptyReads && r.w.err == nil {
		r.w.err = io.ErrNoProgress
	}
	return r.w.spend(n, err)
}

type workReaderAt struct {
	w *Work
	r io.ReaderAt
}

func (r *workReaderAt) ReadAt(p []byte, off int64) (int, error) {
	if err := r.w.open(); err != nil {
		return 0, err
	}
	return r.w.spend(r.r.ReadAt(p, off))
}

// YAMLLimit bounds one YAML document. Memory follows the number of values far
// more than the bytes: a list of one-letter strings takes 300 times its size.
type YAMLLimit struct {
	Bytes  int
	Values int // the marks that start a value: about one per line and list item
}

// UnmarshalYAML is yaml.Unmarshal of sigs.k8s.io/yaml after CheckYAML.
func UnmarshalYAML(raw []byte, v any, limit YAMLLimit) error {
	if err := CheckYAML(raw, limit); err != nil {
		return err
	}
	return yaml.Unmarshal(raw, v)
}

// CheckYAML refuses what plain metadata does not need and what can make a small
// document expensive: aliases, tags, directives, a second document and UTF-16.
// Past a size it fails with ErrTooLarge.
func CheckYAML(raw []byte, limit YAMLLimit) error {
	plain, err := ScanYAML(raw, limit)
	if err != nil || plain {
		return err
	}
	// The parser of sigs.k8s.io/yaml reads a copy in which no alias has its anchor and
	// each tag follows one with an unknown handle, so it reports the first. In text this does no harm.
	broken := strings.NewReplacer("&", "&x", "*", "*y", "!", "!x!y !").Replace(string(raw))
	err = goyaml.Unmarshal([]byte(broken), &parseOnly{})
	switch {
	case err == nil:
		return nil
	case strings.Contains(err.Error(), "unknown anchor"):
		return errors.New("YAML aliases are not supported")
	case strings.Contains(err.Error(), "undefined tag handle"):
		return errors.New("YAML tags are not supported")
	}
	return err
}

// parseOnly is the target of a document that is parsed but not decoded.
type parseOnly struct{}

func (*parseOnly) UnmarshalYAML(func(any) error) error { return nil }

// YAMLAllow is what ParseYAML accepts beyond CheckYAML.
type YAMLAllow struct {
	Tags       []string // in full: "!example/version"; a "!" alone is always fine
	Aliases    int      // in the document; none may be inside an aliased value
	AliasBytes int      // of one aliased value
	Depth      int      // of nesting
}

// maxYAMLKeys bounds one map: the decoder compares each key with each other key.
const maxYAMLKeys = 1000

// ParseYAML is CheckYAML for a format whose files do hold aliases or tags. Decode
// what it returns, so that no second parser reads raw.
func ParseYAML(raw []byte, limit YAMLLimit, allow YAMLAllow) (*yamlnode.Node, error) {
	if _, err := ScanYAML(raw, limit); err != nil {
		return nil, err
	}
	var doc yamlnode.Node
	if err := yamlnode.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	// with its aliases written out a document may take twice its size, and a bit for tiny ones
	c := yamlCheck{allow: allow, aliases: allow.Aliases, bytes: 2*len(raw) + 100}
	if err := c.take(&doc, 0, false); err != nil {
		return nil, err
	}
	return &doc, nil
}

type yamlCheck struct {
	allow          YAMLAllow
	aliases, bytes int // left
}

func (c *yamlCheck) take(n *yamlnode.Node, depth int, aliased bool) error {
	c.bytes -= len(n.Value) + 1
	switch {
	case c.bytes < 0:
		return fmt.Errorf("%w: YAML with its aliases written out", ErrTooLarge)
	case depth > c.allow.Depth:
		return fmt.Errorf("%w: YAML nested deeper than %d", ErrTooLarge, c.allow.Depth)
	case len(n.Content) > 2*maxYAMLKeys && n.Kind == yamlnode.MappingNode:
		return fmt.Errorf("%w: YAML map with more than %d keys", ErrTooLarge, maxYAMLKeys)
	case n.Style&yamlnode.TaggedStyle != 0 && !slices.Contains(c.allow.Tags, n.Tag):
		return fmt.Errorf("YAML tag %.60q is not supported", n.Tag)
	case n.Kind == yamlnode.AliasNode && aliased:
		return errors.New("YAML aliases inside an aliased value are not supported")
	case n.Kind == yamlnode.AliasNode:
		if c.aliases--; c.aliases < 0 {
			return fmt.Errorf("%w: more than %d YAML aliases", ErrTooLarge, c.allow.Aliases)
		}
		before := c.bytes
		if err := c.take(n.Alias, depth, true); err != nil {
			return err
		}
		if before-c.bytes > c.allow.AliasBytes {
			return fmt.Errorf("%w: aliased YAML value of more than %d bytes", ErrTooLarge, c.allow.AliasBytes)
		}
	}
	type key struct {
		kind yamlnode.Kind
		text string
	}
	var keys map[key]bool
	if n.Kind == yamlnode.MappingNode {
		keys = make(map[key]bool, len(n.Content)/2)
	}
	for i, child := range n.Content {
		if keys != nil && i%2 == 0 {
			k := key{child.Kind, child.Value}
			if keys[k] { // the decoder keeps an error for each pair of equal keys
				return fmt.Errorf("YAML key %.60q occurs twice in a map", child.Value)
			}
			keys[k] = true
		}
		if err := c.take(child, depth+1, aliased); err != nil {
			return err
		}
	}
	return nil
}

// ScanYAML does the checks of CheckYAML that need no parser. If plain is true,
// raw holds neither alias nor tag and nothing is left to check.
func ScanYAML(raw []byte, limit YAMLLimit) (plain bool, err error) {
	if len(raw) > limit.Bytes {
		return false, fmt.Errorf("%w: more than %d bytes of YAML", ErrTooLarge, limit.Bytes)
	}
	if bytes.HasPrefix(raw, []byte("\xff\xfe")) || bytes.HasPrefix(raw, []byte("\xfe\xff")) {
		return false, errors.New("YAML in UTF-16 is not supported")
	}
	marks := 0
	for _, mark := range []string{"\n", "\r", "\u0085", "\u2028", "\u2029", ",", "[", "{", "- ", "-\t", "? ", "?\t"} {
		marks += bytes.Count(raw, []byte(mark))
	}
	if marks > limit.Values {
		return false, fmt.Errorf("%w: YAML with more than %d values", ErrTooLarge, limit.Values)
	}
	if err := oneYAMLDocument(raw); err != nil {
		return false, err
	}
	return !startsYAMLWord(raw, '!') && !(startsYAMLWord(raw, '&') && startsYAMLWord(raw, '*')), nil
}

// oneYAMLDocument refuses directives and content after the first document.
func oneYAMLDocument(raw []byte) error {
	started, ended := false, false
	for line := range bytes.FieldsFuncSeq(bytes.TrimPrefix(raw, []byte("\ufeff")), isYAMLBreak) {
		if line[0] == '%' {
			return errors.New("YAML directives are not supported")
		}
		if len(line) == 3 || len(line) > 3 && (line[3] == ' ' || line[3] == '\t') {
			switch string(line[:3]) {
			case "---":
				started, ended = true, started
				line = line[3:]
			case "...":
				ended = started
				continue
			}
		}
		if line = bytes.TrimLeft(line, " \t"); len(line) == 0 || line[0] == '#' {
			continue
		}
		if ended {
			return errors.New("more than one YAML document is not supported")
		}
		started = true
	}
	return nil
}

func isYAMLBreak(r rune) bool {
	return r == '\n' || r == '\r' || r == '\u0085' || r == '\u2028' || r == '\u2029'
}

// startsYAMLWord reports whether a word of raw starts with sigil, as an anchor,
// an alias and a tag do. Text like "Q & A" or "?a=1&b=2" does not count.
func startsYAMLWord(raw []byte, sigil byte) bool {
	for i := 0; ; i++ {
		n := bytes.IndexByte(raw[i:], sigil)
		if n < 0 {
			return false
		}
		i += n
		inWord := i > 0 && isWordByte(raw[i-1])
		alone := i+1 == len(raw) || strings.IndexByte(" \t\r\n", raw[i+1]) >= 0
		if !inWord && (!alone || sigil == '!') { // a tag may be a "!" alone
			return true
		}
	}
}

func isWordByte(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}
