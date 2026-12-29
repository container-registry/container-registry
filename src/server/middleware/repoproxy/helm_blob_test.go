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
	"strconv"
	"sync/atomic"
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
// Whether the reader sees an EOF depends on the upstream too, so both sides vary.
func TestHelmBlobIsCheckedBeforeTheLastPiece(t *testing.T) {
	if libCache.Default() == nil {
		require.NoError(t, libCache.Initialize(libCache.Memory, ""))
	}
	good := helmChart(t)
	sum := sha256.Sum256(good)
	dgst := "sha256:" + hex.EncodeToString(sum[:])
	bad := bytes.Clone(good)
	bad[len(bad)-1] ^= 1 // the same length, other bytes

	type side struct {
		http2   bool
		chunked bool // no Content-Length
	}
	upstreams := map[string]side{
		"upstream HTTP/1 with length": {}, "upstream HTTP/1 chunked": {chunked: true},
		"upstream TLS offering HTTP/2, with length": {http2: true}, "upstream TLS offering HTTP/2, without length": {http2: true, chunked: true},
	}
	clients := map[string]side{"client HTTP/2": {http2: true}, "client chunked HTTP/1": {chunked: true}}
	id := int64(7)
	for uname, up := range upstreams {
		id++
		t.Run(uname, func(t *testing.T) {
			served := good
			var proto atomic.Int64
			upstream := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/index.yaml":
					fmt.Fprintf(w, "apiVersion: v1\nentries:\n  demo:\n  - version: 1.2.3\n    digest: %q\n    urls: [demo.tgz]\n", hex.EncodeToString(sum[:]))
				case "/demo.tgz":
					proto.Store(int64(r.ProtoMajor))
					if !up.chunked {
						w.Header().Set(contentLength, strconv.Itoa(len(served)))
					}
					_, _ = w.Write(served[:len(served)/2])
					w.(http.Flusher).Flush() // without a length, the answer is framed in pieces
					_, _ = w.Write(served[len(served)/2:])
				default:
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			upstream.EnableHTTP2 = up.http2
			if up.http2 {
				upstream.StartTLS()
			} else {
				upstream.Start()
			}
			defer upstream.Close()
			factory, err := adp.GetFactory(model.RegistryTypeHelmRepository)
			require.NoError(t, err)
			created, err := factory.Create(&model.Registry{ID: id, Type: model.RegistryTypeHelmRepository, URL: upstream.URL, Insecure: up.http2})
			require.NoError(t, err)
			a, ok := created.(adp.ArtifactRegistry)
			require.True(t, ok)
			_, _, err = a.PullManifest("demo", "1.2.3")
			require.NoError(t, err)

			for cname, mode := range clients {
				t.Run(cname, func(t *testing.T) {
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
						proto.Store(0)
						resp, err := harbor.Client().Get(harbor.URL)
						if err != nil {
							return nil, err
						}
						defer resp.Body.Close()
						assert.Equal(t, 2 == resp.ProtoMajor, mode.http2)
						got, err := io.ReadAll(resp.Body)
						// the endpoint transport has no HTTP/2 (it sets its own TLS config), so even a server that offers it is read over HTTP/1
						assert.EqualValues(t, 1, proto.Load(), "the protocol of the upstream")
						return got, err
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
		})
	}
}
