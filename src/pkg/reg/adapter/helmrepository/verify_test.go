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
	"bytes"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// eofWithData returns the last bytes together with io.EOF.
type eofWithData struct{ r io.Reader }

func (e eofWithData) Read(p []byte) (int, error) {
	n, err := e.r.Read(p)
	if err == nil && n < len(p) {
		return n, io.EOF
	}
	return n, err
}

func newVerified(content, claimed []byte, size int64, wrap func(io.Reader) io.Reader) *verifiedBody {
	return &verifiedBody{
		ReadCloser: io.NopCloser(wrap(bytes.NewReader(content))), left: size,
		verifier: digest.FromBytes(claimed).Verifier(), what: "x",
	}
}

func TestVerifiedBody(t *testing.T) {
	content := []byte(strings.Repeat("0123456789", 1000))
	bad := bytes.Clone(content)
	bad[len(bad)-1] = 'x'
	readers := map[string]func(io.Reader) io.Reader{
		"whole":        func(r io.Reader) io.Reader { return r },
		"one byte":     iotest.OneByteReader,
		"data and EOF": func(r io.Reader) io.Reader { return eofWithData{r} },
	}
	for name, wrap := range readers {
		t.Run(name, func(t *testing.T) {
			b := newVerified(content, content, int64(len(content)), wrap)
			got, err := io.ReadAll(b)
			require.NoError(t, err)
			assert.Equal(t, content, got)
			n, err := b.Read(make([]byte, 8))
			assert.Zero(t, n)
			assert.ErrorIs(t, err, io.EOF, "a read past the end after success")

			// a caller that stops at the size, never at an EOF
			b = newVerified(content, content, int64(len(content)), wrap)
			var out bytes.Buffer
			_, err = io.CopyN(&out, b, int64(len(content)))
			require.NoError(t, err)
			assert.Equal(t, content, out.Bytes())

			b = newVerified(bad, content, int64(len(content)), wrap)
			out.Reset()
			_, err = io.CopyN(&out, b, int64(len(content)))
			assert.ErrorContains(t, err, "changed")
			assert.Less(t, out.Len(), len(content), "the last piece does not leave")
			_, err = b.Read(make([]byte, 8))
			assert.ErrorContains(t, err, "changed", "and stays failed")
		})
	}
}

func TestVerifiedBodyEdges(t *testing.T) {
	t.Run("size 0, empty", func(t *testing.T) {
		n, err := newVerified(nil, nil, 0, func(r io.Reader) io.Reader { return r }).Read(make([]byte, 8))
		assert.Zero(t, n)
		assert.ErrorIs(t, err, io.EOF)
	})
	t.Run("size 0, other digest", func(t *testing.T) {
		_, err := newVerified(nil, []byte("a"), 0, func(r io.Reader) io.Reader { return r }).Read(make([]byte, 8))
		assert.ErrorContains(t, err, "changed")
	})
	t.Run("too short", func(t *testing.T) {
		_, err := io.ReadAll(newVerified([]byte("abc"), []byte("abcd"), 4, func(r io.Reader) io.Reader { return r }))
		assert.ErrorContains(t, err, "fewer bytes")
	})
	t.Run("too long, the stated size is read", func(t *testing.T) {
		got, err := io.ReadAll(newVerified([]byte("abcdef"), []byte("abcd"), 4, func(r io.Reader) io.Reader { return r }))
		require.NoError(t, err)
		assert.Equal(t, "abcd", string(got))
	})
	t.Run("read error", func(t *testing.T) {
		_, err := io.ReadAll(newVerified([]byte("abcd"), []byte("abcd"), 4, func(r io.Reader) io.Reader { return iotest.ErrReader(io.ErrUnexpectedEOF) }))
		assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
	})
	t.Run("empty buffer", func(t *testing.T) {
		n, err := newVerified([]byte("abcd"), []byte("abcd"), 4, func(r io.Reader) io.Reader { return r }).Read(nil)
		assert.Zero(t, n)
		assert.NoError(t, err)
	})
}
