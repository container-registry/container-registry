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

package bearer

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTokenLifetimeDefaults(t *testing.T) {
	at := func(age time.Duration) string { return time.Now().Add(-age).UTC().Format(time.RFC3339) }
	for name, tc := range map[string]struct {
		answer  string
		fetches int
	}{
		"neither field":                    {`{"token":"t"}`, 1},
		"no issued_at":                     {`{"token":"t","expires_in":300}`, 1},
		"no issued_at, too short to reuse": {`{"token":"t","expires_in":5}`, 3},
		"no expires_in, just issued":       {fmt.Sprintf(`{"token":"t","issued_at":%q}`, at(0)), 1},
		"no expires_in, issued 55s ago":    {fmt.Sprintf(`{"token":"t","issued_at":%q}`, at(55*time.Second)), 3},
		"both fields, still valid":         {fmt.Sprintf(`{"token":"t","expires_in":300,"issued_at":%q}`, at(100*time.Second)), 1},
	} {
		t.Run(name, func(t *testing.T) {
			fetches := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fetches++
				_, _ = w.Write([]byte(tc.answer))
			}))
			defer server.Close()

			a := NewAuthorizer(server.URL, "service", nil, http.DefaultTransport)
			for range 3 {
				req, err := http.NewRequest(http.MethodGet, "http://registry.test/v2/library/nginx/manifests/latest", nil)
				require.NoError(t, err)
				require.NoError(t, a.Modify(req))
				require.Equal(t, "Bearer t", req.Header.Get("Authorization"))
			}
			require.Equal(t, tc.fetches, fetches, "token requests for three registry requests")
		})
	}
}

// a registry that serves anonymous pulls may answer with an empty token
func TestAnswerWithoutTokenIsNotReused(t *testing.T) {
	now := time.Now().UTC().Format(time.RFC3339)
	for name, answer := range map[string]string{
		"no field":                    `{}`,
		"empty strings":               `{"token":"","access_token":""}`,
		"empty string and a lifetime": fmt.Sprintf(`{"token":"","expires_in":300,"issued_at":%q}`, now),
	} {
		t.Run(name, func(t *testing.T) {
			fetches := 0
			tokens := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				fetches++
				_, _ = w.Write([]byte(answer))
			}))
			defer tokens.Close()
			registry := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if len(r.Header.Values("Authorization")) > 0 {
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer registry.Close()

			a := NewAuthorizer(tokens.URL, "service", nil, http.DefaultTransport)
			for range 3 {
				req, err := http.NewRequest(http.MethodGet, registry.URL+"/v2/library/nginx/manifests/latest", nil)
				require.NoError(t, err)
				require.NoError(t, a.Modify(req))
				resp, err := http.DefaultClient.Do(req)
				require.NoError(t, err)
				require.NoError(t, resp.Body.Close())
				require.Equal(t, http.StatusOK, resp.StatusCode, "the request goes out without credentials")
			}
			t.Logf("token requests for three successful registry requests: %d", fetches)
			require.Equal(t, 3, fetches, "an answer without a token must not be cached")
		})
	}
}
