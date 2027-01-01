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

package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func countingServer(t *testing.T, hits *int, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*hits++
		if handler != nil {
			handler(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestEndpointTransportTrustsOnlyTheEndpoint(t *testing.T) {
	var endpointHits, otherHits int
	other := countingServer(t, &otherHits, nil)
	endpoint := countingServer(t, &endpointHits, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/redirect" {
			http.Redirect(w, r, other.URL, http.StatusFound)
		}
	})
	tr, err := NewEndpointTransport(endpoint.URL + "/charts")
	require.NoError(t, err)
	client := &http.Client{Transport: tr}

	resp, err := client.Get(endpoint.URL)
	require.NoError(t, err)
	resp.Body.Close()
	for _, target := range []string{other.URL, endpoint.URL + "/redirect"} {
		_, err = client.Get(target) //nolint:bodyclose // there is no response
		assert.ErrorContains(t, err, "are blocked", target)
	}
	assert.Equal(t, 2, endpointHits)
	assert.Zero(t, otherHits)

	again, err := NewEndpointTransport(endpoint.URL)
	require.NoError(t, err)
	assert.Same(t, tr, again)
	insecure, err := NewEndpointTransport(endpoint.URL, WithInsecure(true))
	require.NoError(t, err)
	assert.NotSame(t, tr, insecure)
}

type fixedResolver map[string]string

func (r fixedResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	return []netip.Addr{netip.MustParseAddr(r[host])}, nil
}

func TestEndpointTransportChecksTargetsBehindAnEgressProxy(t *testing.T) {
	var proxied []string
	var hits int
	proxy := countingServer(t, &hits, func(_ http.ResponseWriter, r *http.Request) { proxied = append(proxied, r.URL.Host) })
	proxyURL, err := url.Parse(proxy.URL)
	require.NoError(t, err)
	tr := newDefaultTransport()
	tr.Proxy = func(req *http.Request) (*url.URL, error) {
		if req.URL.Host == proxyURL.Host { // as NO_PROXY does
			return nil, nil //nolint:nilnil // no proxy
		}
		return proxyURL, nil
	}
	guarded := guardEndpointTransport(tr, "charts.internal:80", fixedResolver{"public.test": "104.16.0.1", "private.test": "10.0.0.1"})
	client := &http.Client{Transport: guarded}

	for target, want := range map[string]string{
		"http://charts.internal/index.yaml": "",
		"http://public.test/a.tgz":          "",
		"http://private.test/a.tgz":         "are blocked",
		"http://169.254.169.254/latest":     "are blocked",
	} {
		resp, err := client.Get(target)
		if want != "" {
			assert.ErrorContains(t, err, want, target)
			continue
		}
		require.NoError(t, err, target)
		resp.Body.Close()
	}
	assert.ElementsMatch(t, []string{"charts.internal", "104.16.0.1"}, proxied, "the proxy gets the checked address, not the name")
	_, err = client.Get(proxy.URL) //nolint:bodyclose // there is no response
	assert.ErrorContains(t, err, "are blocked", "the proxy itself is no target")
}

func TestPinnedHostsAreBounded(t *testing.T) {
	pinned := &pinnedProxyTransport{base: newDefaultTransport()}
	for i := range 3 * maxPinnedHosts {
		pinned.tlsTransport(fmt.Sprintf("%d.example.com", i))
	}
	kept := 0
	pinned.tlsTransports.Range(func(any, any) bool { kept++; return true })
	assert.LessOrEqual(t, kept, maxPinnedHosts)
	assert.Same(t, pinned.tlsTransport("599.example.com"), pinned.tlsTransport("599.example.com"))
}

func TestNewEndpointTransportRefusesOtherURLs(t *testing.T) {
	for _, endpoint := range []string{"", "charts.example.com", "ftp://charts.example.com", "https://"} {
		_, err := NewEndpointTransport(endpoint)
		assert.Error(t, err, endpoint)
	}
}
