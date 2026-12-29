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

package repoproxy

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	libCache "github.com/goharbor/harbor/src/lib/cache"
	adp "github.com/goharbor/harbor/src/pkg/reg/adapter"
	_ "github.com/goharbor/harbor/src/pkg/reg/adapter/helmrepository"
	"github.com/goharbor/harbor/src/pkg/reg/model"
)

// chunkedWriter hides the length of the answer, as a proxy in front of Harbor may.
type chunkedWriter struct{ http.ResponseWriter }

func (w chunkedWriter) Write(p []byte) (int, error) {
	if w.Header().Get("Transfer-Encoding") == "" {
		w.Header().Set("Transfer-Encoding", "chunked")
		w.Header().Del(contentLength)
	}
	return w.ResponseWriter.Write(p)
}

func helmChart(t *testing.T) []byte {
	t.Helper()
	noise := make([]byte, 600<<10)
	_, err := rand.Read(noise)
	require.NoError(t, err)
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, f := range []struct {
		name string
		data []byte
	}{{"demo/Chart.yaml", []byte("apiVersion: v2\nname: demo\nversion: 1.2.3\n")}, {"demo/noise.bin", noise}} {
		require.NoError(t, tw.WriteHeader(&tar.Header{Name: f.name, Size: int64(len(f.data)), Mode: 0o644, Typeflag: tar.TypeReg}))
		_, err := tw.Write(f.data)
		require.NoError(t, err)
	}
	require.NoError(t, tw.Close())
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// TestHelmBlobIsCheckedBeforeTheLastPiece serves a chart through serveBlob, which stops at the stated size.
func TestHelmBlobIsCheckedBeforeTheLastPiece(t *testing.T) {
	if libCache.Default() == nil {
		require.NoError(t, libCache.Initialize(libCache.Memory, ""))
	}
	good := helmChart(t)
	sum := sha256.Sum256(good)
	dgst := "sha256:" + hex.EncodeToString(sum[:])
	bad := bytes.Clone(good)
	bad[len(bad)-1] ^= 1 // the same length, other bytes

	served := good
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/index.yaml":
			fmt.Fprintf(w, "apiVersion: v1\nentries:\n  demo:\n  - version: 1.2.3\n    digest: %q\n    urls: [demo.tgz]\n", hex.EncodeToString(sum[:]))
		case "/demo.tgz":
			_, _ = w.Write(served)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer upstream.Close()
	factory, err := adp.GetFactory(model.RegistryTypeHelmRepository)
	require.NoError(t, err)
	created, err := factory.Create(&model.Registry{ID: 7, Type: model.RegistryTypeHelmRepository, URL: upstream.URL})
	require.NoError(t, err)
	a, ok := created.(adp.ArtifactRegistry)
	require.True(t, ok)
	_, _, err = a.PullManifest("demo", "1.2.3")
	require.NoError(t, err)

	for name, mode := range map[string]struct {
		http2   bool
		chunked bool
	}{"HTTP/2": {http2: true}, "HTTP/2 without length": {http2: true, chunked: true}, "chunked HTTP/1": {chunked: true}, "HTTP/1 with length": {}} {
		t.Run(name, func(t *testing.T) {
			harbor := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				size, body, err := a.PullBlob("demo", dgst)
				if err != nil {
					w.WriteHeader(http.StatusBadGateway)
					return
				}
				defer body.Close()
				if mode.chunked {
					w = chunkedWriter{w}
				}
				_ = serveBlob(w, body, size, dgst)
			}))
			harbor.EnableHTTP2 = mode.http2
			if mode.http2 {
				harbor.StartTLS()
			} else {
				harbor.Start()
			}
			defer harbor.Close()
			fetch := func() ([]byte, error) {
				resp, err := harbor.Client().Get(harbor.URL)
				if err != nil {
					return nil, err
				}
				defer resp.Body.Close()
				assert.Equal(t, 2 == resp.ProtoMajor, mode.http2)
				return io.ReadAll(resp.Body)
			}

			served = good
			got, err := fetch()
			require.NoError(t, err)
			assert.Equal(t, digest.FromBytes(good), digest.FromBytes(got), "right bytes pass whole")

			served = bad
			got, err = fetch()
			assert.Less(t, len(got), len(good), "the last piece of wrong bytes never leaves")
			assert.NotEqual(t, digest.FromBytes(bad), digest.FromBytes(got))
			if !mode.chunked { // a chunked answer ends cleanly at the cut, only its length shows it
				assert.Error(t, err, "the client sees a cut transfer")
			}
		})
	}
}
