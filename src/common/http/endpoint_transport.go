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
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"sync"
	"syscall"
)

type endpointTransportKey struct {
	address  string
	insecure bool
	ca       string
}

var endpointTransports sync.Map

// NewEndpointTransport returns the transport for a registry endpoint whose
// content names further hosts, as an index of download addresses does. The
// endpoint's own host and port may be private; every other host, redirects
// included, must have a public address.
func NewEndpointTransport(endpoint string, opts ...TransportOption) (http.RoundTripper, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	if u.Hostname() == "" || u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("endpoint %q must be an http or https URL", u.Redacted())
	}
	cfg := &TransportConfig{}
	for _, opt := range opts {
		opt(cfg)
	}
	key := endpointTransportKey{address: canonicalAddr(u), insecure: cfg.Insecure, ca: cfg.CACertificate}
	if cached, ok := endpointTransports.Load(key); ok {
		return cached.(http.RoundTripper), nil
	}
	tr := newDefaultTransport()
	if cfg.CACertificate != "" {
		WithCustomCACert(cfg.CACertificate)(tr)
	} else {
		WithInsecureSkipVerify(cfg.Insecure)(tr)
	}
	cached, _ := endpointTransports.LoadOrStore(key, guardEndpointTransport(tr, key.address, net.DefaultResolver))
	return cached.(http.RoundTripper), nil
}

// PublicTransport is for hosts that a client names: each needs a public address.
var PublicTransport = sync.OnceValue(func() http.RoundTripper {
	return guardEndpointTransport(newDefaultTransport(), "", net.DefaultResolver)
})

// endpointTransport pins the address of every host but the endpoint, so that an
// egress proxy cannot resolve a checked name again to another address.
type endpointTransport struct {
	endpoint string
	pinned   *pinnedProxyTransport
}

func (t *endpointTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if strings.EqualFold(canonicalAddr(req.URL), t.endpoint) {
		return t.pinned.base.RoundTrip(req)
	}
	return t.pinned.RoundTrip(req)
}

func guardEndpointTransport(tr *http.Transport, endpoint string, resolver NetworkResolver) http.RoundTripper {
	policy := egressPolicy{level: egressPublicOnly}
	upstreamProxy := tr.Proxy
	var egressProxies sync.Map // addresses tr.Proxy chose

	direct := tr.DialContext
	public := newGuardedDialer()
	// runs on each resolved address, so DNS rebinding cannot pass it
	public.Control = func(_, address string, _ syscall.RawConn) error {
		ip, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		return policy.checkAddress(ip.Addr())
	}
	tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		_, isProxy := egressProxies.Load(address)
		if isProxy || strings.EqualFold(address, endpoint) {
			return direct(ctx, network, address)
		}
		return public.DialContext(ctx, network, address)
	}

	tr.Proxy = func(req *http.Request) (*url.URL, error) {
		proxyURL, err := upstreamProxy(req)
		if err != nil {
			return nil, err
		}
		target := canonicalAddr(req.URL)
		_, isProxy := egressProxies.Load(target)
		// The dial check does not see a target behind an egress proxy, and lets the proxy's own address pass.
		if (proxyURL != nil || isProxy) && !strings.EqualFold(target, endpoint) {
			if err := validateNetworkTarget(req.Context(), resolver, policy, req.URL.Hostname()); err != nil {
				return nil, err
			}
		}
		if proxyURL != nil {
			egressProxies.Store(canonicalAddr(proxyURL), true)
		}
		return proxyURL, nil
	}
	return &endpointTransport{endpoint: endpoint, pinned: &pinnedProxyTransport{
		base: tr, upstreamProxy: upstreamProxy, resolver: resolver, policy: func() egressPolicy { return policy },
	}}
}
