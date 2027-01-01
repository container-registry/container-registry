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

package registry

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPullBlobRangeSize(t *testing.T) {
	const part = "456789"
	cases := []struct {
		name         string
		contentRange string
		chunked      bool // the upstream sends no Content-Length
		wantErr      bool
	}{
		{name: "both headers", contentRange: "bytes 4-9/10"},
		{name: "no Content-Length", contentRange: "bytes 4-9/10", chunked: true},
		{name: "no Content-Length, unknown blob size", contentRange: "bytes 4-9/*", chunked: true},
		{name: "no Content-Length, unit in capitals", contentRange: "Bytes 4-9/10", chunked: true},
		{name: "no Content-Range", wantErr: true},
		{name: "neither header", chunked: true, wantErr: true},
		{name: "headers disagree", contentRange: "bytes 4-8/10", wantErr: true},
		{name: "no part named", contentRange: "bytes */10", chunked: true, wantErr: true},
		{name: "end before start", contentRange: "bytes 9-4/10", chunked: true, wantErr: true},
		{name: "end past the blob", contentRange: "bytes 4-9/9", chunked: true, wantErr: true},
		{name: "number too large", contentRange: "bytes 0-9223372036854775807/*", chunked: true, wantErr: true},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if tt.contentRange != "" {
					w.Header().Set("Content-Range", tt.contentRange)
				}
				w.WriteHeader(http.StatusPartialContent)
				if tt.chunked {
					w.(http.Flusher).Flush()
				}
				_, _ = io.WriteString(w, part)
			}))
			defer upstream.Close()

			size, contentRange, body, err := NewClient(upstream.URL, "", "", true).PullBlobRange("repo", "sha256:abc", "bytes=4-")
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			defer body.Close()
			require.EqualValues(t, len(part), size)
			require.Equal(t, tt.contentRange, contentRange)
			got, err := io.ReadAll(body)
			require.NoError(t, err)
			require.Equal(t, part, string(got))
		})
	}
}
