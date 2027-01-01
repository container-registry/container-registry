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
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/errors"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestUpstreamRedirected(t *testing.T) {
	cases := []struct {
		name, from, to string
		redirected     bool
	}{
		{"same host", "https://registry.example", "https://registry.example", false},
		{"other letter case", "https://Registry.Example", "https://registry.example", false},
		{"default port of https added", "https://registry.example", "https://registry.example:443", false},
		{"default port of https left out", "https://registry.example:443", "https://registry.example", false},
		{"default port of http added", "http://registry.example", "http://registry.example:80", false},
		{"http to https", "http://registry.example", "https://registry.example", false},
		{"http to https with ports", "http://registry.example:80", "https://registry.example:443", false},
		{"IPv6 with default port", "https://[2001:DB8::1]", "https://[2001:db8::1]:443", false},
		{"other host", "https://registry.example", "https://storage.example", true},
		{"other port", "https://registry.example", "https://registry.example:8443", true},
		{"default port of the other scheme", "https://registry.example", "https://registry.example:80", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := &client{client: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
				resp := &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{}, Body: http.NoBody, Request: req}
				if req.URL.Path == "/v2/repo/blobs/sha256:abc" {
					resp.StatusCode = http.StatusTemporaryRedirect
					resp.Header.Set("Location", tc.to+"/signed")
				}
				return resp, nil
			})}}
			req, err := http.NewRequest(http.MethodGet, tc.from+"/v2/repo/blobs/sha256:abc", nil)
			require.NoError(t, err)

			_, err = c.do(req) //nolint:bodyclose // an error comes without a response
			var answer *errors.Error
			require.ErrorAs(t, err, &answer)
			require.Equal(t, errors.ForbiddenCode, answer.Code)
			require.Equal(t, tc.redirected, answer.UpstreamRedirected)
		})
	}
}
