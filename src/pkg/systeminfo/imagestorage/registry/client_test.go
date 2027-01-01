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
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClientStorage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/api/registry/storage", r.URL.Path)
		require.Equal(t, http.MethodGet, r.Method)
		require.Equal(t, "Harbor-Secret s3cret", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"driver":"filesystem","supported":true,"path":"/storage","total":100,"free":40,"used":60,"measured_at":"2026-09-08T12:00:00Z"}`))
	}))
	defer server.Close()

	info, err := NewClient(server.URL, "s3cret").Storage(context.Background())
	require.NoError(t, err)
	require.Equal(t, "filesystem", info.Driver)
	require.True(t, info.Supported)
	require.Equal(t, "/storage", info.Path)
	require.Equal(t, uint64(100), info.Total)
	require.Equal(t, uint64(40), info.Free)
	require.Equal(t, uint64(60), info.Used)
	require.Equal(t, 2026, info.MeasuredAt.Year())
}

func TestClientStorageErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.RawQuery {
		case "bad":
			_, _ = w.Write([]byte("{not json"))
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("boom"))
		}
	}))
	defer server.Close()

	_, err := NewClient(server.URL, "").Storage(context.Background())
	require.ErrorContains(t, err, "boom")

	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{not json"))
	}))
	defer bad.Close()
	_, err = NewClient(bad.URL, "").Storage(context.Background())
	require.Error(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = NewClient(server.URL, "").Storage(ctx)
	require.Error(t, err)

	closed := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closed.Close()
	_, err = NewClient(closed.URL, "").Storage(context.Background())
	require.Error(t, err)
}
