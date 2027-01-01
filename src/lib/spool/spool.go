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

// Package spool buffers request payloads with bounded memory. Payloads up to
// the memory threshold stay in RAM; anything larger spills to an unlinked
// temp file, so core never holds a full artifact on the heap. Content hashes
// are computed once, while the bytes stream in.
package spool

import (
	"bytes"
	"crypto/md5"  // #nosec G501 -- a checksum clients ask for, not a security control
	"crypto/sha1" // #nosec G505 -- a checksum clients ask for, not a security control
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"

	godigest "github.com/opencontainers/go-digest"
)

// ErrTooLarge is returned by FromReader when the input exceeds the limit.
// Handlers map it to 413 instead of silently truncating.
var ErrTooLarge = errors.New("payload exceeds size limit")

// DefaultMemoryThreshold is the largest payload kept fully in memory.
const DefaultMemoryThreshold = 1 << 20

// Hash selects an extra digest to compute while spooling. SHA-256 is always
// computed.
type Hash string

// Extra hashes a caller can ask for.
const (
	MD5    Hash = "md5"
	SHA1   Hash = "sha1"
	SHA512 Hash = "sha512"
)

func newHasher(h Hash) (hash.Hash, error) {
	switch h {
	case MD5:
		return md5.New(), nil // #nosec G401
	case SHA1:
		return sha1.New(), nil // #nosec G401
	case SHA512:
		return sha512.New(), nil
	default:
		return nil, fmt.Errorf("spool: unsupported hash %q", h)
	}
}

// Spooled is one buffered payload. It is not safe for concurrent use.
// Close releases the temp file (if any); Spooled values must be closed.
type Spooled struct {
	mem    []byte
	file   *os.File
	size   int64
	sha256 godigest.Digest
	sums   map[Hash][]byte
	closed bool
}

// ErrClosed is returned when a Spooled is read after Close. Returning the
// empty payload instead would be exactly the silent truncation this package
// exists to prevent.
var ErrClosed = errors.New("spool: payload already closed")

// FromReader drains r into a spool, enforcing limit. It returns ErrTooLarge
// (wrapped) when r yields more than limit bytes. SHA-256 is always computed;
// extra hashes on request.
func FromReader(r io.Reader, limit int64, extra ...Hash) (*Spooled, error) {
	return fromReader(r, limit, DefaultMemoryThreshold, extra...)
}

func fromReader(r io.Reader, limit int64, memThreshold int64, extra ...Hash) (sp *Spooled, err error) {
	if limit <= 0 {
		return nil, fmt.Errorf("spool: non-positive limit %d", limit)
	}
	hashers := map[Hash]hash.Hash{}
	sha := sha256.New()
	writers := []io.Writer{sha}
	for _, h := range extra {
		if _, ok := hashers[h]; ok {
			continue
		}
		hasher, err := newHasher(h)
		if err != nil {
			return nil, err
		}
		hashers[h] = hasher
		writers = append(writers, hasher)
	}

	s := &Spooled{}
	defer func() {
		if err != nil {
			_ = s.Close()
		}
	}()

	// Read limit+1 so an over-limit input is detected rather than truncated.
	limited := io.LimitReader(r, limit+1)
	tee := io.TeeReader(limited, io.MultiWriter(writers...))

	buf := make([]byte, 32*1024)
	for {
		n, readErr := tee.Read(buf)
		if n > 0 {
			if err := s.append(buf[:n], memThreshold); err != nil {
				return nil, err
			}
			if s.size > limit {
				if readErr != nil && readErr != io.EOF {
					return nil, readErr
				}
				return nil, &tooLargeError{error: fmt.Errorf("spool: %w (limit %d bytes)", ErrTooLarge, limit), sha256: sha}
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}

	s.sha256 = godigest.NewDigest(godigest.SHA256, sha)
	s.sums = make(map[Hash][]byte, len(hashers))
	for name, hasher := range hashers {
		s.sums[name] = hasher.Sum(nil)
	}
	if s.file != nil {
		if _, err := s.file.Seek(0, io.SeekStart); err != nil {
			return nil, err
		}
	}
	return s, nil
}

// tooLargeError keeps the hash of what was read, so that Tee can finish it.
type tooLargeError struct {
	error
	sha256 hash.Hash
}

func (e *tooLargeError) Unwrap() error { return e.error }

// Tee copies all of r to w and spools it; past limit the copy still finishes and ErrTooLarge comes back with a closed Spooled that has only the digest.
func Tee(w io.Writer, r io.Reader, limit int64, extra ...Hash) (*Spooled, error) {
	sp, err := FromReader(io.TeeReader(r, w), limit, extra...)
	var big *tooLargeError
	if !errors.As(err, &big) {
		return sp, err
	}
	if _, copyErr := io.Copy(io.MultiWriter(w, big.sha256), r); copyErr != nil {
		return nil, copyErr
	}
	return &Spooled{sha256: godigest.NewDigest(godigest.SHA256, big.sha256), closed: true}, err
}

// FromBase64 spools the standard-base64 decoding of r. limit bounds the
// DECODED size.
func FromBase64(r io.Reader, limit int64, extra ...Hash) (*Spooled, error) {
	return FromBase64Threshold(r, limit, DefaultMemoryThreshold, extra...)
}

// FromBase64Threshold is FromBase64 keeping at most memThreshold bytes in memory.
func FromBase64Threshold(r io.Reader, limit, memThreshold int64, extra ...Hash) (*Spooled, error) {
	return fromReader(base64.NewDecoder(base64.StdEncoding, r), limit, memThreshold, extra...)
}

// FromBytes wraps an already-materialized payload without copying it, hashing
// the caller's slice in place. It is for small payloads and compatibility
// seams; large content should arrive via FromReader.
//
// The returned Spooled aliases data: mutating data afterwards changes the
// payload while the recorded hashes stay stale. Callers must treat data as
// owned by the spool.
func FromBytes(data []byte, extra ...Hash) (*Spooled, error) {
	sha := sha256.New()
	sha.Write(data)
	s := &Spooled{mem: data, size: int64(len(data))}
	s.sha256 = godigest.NewDigest(godigest.SHA256, sha)
	s.sums = make(map[Hash][]byte, len(extra))
	for _, h := range extra {
		if _, ok := s.sums[h]; ok {
			continue
		}
		hasher, err := newHasher(h)
		if err != nil {
			return nil, err
		}
		hasher.Write(data)
		s.sums[h] = hasher.Sum(nil)
	}
	return s, nil
}

func (s *Spooled) append(p []byte, memThreshold int64) error {
	if s.file == nil && s.size+int64(len(p)) > memThreshold {
		f, err := os.CreateTemp("", "harbor-spool-*")
		if err != nil {
			return err
		}
		// Unlink immediately: the kernel reclaims the blocks when the fd
		// closes, even if core crashes.
		_ = os.Remove(f.Name())
		if _, err := f.Write(s.mem); err != nil {
			_ = f.Close()
			return err
		}
		s.file = f
		s.mem = nil
	}
	if s.file != nil {
		if _, err := s.file.Write(p); err != nil {
			return err
		}
	} else {
		s.mem = append(s.mem, p...)
	}
	s.size += int64(len(p))
	return nil
}

// Size returns the spooled payload size in bytes.
func (s *Spooled) Size() int64 { return s.size }

// Digest returns the payload's OCI sha256 digest.
func (s *Spooled) Digest() godigest.Digest { return s.sha256 }

// Sum returns an extra digest requested at spool time, or nil.
func (s *Spooled) Sum(h Hash) []byte { return s.sums[h] }

// Open returns a fresh reader over the payload. Readers must not be used
// concurrently with each other. The returned closer never closes the
// underlying file; call Close on the Spooled itself when done.
func (s *Spooled) Open() (io.ReadCloser, error) {
	if s.closed {
		return nil, ErrClosed
	}
	if s.file != nil {
		return io.NopCloser(io.NewSectionReader(s.file, 0, s.size)), nil
	}
	return io.NopCloser(bytes.NewReader(s.mem)), nil
}

// ReaderAt returns random access over the payload (zip archives need it).
// Unlike Open it cannot report ErrClosed, so callers must not use the result
// after Close.
func (s *Spooled) ReaderAt() io.ReaderAt {
	if s.file != nil {
		return io.NewSectionReader(s.file, 0, s.size)
	}
	return bytes.NewReader(s.mem)
}

// Bytes materializes the payload in memory. Only for small spools (tests,
// metadata); large content should stream via Open.
func (s *Spooled) Bytes() ([]byte, error) {
	if s.closed {
		return nil, ErrClosed
	}
	if s.file == nil {
		return s.mem, nil
	}
	rc, err := s.Open()
	if err != nil {
		return nil, err
	}
	return io.ReadAll(rc)
}

// Close releases the temp file, if one was created. Close is idempotent;
// reading the payload afterwards returns ErrClosed.
func (s *Spooled) Close() error {
	s.closed = true
	s.mem = nil
	if s.file != nil {
		err := s.file.Close()
		s.file = nil
		return err
	}
	return nil
}
