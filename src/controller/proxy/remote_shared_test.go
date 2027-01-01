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

package proxy

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/docker/distribution"
	"github.com/docker/distribution/manifest/schema2"
	"github.com/opencontainers/go-digest"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	"github.com/goharbor/harbor/src/pkg/reg"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	testingmock "github.com/goharbor/harbor/src/testing/mock"
	regtesting "github.com/goharbor/harbor/src/testing/pkg/reg"
)

const sharedTestLayer = "layer"

// fakeUpstream is a registry with bearer auth that counts the requests by kind
type fakeUpstream struct {
	*httptest.Server
	sync.Mutex
	counts    map[string]int
	password  string // the password the token service accepts
	token     string // the token the registry accepts
	blobCode  int    // answers a blob request with this code when set
	pingCode  int    // answers the ping with this code and no challenge when set
	tokenPath string // path of the token service, any other one answers 404
}

func newFakeUpstream(t *testing.T) *fakeUpstream {
	u := &fakeUpstream{counts: map[string]int{}, password: "old", token: "t1", tokenPath: "/token"}
	u.Server = httptest.NewServer(http.HandlerFunc(u.serve))
	t.Cleanup(u.Close)
	return u
}

func (u *fakeUpstream) serve(w http.ResponseWriter, r *http.Request) {
	u.Lock()
	defer u.Unlock()
	if strings.HasPrefix(r.URL.Path, "/token") {
		if r.URL.Path != u.tokenPath {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		u.counts["token"]++
		if _, password, _ := r.BasicAuth(); password != u.password {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		fmt.Fprintf(w, `{"token":%q,"expires_in":300,"issued_at":%q}`, u.token, time.Now().UTC().Format(time.RFC3339))
		return
	}
	if r.URL.Path == "/v2/" {
		u.counts["ping"]++
		if u.pingCode != 0 {
			w.WriteHeader(u.pingCode)
			return
		}
	}
	if r.Header.Get("Authorization") != "Bearer "+u.token {
		w.Header().Set("Www-Authenticate", fmt.Sprintf(`Bearer realm="%s",service="fake"`, u.URL+u.tokenPath))
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if strings.Contains(r.URL.Path, "/manifests/") {
		u.counts["manifest"]++
		man := `{"schemaVersion":2,"mediaType":"` + schema2.MediaTypeManifest + `"}`
		w.Header().Set("Content-Type", schema2.MediaTypeManifest)
		w.Header().Set("Docker-Content-Digest", digest.FromString(man).String())
		_, _ = io.WriteString(w, man)
		return
	}
	if u.blobCode != 0 {
		w.WriteHeader(u.blobCode)
		return
	}
	u.counts["blob"]++
	_, _ = io.WriteString(w, sharedTestLayer)
}

func (u *fakeUpstream) set(change func()) {
	u.Lock()
	defer u.Unlock()
	change()
}

// useRegistry makes the registry manager return a fresh copy of what get returns, as the database does
func useRegistry(t *testing.T, get func() model.Registry) {
	orig := reg.Mgr
	mgr := &regtesting.Manager{}
	reg.Mgr = mgr
	t.Cleanup(func() { reg.Mgr = orig })
	testingmock.OnAnything(mgr, "Get").Return(func(context.Context, int64) (*model.Registry, error) {
		r := get()
		cred := *r.Credential
		r.Credential = &cred
		// a health check or an edit of the description must not cost the shared client
		r.UpdateTime = time.Now()
		return &r, nil
	})
}

func (u *fakeUpstream) registry(id int64) model.Registry {
	return model.Registry{ID: id, Type: model.RegistryTypeDockerRegistry, URL: u.URL, Status: model.Healthy,
		Credential: &model.Credential{Type: model.CredentialTypeBasic, AccessKey: "user", AccessSecret: "old"}}
}

// localSink takes the blobs of the cache fill
type localSink struct {
	localInterface
	filled sync.WaitGroup
}

func (l *localSink) PushBlob(_ string, _ distribution.Descriptor, r io.ReadCloser) error {
	defer l.filled.Done()
	_, err := io.Copy(io.Discard, r)
	return err
}

// pullImage does what the proxy does for an image: HEAD and GET of the manifest, then the config and five layers
func pullImage(t *testing.T, regID int64) {
	saved := cacheFillSem
	t.Cleanup(func() { cacheFillSem = saved })
	cacheFillSem = make(chan struct{}, 6) // a skipped cache fill would never reach the sink

	local := &localSink{}
	c := &controller{local: local}
	remote := NewLazyRemoteHelper(context.Background(), regID)
	exist, _, err := remote.ManifestExist("library/nginx", "latest")
	require.NoError(t, err)
	require.True(t, exist)
	_, _, err = remote.Manifest("library/nginx", "latest")
	require.NoError(t, err)

	p := &proModels.Project{RegistryID: regID}
	var clients sync.WaitGroup
	for i := range 6 {
		local.filled.Add(1)
		clients.Go(func() {
			_, r, err := c.ProxyBlob(context.Background(), p, lib.ArtifactInfo{ProjectName: "proxy",
				Repository: "proxy/library/nginx", Digest: digest.FromString(fmt.Sprint(i)).String()})
			if err != nil {
				t.Errorf("blob %d: %v", i, err)
				local.filled.Done()
				return
			}
			defer r.Close()
			_, _ = io.Copy(io.Discard, r)
		})
	}
	clients.Wait()
	local.filled.Wait()
}

func readBlob(regID int64) error {
	remote, err := NewRemoteHelper(context.Background(), regID)
	if err != nil {
		return err
	}
	_, r, err := remote.BlobReader("library/nginx", digest.FromString("x").String())
	if err != nil {
		return err
	}
	return r.Close()
}

func readBlobRange(regID int64) error {
	remote, err := NewRemoteHelper(context.Background(), regID)
	if err != nil {
		return err
	}
	_, _, r, err := remote.BlobRangeReader("library/nginx", digest.FromString("x").String(), "bytes=1-2")
	if err != nil {
		return err
	}
	return r.Close()
}

func readBlobSize(regID int64) error {
	remote, err := NewRemoteHelper(context.Background(), regID)
	if err != nil {
		return err
	}
	_, err = remote.BlobSize("library/nginx", digest.FromString("x").String())
	return err
}

func TestSharedRemoteAsksOncePerUpstream(t *testing.T) {
	u := newFakeUpstream(t)
	useRegistry(t, func() model.Registry { return u.registry(9001) })

	pullImage(t, 9001)
	t.Logf("requests for one image with five layers: %v", u.counts)
	// every blob is read twice, for the client and for the cache
	require.Equal(t, map[string]int{"ping": 1, "token": 1, "manifest": 2, "blob": 12}, u.counts)
}

func TestSharedRemoteFollowsSettings(t *testing.T) {
	u, other := newFakeUpstream(t), newFakeUpstream(t)
	r := u.registry(9002)
	useRegistry(t, func() model.Registry { return r })
	require.NoError(t, readBlob(9002))

	r.Credential = &model.Credential{Type: model.CredentialTypeBasic, AccessKey: "user", AccessSecret: "wrong"}
	require.Error(t, readBlob(9002), "a changed password must not use the old token")

	r.Credential = u.registry(9002).Credential
	r.URL = other.URL
	require.NoError(t, readBlob(9002))
	require.Equal(t, 1, other.counts["blob"], "a changed URL must reach the new upstream")

	r.Status = model.Unhealthy
	require.Error(t, readBlob(9002), "an unhealthy registry is still refused")
}

// A slice in the registry makes the settings not comparable with ==.
func TestSharedRemoteFollowsAListOfChartRepositories(t *testing.T) {
	u := newFakeUpstream(t)
	r := u.registry(9003)
	first, err := sharedAdapter(&r)
	require.NoError(t, err)
	again, err := sharedAdapter(&r)
	require.NoError(t, err)
	require.True(t, first == again)
	r.AdditionalURLs = []string{"https://charts.example.com"}
	changed, err := sharedAdapter(&r)
	require.NoError(t, err)
	require.False(t, first == changed, "a changed list needs a new adapter")
}

func TestSharedRemoteStartsOverAfterRejection(t *testing.T) {
	u := newFakeUpstream(t)
	useRegistry(t, func() model.Registry { return u.registry(9003) })
	require.NoError(t, readBlob(9003))

	u.set(func() { u.token = "t2" }) // the upstream revokes the token before it expires
	failed := 0
	for range 3 {
		if err := readBlob(9003); err != nil {
			t.Log(err)
			failed++
		}
	}
	require.Equal(t, 0, failed, "failed requests after the token was revoked")
	require.Equal(t, map[string]int{"ping": 1, "token": 2, "blob": 4}, u.counts)
}

func TestSharedRemoteFollowsMovedTokenService(t *testing.T) {
	id := int64(9005)
	for name, read := range map[string]func(int64) error{"blob": readBlob, "range": readBlobRange, "head": readBlobSize} {
		id += 100
		t.Run(name, func(t *testing.T) {
			u := newFakeUpstream(t)
			useRegistry(t, func() model.Registry { return u.registry(id) })
			require.NoError(t, read(id))

			u.set(func() { u.tokenPath, u.token = "/token-new", "t2" })
			require.Error(t, read(id), "the old token service is asked once more")
			require.NoError(t, read(id), "the next request must find the new token service")
			require.NoError(t, read(id))
			require.Equal(t, 2, u.counts["ping"])
		})
	}
}

func TestSharedRemoteStaysAfterErrorsAboutTheBlob(t *testing.T) {
	u := newFakeUpstream(t)
	useRegistry(t, func() model.Registry { return u.registry(9006) })
	require.NoError(t, readBlob(9006))
	for _, code := range []int{http.StatusNotFound, http.StatusTooManyRequests} {
		u.set(func() { u.blobCode = code })
		require.Error(t, readBlob(9006))
	}
	u.set(func() { u.blobCode = http.StatusRequestedRangeNotSatisfiable })
	require.Error(t, readBlobRange(9006))
	u.set(func() { u.blobCode = 0 })
	require.NoError(t, readBlob(9006))
	require.Equal(t, 1, u.counts["ping"])
	require.Equal(t, 1, u.counts["token"])
}

func TestSharedRemotePingsAgainAfterFailedPing(t *testing.T) {
	u := newFakeUpstream(t)
	useRegistry(t, func() model.Registry { return u.registry(9004) })
	remote, err := NewRemoteHelper(context.Background(), 9004)
	require.NoError(t, err)

	u.set(func() { u.pingCode = http.StatusServiceUnavailable })
	_, _, err = remote.BlobReader("library/nginx", digest.FromString("x").String())
	require.Error(t, err)

	u.set(func() { u.pingCode = 0 })
	_, r, err := remote.BlobReader("library/nginx", digest.FromString("x").String())
	require.NoError(t, err, "one failed ping must not turn authentication off for good")
	require.NoError(t, r.Close())
}
