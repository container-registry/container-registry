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
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- verifying the sha1 spool hash
	"encoding/base64"
	"errors"
	"io"
	"testing"

	godigest "github.com/opencontainers/go-digest"
)

func randBytes(t *testing.T, n int) []byte {
	t.Helper()
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return b
}

func roundTrip(t *testing.T, sp *Spooled, want []byte) {
	t.Helper()
	if sp.Size() != int64(len(want)) {
		t.Fatalf("size = %d, want %d", sp.Size(), len(want))
	}
	wantDigest := godigest.FromBytes(want)
	if sp.Digest() != wantDigest {
		t.Fatalf("digest = %s, want %s", sp.Digest(), wantDigest)
	}
	// Open twice: readers must be independent and repeatable.
	for i := 0; i < 2; i++ {
		rc, err := sp.Open()
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(rc)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("read %d: content mismatch (%d vs %d bytes)", i, len(got), len(want))
		}
	}
}

func TestFromReaderInMemory(t *testing.T) {
	data := randBytes(t, 1024)
	sp, err := FromReader(bytes.NewReader(data), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	if sp.file != nil {
		t.Fatal("small payload spilled to disk")
	}
	roundTrip(t, sp, data)
}

func TestFromReaderSpillsToDisk(t *testing.T) {
	data := randBytes(t, 3*1024)
	sp, err := fromReader(bytes.NewReader(data), 1<<20, 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	if sp.file == nil {
		t.Fatal("payload over threshold did not spill")
	}
	if sp.mem != nil {
		t.Fatal("memory buffer kept after spill")
	}
	roundTrip(t, sp, data)
}

func TestFromReaderTooLarge(t *testing.T) {
	data := randBytes(t, 2048)
	_, err := fromReader(bytes.NewReader(data), 1024, 256)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestFromReaderExactLimit(t *testing.T) {
	data := randBytes(t, 1024)
	sp, err := FromReader(bytes.NewReader(data), 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	roundTrip(t, sp, data)
}

func TestTeeWithinLimit(t *testing.T) {
	data := randBytes(t, 1024)
	var out bytes.Buffer
	sp, err := Tee(&out, bytes.NewReader(data), 1024)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	roundTrip(t, sp, data)
	if !bytes.Equal(out.Bytes(), data) {
		t.Fatalf("writer got %d bytes, want %d", out.Len(), len(data))
	}
}

func TestTeeOverLimitStillCopiesEverything(t *testing.T) {
	data := randBytes(t, 3*32*1024+17)
	var out bytes.Buffer
	sp, err := Tee(&out, bytes.NewReader(data), 1024)
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
	if want := godigest.FromBytes(data); sp.Digest() != want {
		t.Fatalf("digest = %s, want %s", sp.Digest(), want)
	}
	if _, err := sp.Open(); !errors.Is(err, ErrClosed) {
		t.Fatalf("open: %v, want ErrClosed", err)
	}
	if !bytes.Equal(out.Bytes(), data) {
		t.Fatalf("writer got %d bytes, want %d", out.Len(), len(data))
	}
}

// failingWriter accepts n bytes, then fails like a client that went away.
type failingWriter struct{ n int }

func (f *failingWriter) Write(p []byte) (int, error) {
	if len(p) > f.n {
		return 0, io.ErrClosedPipe
	}
	f.n -= len(p)
	return len(p), nil
}

func TestTeeOverLimitReportsWriteError(t *testing.T) {
	_, err := Tee(&failingWriter{n: 2048}, bytes.NewReader(randBytes(t, 64*1024)), 1024)
	if !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("err = %v, want io.ErrClosedPipe", err)
	}
}

// errThenEOF returns all of data with err in one read, then EOF.
type errThenEOF struct {
	data []byte
	err  error
}

func (r *errThenEOF) Read(p []byte) (int, error) {
	if len(r.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	if len(r.data) == 0 {
		return n, r.err
	}
	return n, nil
}

func TestTeeKeepsReadErrorOnLimitCrossingRead(t *testing.T) {
	r := &errThenEOF{data: randBytes(t, 1025), err: io.ErrUnexpectedEOF}
	_, err := Tee(io.Discard, r, 1024)
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("err = %v, want io.ErrUnexpectedEOF", err)
	}
}

func TestExtraHashes(t *testing.T) {
	data := randBytes(t, 4096)
	sp, err := FromReader(bytes.NewReader(data), 1<<20, SHA1, SHA512, MD5)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	want := sha1.Sum(data) // #nosec G401
	if !bytes.Equal(sp.Sum(SHA1), want[:]) {
		t.Fatal("sha1 mismatch")
	}
	if sp.Sum(SHA512) == nil || sp.Sum(MD5) == nil {
		t.Fatal("missing requested hashes")
	}
	if sp.Sum(Hash("unrequested")) != nil {
		t.Fatal("unrequested hash present")
	}
}

func TestFromBase64(t *testing.T) {
	data := randBytes(t, 2048)
	encoded := base64.StdEncoding.EncodeToString(data)
	sp, err := FromBase64(bytes.NewReader([]byte(encoded)), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	roundTrip(t, sp, data)
}

func TestFromBase64LimitIsDecodedSize(t *testing.T) {
	data := randBytes(t, 2048)
	encoded := base64.StdEncoding.EncodeToString(data)
	if _, err := FromBase64(bytes.NewReader([]byte(encoded)), 1024); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v, want ErrTooLarge", err)
	}
}

func TestFromBytes(t *testing.T) {
	data := randBytes(t, 512)
	sp, err := FromBytes(data, SHA1)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	roundTrip(t, sp, data)
	if sp.Sum(SHA1) == nil {
		t.Fatal("missing sha1")
	}
}

func TestFromBytesEmpty(t *testing.T) {
	sp, err := FromBytes(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer sp.Close()
	roundTrip(t, sp, nil)
}

func TestCloseIdempotent(t *testing.T) {
	sp, err := fromReader(bytes.NewReader(randBytes(t, 2048)), 1<<20, 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := sp.Close(); err != nil {
		t.Fatal(err)
	}
	if err := sp.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestFromBytesAliasesWithoutCopying(t *testing.T) {
	data := []byte("hello spool")
	sp, err := FromBytes(data, SHA1, SHA512)
	if err != nil {
		t.Fatalf("FromBytes: %v", err)
	}
	defer sp.Close()

	if sp.Size() != int64(len(data)) {
		t.Fatalf("size = %d, want %d", sp.Size(), len(data))
	}
	want := godigest.FromBytes(data)
	if sp.Digest() != want {
		t.Fatalf("digest = %s, want %s", sp.Digest(), want)
	}
	if len(sp.Sum(SHA1)) == 0 || len(sp.Sum(SHA512)) == 0 {
		t.Fatal("extra hashes not computed")
	}
	got, err := sp.Bytes()
	if err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	if &got[0] != &data[0] {
		t.Fatal("FromBytes copied the caller's slice instead of aliasing it")
	}
}

func TestReadAfterCloseFails(t *testing.T) {
	sp, err := FromBytes([]byte("payload"))
	if err != nil {
		t.Fatalf("FromBytes: %v", err)
	}
	if err := sp.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	// Close is idempotent.
	if err := sp.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := sp.Open(); !errors.Is(err, ErrClosed) {
		t.Fatalf("Open after Close: err = %v, want ErrClosed", err)
	}
	if _, err := sp.Bytes(); !errors.Is(err, ErrClosed) {
		t.Fatalf("Bytes after Close: err = %v, want ErrClosed", err)
	}
}
