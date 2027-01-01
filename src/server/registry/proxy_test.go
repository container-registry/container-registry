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
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func direct(req *http.Request) {
	req.Header.Add("test-key", "test-value")
}

func resetProxyAuthState() {
	detectedAuthType = atomic.Value{}
	tokenCache.mu.Lock()
	tokenCache.data = make(map[string]*cachedToken)
	tokenCache.mu.Unlock()
}

func resetTokenCache() {
	tokenCache.mu.Lock()
	tokenCache.data = make(map[string]*cachedToken)
	tokenCache.mu.Unlock()
}

func TestAuthDirectorBasicAuth(t *testing.T) {
	// Mock registry that responds with Basic Www-Authenticate
	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Www-Authenticate", `Basic realm="Registry Realm"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	// Reset probe state for each test
	resetProxyAuthState()

	// Override probe client to use the test server
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	// Override registry URL via env (probe uses config.RegistryURL which reads env)
	t.Setenv("REGISTRY_URL", registryServer.URL)
	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "testuser")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "testpassword")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	d := authDirector(direct)
	d(req)
	assert.Equal(t, "test-value", req.Header.Get("test-key"))
	user, pass, ok := req.BasicAuth()
	assert.True(t, ok)
	assert.Equal(t, "testuser", user)
	assert.Equal(t, "testpassword", pass)
}

func TestAuthDirectorBearerToken(t *testing.T) {
	// Mock token service
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("service") != "harbor-registry" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		user, pass, ok := r.BasicAuth()
		if !ok || user != "testuser" || pass != "testpassword" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": "test.jwt.token"})
	}))
	defer tokenServer.Close()

	// Mock registry that responds with Bearer Www-Authenticate
	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Www-Authenticate", `Bearer realm="http://example.com/service/token",service="harbor-registry"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	resetProxyAuthState()
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string {
		return tokenServer.URL
	}
	defer func() { getTokenServiceURL = originalTokenURL }()

	t.Setenv("REGISTRY_URL", registryServer.URL)
	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "testuser")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "testpassword")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	d := authDirector(direct)
	d(req)

	// Should have Bearer token, no basic auth
	_, _, hasBasicAuth := req.BasicAuth()
	assert.False(t, hasBasicAuth, "should not have basic auth when using bearer token")
	assert.Equal(t, "Bearer test.jwt.token", req.Header.Get("Authorization"))
}

func TestAuthDirectorPreservesIncomingBearerToken(t *testing.T) {
	resetProxyAuthState()
	detectedAuthType.Store("token")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	req.Header.Set("Authorization", "Bearer user.provided.token")
	d := authDirector(direct)
	d(req)
	assert.Equal(t, "Bearer user.provided.token", req.Header.Get("Authorization"))
}

func TestAuthDirectorExchangesClientBasicAuth(t *testing.T) {
	resetProxyAuthState()
	detectedAuthType.Store("token")

	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !assert.True(t, ok, "should receive basic auth") {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		assert.Equal(t, "clientuser", user)
		assert.Equal(t, "clientpass", pass)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": "exchanged.jwt"})
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	req.SetBasicAuth("clientuser", "clientpass")
	d := authDirector(direct)
	d(req)
	assert.Equal(t, "Bearer exchanged.jwt", req.Header.Get("Authorization"))
}

func TestAuthDirectorFailClosedOnExchangeFailure(t *testing.T) {
	resetProxyAuthState()
	detectedAuthType.Store("token")

	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "shareduser")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "sharedpass")

	// A cached shared token and shared Basic credentials must not be used as a
	// fallback when the client's own Basic credentials fail to exchange.
	scope := "repository:test/repo:pull"
	tokenCache.mu.Lock()
	tokenCache.data[scope] = &cachedToken{
		token:   "shared.cached.token",
		expires: time.Now().Add(time.Hour),
	}
	tokenCache.mu.Unlock()

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	req.SetBasicAuth("clientuser", "clientpass")
	d := authDirector(direct)
	d(req)

	assert.Empty(t, req.Header.Get("Authorization"), "failed exchange must not fall back to any credentials")
	authErr, ok := req.Context().Value(proxyAuthErrorContextKey{}).(*proxyAuthError)
	require.True(t, ok, "director should record the authentication error")
	assert.Equal(t, http.StatusBadGateway, authErr.status)
}

func TestAuthDirectorFailsClosedOnUnsupportedScheme(t *testing.T) {
	resetProxyAuthState()
	detectedAuthType.Store("token")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	req.Header.Set("Authorization", "Digest username=client")
	authDirector(direct)(req)

	assert.Empty(t, req.Header.Get("Authorization"))
	authErr, ok := req.Context().Value(proxyAuthErrorContextKey{}).(*proxyAuthError)
	require.True(t, ok)
	assert.Equal(t, http.StatusUnauthorized, authErr.status)
}

func TestProxyFailClosedOnTokenExchangeFailure(t *testing.T) {
	for _, tc := range []struct {
		name        string
		tokenStatus int
		wantStatus  int
	}{
		{name: "token service rejects credentials", tokenStatus: http.StatusUnauthorized, wantStatus: http.StatusUnauthorized},
		{name: "token service fails", tokenStatus: http.StatusInternalServerError, wantStatus: http.StatusBadGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetProxyAuthState()
			detectedAuthType.Store("token")

			var registryHits atomic.Int32
			registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				registryHits.Add(1)
				w.WriteHeader(http.StatusOK)
			}))
			defer registryServer.Close()

			tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.tokenStatus)
			}))
			defer tokenServer.Close()

			originalTokenURL := getTokenServiceURL
			getTokenServiceURL = func() string { return tokenServer.URL }
			defer func() { getTokenServiceURL = originalTokenURL }()

			t.Setenv("REGISTRY_URL", registryServer.URL)
			t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "shareduser")
			t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "sharedpass")

			tokenCache.mu.Lock()
			tokenCache.data["repository:test/repo:pull"] = &cachedToken{
				token:   "shared.cached.token",
				expires: time.Now().Add(time.Hour),
			}
			tokenCache.mu.Unlock()

			handler := newProxyForURL(registryServer.URL)
			req := httptest.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
			req.SetBasicAuth("clientuser", "clientpass")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)

			assert.Equal(t, tc.wantStatus, rec.Code)
			assert.NotEmpty(t, rec.Body.String())
			assert.Equal(t, int32(0), registryHits.Load(), "upstream registry must not be reached")
		})
	}
}

func TestAuthenticateRequestNoClientAuthFallsBackToSharedBasic(t *testing.T) {
	resetProxyAuthState()
	detectedAuthType.Store("token")

	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "shareduser")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "sharedpass")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	require.NoError(t, authenticateRequest(req))
	user, pass, ok := req.BasicAuth()
	require.True(t, ok)
	assert.Equal(t, "shareduser", user)
	assert.Equal(t, "sharedpass", pass)
}

func TestAuthDirectorProbeFailureDefaultsToBasic(t *testing.T) {
	resetProxyAuthState()

	// Registry URL that will fail to connect
	t.Setenv("REGISTRY_URL", "http://127.0.0.1:1")
	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "fallbackuser")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "fallbackpass")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	d := authDirector(direct)
	d(req)

	// Should fall back to basic auth when probe fails
	user, pass, ok := req.BasicAuth()
	assert.True(t, ok)
	assert.Equal(t, "fallbackuser", user)
	assert.Equal(t, "fallbackpass", pass)
	assert.Nil(t, detectedAuthType.Load(), "failed probe must not be cached")
}

func TestAuthDirectorCachesProbeResult(t *testing.T) {
	probeCount := 0

	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probeCount++
		w.Header().Set("Www-Authenticate", `Basic realm="Registry Realm"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	resetProxyAuthState()
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	t.Setenv("REGISTRY_URL", registryServer.URL)
	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

	// First request triggers probe
	req1, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo", nil)
	authDirector(direct)(req1)
	assert.Equal(t, 1, probeCount, "probe should run on first request")
	assert.Equal(t, "basic", detectedAuthType.Load())

	// Second request should use cached result, no additional probe
	req2, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo", nil)
	authDirector(direct)(req2)
	assert.Equal(t, 1, probeCount, "probe should NOT run again (cached)")
}

func TestAuthDirectorBasicAuthRegistryUsesSharedCredential(t *testing.T) {
	// Default htpasswd-backed registries intentionally use the shared
	// credential configured for core, replacing whatever the client sent.
	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Www-Authenticate", `Basic realm="harbor-registry-basic-realm"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	resetProxyAuthState()
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	t.Setenv("REGISTRY_URL", registryServer.URL)
	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "harbor_registry_user")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "sharedpass")

	for _, incoming := range []string{"", "Bearer client.token", "Basic Y2xpZW50OmNsaWVudA=="} {
		req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/library/alpine/manifests/latest", nil)
		if incoming != "" {
			req.Header.Set("Authorization", incoming)
		}
		authDirector(direct)(req)
		user, pass, ok := req.BasicAuth()
		assert.True(t, ok)
		assert.Equal(t, "harbor_registry_user", user)
		assert.Equal(t, "sharedpass", pass)
	}
}

func TestScopeFromRequest(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		expected string
	}{
		{
			name:     "nil request",
			expected: "",
		},
		{
			name:     "get manifest",
			method:   http.MethodGet,
			path:     "/v2/library/nginx/manifests/latest",
			expected: "repository:library/nginx:pull",
		},
		{
			name:     "head manifest",
			method:   http.MethodHead,
			path:     "/v2/library/nginx/manifests/latest",
			expected: "repository:library/nginx:pull",
		},
		{
			name:     "put manifest",
			method:   http.MethodPut,
			path:     "/v2/library/nginx/manifests/latest",
			expected: "repository:library/nginx:pull,push",
		},
		{
			name:     "delete manifest",
			method:   http.MethodDelete,
			path:     "/v2/library/nginx/manifests/latest",
			expected: "repository:library/nginx:delete",
		},
		{
			name:     "post blob upload",
			method:   http.MethodPost,
			path:     "/v2/library/nginx/blobs/uploads/",
			expected: "repository:library/nginx:pull,push",
		},
		{
			name:     "patch blob upload",
			method:   http.MethodPatch,
			path:     "/v2/library/nginx/blobs/uploads/uuid-1",
			expected: "repository:library/nginx:pull,push",
		},
		{
			name:     "tags list",
			method:   http.MethodGet,
			path:     "/v2/library/nginx/tags/list",
			expected: "repository:library/nginx:pull",
		},
		{
			name:     "blobs",
			method:   http.MethodGet,
			path:     "/v2/library/nginx/blobs/sha256:abc123",
			expected: "repository:library/nginx:pull",
		},
		{
			name:     "catalog",
			method:   http.MethodGet,
			path:     "/v2/_catalog",
			expected: "registry:catalog:*",
		},
		{
			name:     "registry login path",
			method:   http.MethodGet,
			path:     "/v2/",
			expected: "",
		},
		{
			name:     "single component path",
			method:   http.MethodGet,
			path:     "/v2/repo",
			expected: "",
		},
		{
			name:     "non-v2 path",
			method:   http.MethodGet,
			path:     "/api/v2.0/projects",
			expected: "",
		},
		{
			name:     "unknown method",
			method:   http.MethodOptions,
			path:     "/v2/library/nginx/manifests/latest",
			expected: "",
		},
		{
			name:     "multi-level repository",
			method:   http.MethodGet,
			path:     "/v2/registry.example.com/port/agent/blobs/sha256:def456",
			expected: "repository:registry.example.com/port/agent:pull",
		},
		{
			name:     "repository name component shares an operation keyword",
			method:   http.MethodGet,
			path:     "/v2/project/manifests/image/manifests/latest",
			expected: "repository:project/manifests/image:pull",
		},
		{
			name:     "referrers",
			method:   http.MethodGet,
			path:     "/v2/library/nginx/referrers/sha256:abc123",
			expected: "repository:library/nginx:pull",
		},
		{
			name:     "encoded slash in repository name",
			method:   http.MethodGet,
			path:     "/v2/project/my%2Frepo/manifests/latest",
			expected: "repository:project/my/repo:pull",
		},
		{
			name:     "encoded character in repository name",
			method:   http.MethodGet,
			path:     "/v2/project/my%2Erepo/tags/list",
			expected: "repository:project/my.repo:pull",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.method != "" {
				var err error
				req, err = http.NewRequest(tt.method, "http://example.com"+tt.path, nil)
				require.NoError(t, err)
			}
			assert.Equal(t, tt.expected, scopeFromRequest(req))
		})
	}
}

func TestGetRegistryToken(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "harbor-registry", r.URL.Query().Get("service"))
		assert.Equal(t, "repository:test/repo:pull", r.URL.Query().Get("scope"))

		user, pass, ok := r.BasicAuth()
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		assert.Equal(t, "testuser", user)
		assert.Equal(t, "testpass", pass)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": "test.jwt.token"})
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string {
		return tokenServer.URL
	}
	defer func() { getTokenServiceURL = originalTokenURL }()

	resetTokenCache()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "testuser")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "testpass")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/test/repo/manifests/latest", nil)
	token := getRegistryToken(req)
	assert.Equal(t, "test.jwt.token", token)

	// Verify caching: second call should return cached token without hitting server
	token2 := getRegistryToken(req)
	assert.Equal(t, "test.jwt.token", token2)
}

func TestGetRegistryTokenCaching(t *testing.T) {
	var callCount atomic.Int32
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": "cached.jwt.token"})
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string {
		return tokenServer.URL
	}
	defer func() { getTokenServiceURL = originalTokenURL }()

	resetTokenCache()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo/manifests/latest", nil)

	// First call should hit the server
	token1 := getRegistryToken(req)
	require.Equal(t, "cached.jwt.token", token1)
	assert.Equal(t, int32(1), callCount.Load())

	// Second call should use cached token
	token2 := getRegistryToken(req)
	assert.Equal(t, "cached.jwt.token", token2)
	assert.Equal(t, int32(1), callCount.Load(), "should not call token server again (cached)")

	// Force expiry and verify re-fetch
	tokenCache.mu.Lock()
	scope := scopeFromRequest(req)
	if cached, ok := tokenCache.data[scope]; ok {
		cached.expires = time.Now().Add(-1 * time.Minute)
	}
	tokenCache.mu.Unlock()

	token3 := getRegistryToken(req)
	assert.Equal(t, "cached.jwt.token", token3)
	assert.Equal(t, int32(2), callCount.Load(), "should call token server again after expiry")
}

func TestGetRegistryTokenSingleflightPreventsStampede(t *testing.T) {
	var callCount atomic.Int32
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)
		time.Sleep(50 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"token": "single.jwt.token"})
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	resetTokenCache()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/concurrent/repo/manifests/latest", nil)

	var wg sync.WaitGroup
	const numConcurrent = 10
	results := make(chan string, numConcurrent)

	for i := 0; i < numConcurrent; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- getRegistryToken(req)
		}()
	}

	wg.Wait()
	close(results)

	var tokens []string
	for token := range results {
		tokens = append(tokens, token)
	}

	assert.Equal(t, int32(1), callCount.Load(), "only one token request should be made despite concurrent calls")
	assert.Len(t, tokens, numConcurrent)
	for _, token := range tokens {
		assert.Equal(t, "single.jwt.token", token, "all goroutines should receive the same token")
	}
}

func TestGetRegistryTokenRespectsExpiresIn(t *testing.T) {
	var callCount atomic.Int32
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"token":      "short.lived.token",
			"expires_in": 1,
		})
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string {
		return tokenServer.URL
	}
	defer func() { getTokenServiceURL = originalTokenURL }()

	resetTokenCache()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo/manifests/latest", nil)

	token1 := getRegistryToken(req)
	require.Equal(t, "short.lived.token", token1)
	assert.Equal(t, int32(1), callCount.Load())

	time.Sleep(1100 * time.Millisecond)

	token2 := getRegistryToken(req)
	assert.Equal(t, "short.lived.token", token2)
	assert.Equal(t, int32(2), callCount.Load(), "a short expires_in should not be overridden by a longer fixed cache TTL")
}

func TestGetRegistryTokenRequestsMethodAndCatalogScopes(t *testing.T) {
	resultCh := make(chan url.Values, 1)
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resultCh <- r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"token":"scoped.jwt.token"}`))
		assert.NoError(t, err)
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

	tests := []struct {
		name      string
		method    string
		path      string
		wantScope string
	}{
		{name: "get manifest", method: http.MethodGet, path: "/v2/library/nginx/manifests/latest", wantScope: "repository:library/nginx:pull"},
		{name: "head manifest", method: http.MethodHead, path: "/v2/library/nginx/manifests/latest", wantScope: "repository:library/nginx:pull"},
		{name: "put manifest", method: http.MethodPut, path: "/v2/library/nginx/manifests/latest", wantScope: "repository:library/nginx:pull,push"},
		{name: "post blob upload", method: http.MethodPost, path: "/v2/library/nginx/blobs/uploads/", wantScope: "repository:library/nginx:pull,push"},
		{name: "delete manifest", method: http.MethodDelete, path: "/v2/library/nginx/manifests/latest", wantScope: "repository:library/nginx:delete"},
		{name: "catalog", method: http.MethodGet, path: "/v2/_catalog", wantScope: "registry:catalog:*"},
		{name: "encoded repository", method: http.MethodGet, path: "/v2/project/my%2Frepo/tags/list", wantScope: "repository:project/my/repo:pull"},
		{name: "no scope", method: http.MethodGet, path: "/v2/", wantScope: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetTokenCache()
			req, err := http.NewRequest(tt.method, "http://example.com"+tt.path, nil)
			require.NoError(t, err)
			assert.Equal(t, "scoped.jwt.token", getRegistryToken(req))
			query := <-resultCh
			assert.Equal(t, "harbor-registry", query.Get("service"))
			if tt.wantScope == "" {
				assert.False(t, query.Has("scope"), "empty scope should be omitted")
			} else {
				assert.Equal(t, tt.wantScope, query.Get("scope"))
			}
		})
	}
}

func TestTokenCacheEvictsOldestWhenFull(t *testing.T) {
	resetTokenCache()
	originalMax := tokenCacheMaxEntries
	tokenCacheMaxEntries = 3
	defer func() { tokenCacheMaxEntries = originalMax }()

	var callCount atomic.Int32
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := callCount.Add(1)
		w.Header().Set("Content-Type", "application/json")
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{
			"token":      fmt.Sprintf("token-%d", n),
			"expires_in": 3600,
		}))
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

	for i := 0; i < 4; i++ {
		req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://example.com/v2/project/repo%d/manifests/latest", i), nil)
		require.NoError(t, err)
		assert.Equal(t, fmt.Sprintf("token-%d", i+1), getRegistryToken(req))
	}

	tokenCache.mu.RLock()
	defer tokenCache.mu.RUnlock()
	assert.Len(t, tokenCache.data, 3)
	assert.NotContains(t, tokenCache.data, "repository:project/repo0:pull")
	assert.Contains(t, tokenCache.data, "repository:project/repo1:pull")
	assert.Contains(t, tokenCache.data, "repository:project/repo2:pull")
	assert.Contains(t, tokenCache.data, "repository:project/repo3:pull")
}

func TestTokenCachePurgesExpiredEntriesBeforeEvicting(t *testing.T) {
	resetTokenCache()
	originalMax := tokenCacheMaxEntries
	tokenCacheMaxEntries = 2
	defer func() { tokenCacheMaxEntries = originalMax }()

	tokenCache.mu.Lock()
	tokenCache.data["expired"] = &cachedToken{token: "expired.token", expires: time.Now().Add(-time.Minute)}
	tokenCache.data["live"] = &cachedToken{token: "live.token", expires: time.Now().Add(time.Hour)}
	tokenCache.mu.Unlock()

	storeCachedToken("new", "new.token", time.Now().Add(time.Hour))

	tokenCache.mu.RLock()
	defer tokenCache.mu.RUnlock()
	assert.Len(t, tokenCache.data, 2)
	assert.NotContains(t, tokenCache.data, "expired")
	assert.Contains(t, tokenCache.data, "live")
	assert.Contains(t, tokenCache.data, "new")
}

func TestGetRegistryTokenRejectsInvalidTokens(t *testing.T) {
	for _, tc := range []struct {
		name      string
		tokenJSON string
	}{
		{name: "empty", tokenJSON: ""},
		{name: "whitespace", tokenJSON: "   "},
		{name: "newline", tokenJSON: "bad\ntoken"},
		{name: "control character", tokenJSON: "bad\x00token"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetTokenCache()
			var callCount atomic.Int32
			tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				callCount.Add(1)
				w.Header().Set("Content-Type", "application/json")
				assert.NoError(t, json.NewEncoder(w).Encode(map[string]string{"token": tc.tokenJSON}))
			}))
			defer tokenServer.Close()

			originalTokenURL := getTokenServiceURL
			getTokenServiceURL = func() string { return tokenServer.URL }
			defer func() { getTokenServiceURL = originalTokenURL }()

			t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
			t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")

			req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo/manifests/latest", nil)
			assert.Empty(t, getRegistryToken(req))
			assert.Empty(t, getRegistryToken(req))
			assert.Equal(t, int32(2), callCount.Load(), "invalid token must not be cached")

			tokenCache.mu.RLock()
			defer tokenCache.mu.RUnlock()
			assert.Empty(t, tokenCache.data)
		})
	}
}

func TestExchangeBasicForTokenRejectsInvalidToken(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"token":" bad token "}`))
		assert.NoError(t, err)
	}))
	defer tokenServer.Close()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string { return tokenServer.URL }
	defer func() { getTokenServiceURL = originalTokenURL }()

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo/manifests/latest", nil)
	_, err := exchangeBasicForToken(req, "Basic Y2xpZW50OmNsaWVudA==")
	assert.Error(t, err)
}

func TestProbeRegistryBasic(t *testing.T) {
	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Www-Authenticate", `Basic realm="Registry Realm"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	t.Setenv("REGISTRY_URL", registryServer.URL)
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	authType, err := probeRegistry()
	assert.NoError(t, err)
	assert.Equal(t, "basic", authType)
}

func TestProbeRegistryBearer(t *testing.T) {
	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Www-Authenticate", `Bearer realm="http://example.com/service/token",service="harbor-registry"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	t.Setenv("REGISTRY_URL", registryServer.URL)
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	authType, err := probeRegistry()
	assert.NoError(t, err)
	assert.Equal(t, "token", authType)
}

func TestProbeRegistryInconclusive(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		wwwAuth string
	}{
		{name: "ok", status: http.StatusOK},
		{name: "not found", status: http.StatusNotFound},
		{name: "server error", status: http.StatusInternalServerError},
		{name: "missing challenge", status: http.StatusUnauthorized},
		{name: "unknown challenge", status: http.StatusUnauthorized, wwwAuth: `Digest realm="Registry"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.wwwAuth != "" {
					w.Header().Set("Www-Authenticate", tt.wwwAuth)
				}
				w.WriteHeader(tt.status)
			}))
			defer registryServer.Close()

			t.Setenv("REGISTRY_URL", registryServer.URL)
			originalClient := probeHTTPClient
			probeHTTPClient = registryServer.Client()
			defer func() { probeHTTPClient = originalClient }()

			authType, err := probeRegistry()
			assert.Error(t, err)
			assert.Empty(t, authType)
		})
	}
}

func TestDetectRegistryAuthTypeRetriesInconclusiveProbe(t *testing.T) {
	resetProxyAuthState()

	var probeCount atomic.Int32
	var returnBearer atomic.Bool
	registryServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		probeCount.Add(1)
		if !returnBearer.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Www-Authenticate", `Bearer realm="http://example.com/service/token",service="harbor-registry"`)
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer registryServer.Close()

	t.Setenv("REGISTRY_URL", registryServer.URL)
	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "u")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "p")
	originalClient := probeHTTPClient
	probeHTTPClient = registryServer.Client()
	defer func() { probeHTTPClient = originalClient }()

	assert.Equal(t, "basic", detectRegistryAuthType())
	assert.Nil(t, detectedAuthType.Load(), "inconclusive probe must not be cached")
	assert.Equal(t, int32(1), probeCount.Load())

	returnBearer.Store(true)
	assert.Equal(t, "token", detectRegistryAuthType())
	assert.Equal(t, "token", detectedAuthType.Load())
	assert.Equal(t, int32(2), probeCount.Load())

	// Once definitively detected, the result is cached.
	assert.Equal(t, "token", detectRegistryAuthType())
	assert.Equal(t, int32(2), probeCount.Load())
}

func TestGetRegistryTokenEmptyCredentials(t *testing.T) {
	resetTokenCache()

	originalTokenURL := getTokenServiceURL
	getTokenServiceURL = func() string {
		return "http://127.0.0.1:1/token"
	}
	defer func() { getTokenServiceURL = originalTokenURL }()

	t.Setenv("REGISTRY_CREDENTIAL_USERNAME", "")
	t.Setenv("REGISTRY_CREDENTIAL_PASSWORD", "")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/v2/repo", nil)
	token := getRegistryToken(req)
	assert.Empty(t, token, "token should be empty when credentials are empty")
}
