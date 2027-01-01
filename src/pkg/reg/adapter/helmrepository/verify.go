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
	"errors"
	"fmt"
	"io"

	"github.com/opencontainers/go-digest"
)

// verifiedBody hands on exactly size bytes and checks their digest before the last piece leaves.
// A caller that stops at the size, as io.CopyN does, never reads an EOF, so the check cannot wait for one.
type verifiedBody struct {
	io.ReadCloser
	left     int64
	verifier digest.Verifier
	what     string
	err      error
	done     bool
}

func (b *verifiedBody) Read(p []byte) (int, error) {
	if b.err != nil {
		return 0, b.err
	}
	if b.done {
		return 0, io.EOF
	}
	if b.left > 0 {
		p = p[:min(int64(len(p)), b.left)]
		if len(p) == 0 {
			return 0, nil
		}
		n, err := b.ReadCloser.Read(p)
		_, _ = b.verifier.Write(p[:n])
		b.left -= int64(n)
		switch {
		case b.left > 0 && errors.Is(err, io.EOF):
			return 0, b.fail(fmt.Errorf("%s has fewer bytes than its manifest says", b.what))
		case err != nil && !errors.Is(err, io.EOF):
			return 0, b.fail(err)
		case b.left > 0:
			return n, nil
		}
		if !b.verifier.Verified() {
			return 0, b.fail(fmt.Errorf("the content of %s changed", b.what))
		}
		b.done = true
		return n, nil
	}
	// nothing to read: an empty blob still has a digest
	if !b.verifier.Verified() {
		return 0, b.fail(fmt.Errorf("the content of %s changed", b.what))
	}
	b.done = true
	return 0, io.EOF
}

func (b *verifiedBody) fail(err error) error {
	b.err = err
	return err
}
