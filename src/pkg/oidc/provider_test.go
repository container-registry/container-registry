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

package oidc

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cfgModels "github.com/goharbor/harbor/src/lib/config/models"
)

// discoveryServer serves a discovery document while healthy is true and answers 503 otherwise.  Each request
// first runs onRequest, if set.
type discoveryServer struct {
	*httptest.Server
	healthy   atomic.Bool
	requests  atomic.Int32
	onRequest func()
}

func newDiscoveryServer(t *testing.T) *discoveryServer {
	t.Helper()
	d := &discoveryServer{}
	d.healthy.Store(true)
	d.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		d.requests.Add(1)
		if d.onRequest != nil {
			d.onRequest()
		}
		if !d.healthy.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"issuer":%q,"authorization_endpoint":"%[1]s/auth","token_endpoint":"%[1]s/token","jwks_uri":"%[1]s/keys"}`, d.URL)
	}))
	t.Cleanup(d.Close)
	return d
}

// settingReads counts the reads of the OIDC settings, each request reads them once before it discovers
var settingReads atomic.Int32

func setupProvider(t *testing.T, endpoint *atomic.Value) *providerHelper {
	t.Helper()
	oldSetting, oldRecheck := oidcSettingFn, providerRecheck
	settingReads.Store(0)
	oidcSettingFn = func(context.Context) (*cfgModels.OIDCSetting, error) {
		settingReads.Add(1)
		return &cfgModels.OIDCSetting{Endpoint: endpoint.Load().(string), VerifyCert: true}, nil
	}
	t.Cleanup(func() { oidcSettingFn, providerRecheck = oldSetting, oldRecheck })
	return &providerHelper{}
}

func TestProviderKeepsCachedDocumentWhenDiscoveryFails(t *testing.T) {
	d := newDiscoveryServer(t)
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)
	first, err := p.get(context.Background())
	require.NoError(t, err)

	providerRecheck = 0
	d.healthy.Store(false)
	got, err := p.get(context.Background())
	require.NoError(t, err)
	assert.Same(t, first, got)
	assert.Equal(t, int32(2), d.requests.Load())
}

func TestProviderFailsWhenChangedEndpointCannotBeDiscovered(t *testing.T) {
	d := newDiscoveryServer(t)
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)
	_, err := p.get(context.Background())
	require.NoError(t, err)

	providerRecheck = 0
	down := newDiscoveryServer(t)
	down.healthy.Store(false)
	endpoint.Store(down.URL)
	_, err = p.get(context.Background())
	assert.Error(t, err, "a provider for the previous endpoint must not be used")
}

func TestProviderServesCachedDocumentDuringSlowRediscovery(t *testing.T) {
	d := newDiscoveryServer(t)
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)
	first, err := p.get(context.Background())
	require.NoError(t, err)

	providerRecheck = 0
	started, release := make(chan struct{}), make(chan struct{})
	d.onRequest = func() {
		close(started)
		<-release
	}
	done := make(chan error)
	go func() {
		_, err := p.get(context.Background())
		done <- err
	}()
	<-started
	got, err := p.get(context.Background())
	require.NoError(t, err)
	assert.Same(t, first, got, "other requests must not wait for the rediscovery")
	close(release)
	require.NoError(t, <-done)
	assert.Equal(t, int32(2), d.requests.Load(), "only one request rediscovers")
}

func TestProviderDiscoveryIsBounded(t *testing.T) {
	d := newDiscoveryServer(t)
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	d.onRequest = func() { <-release }
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)
	old := oidcClientTimeout
	oidcClientTimeout = 50 * time.Millisecond
	t.Cleanup(func() { oidcClientTimeout = old })

	start := time.Now()
	_, err := p.get(context.Background())
	assert.Error(t, err)
	assert.Less(t, time.Since(start), 5*time.Second)
}

func TestProviderWaitsForRediscoveryAfterSettingsChange(t *testing.T) {
	d := newDiscoveryServer(t)
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)
	first, err := p.get(context.Background())
	require.NoError(t, err)

	providerRecheck = 0
	moved := newDiscoveryServer(t)
	started, release := make(chan struct{}), make(chan struct{})
	var once, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	moved.onRequest = func() {
		once.Do(func() { close(started) })
		<-release
	}
	endpoint.Store(moved.URL)
	results := make(chan *gooidc.Provider, 2)
	get := func() {
		got, err := p.get(context.Background())
		assert.NoError(t, err)
		results <- got
	}
	go get()
	<-started
	go get()
	select {
	case got := <-results:
		t.Fatalf("a request got a provider while the changed endpoint was being discovered, the old one: %v", got == first)
	case <-time.After(50 * time.Millisecond):
	}
	unblock()
	for range 2 {
		assert.NotSame(t, first, <-results, "a provider for the previous endpoint must not be used")
	}
}

func TestProviderSharesColdStartDiscovery(t *testing.T) {
	d := newDiscoveryServer(t)
	started, release := make(chan struct{}), make(chan struct{})
	var once, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	d.onRequest = func() {
		once.Do(func() { close(started) })
		<-release
	}
	d.healthy.Store(false)
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)

	const n = 5
	errs := make(chan error, n)
	go func() { _, err := p.get(context.Background()); errs <- err }()
	<-started
	for range n - 1 {
		go func() { _, err := p.get(context.Background()); errs <- err }()
	}
	// each waiter reads the settings right before it joins the discovery in flight, which does not end before
	// unblock
	require.Eventually(t, func() bool { return settingReads.Load() == n }, 5*time.Second, time.Millisecond)
	time.Sleep(10 * time.Millisecond)
	unblock()
	for range n {
		assert.Error(t, <-errs)
	}
	assert.Equal(t, int32(1), d.requests.Load(), "requests without a cached provider must share one discovery")
}

func TestProviderWaiterReturnsWhenRequestCanceled(t *testing.T) {
	d := newDiscoveryServer(t)
	release := make(chan struct{})
	var releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	d.onRequest = func() { <-release }
	var endpoint atomic.Value
	endpoint.Store(d.URL)
	p := setupProvider(t, &endpoint)

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := p.get(ctx)
	assert.ErrorIs(t, err, context.DeadlineExceeded)
	// the discovery outlives the canceled request, let it finish before the cleanups restore the settings
	unblock()
	key := discoveryKey(&cfgModels.OIDCSetting{Endpoint: d.URL, VerifyCert: true})
	_, _, _ = p.discovery.Do(key, func() (any, error) { return nil, nil })
}

func TestProviderSettingsChangeDuringDiscoveryGetsOwnProvider(t *testing.T) {
	first := newDiscoveryServer(t)
	started, release := make(chan struct{}), make(chan struct{})
	var once, releaseOnce sync.Once
	unblock := func() { releaseOnce.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	first.onRequest = func() {
		once.Do(func() { close(started) })
		<-release
	}
	second := newDiscoveryServer(t)
	var endpoint atomic.Value
	endpoint.Store(first.URL)
	p := setupProvider(t, &endpoint)

	firstDone := make(chan *gooidc.Provider, 1)
	go func() {
		got, err := p.get(context.Background())
		assert.NoError(t, err)
		firstDone <- got
	}()
	<-started
	endpoint.Store(second.URL)
	got, err := p.get(context.Background())
	require.NoError(t, err)
	assert.Equal(t, second.URL+"/token", got.Endpoint().TokenURL, "a request must get the provider of its own settings")
	unblock()
	assert.Equal(t, first.URL+"/token", (<-firstDone).Endpoint().TokenURL)
	cur, err := p.get(context.Background())
	require.NoError(t, err)
	assert.Equal(t, second.URL+"/token", cur.Endpoint().TokenURL, "the late discovery of the old settings must not replace the current provider")
}
