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
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/errors"
)

const retryTestDigest = "sha256:e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// tokenUpstream is a registry with bearer auth that logs its requests and can revoke tokens.
// A token is named after the user and the scope it was issued for, and a running number.
type tokenUpstream struct {
	*httptest.Server
	sync.Mutex
	log       []string
	issued    int
	valid     map[string]bool
	rejectAll bool   // answers 401 whatever the token is
	redirect  string // sends blob requests there
}

func newTokenUpstream(t *testing.T) *tokenUpstream {
	u := &tokenUpstream{valid: map[string]bool{}}
	u.Server = httptest.NewServer(http.HandlerFunc(u.serve))
	t.Cleanup(u.Close)
	return u
}

func (u *tokenUpstream) serve(w http.ResponseWriter, r *http.Request) {
	u.Lock()
	defer u.Unlock()
	if r.URL.Path == "/token" {
		user, _, _ := r.BasicAuth()
		u.issued++
		token := fmt.Sprintf("%s/%s/%d", user, r.URL.Query().Get("scope"), u.issued)
		u.valid[token] = true
		u.log = append(u.log, "token "+token)
		fmt.Fprintf(w, `{"token":%q,"expires_in":300,"issued_at":%q}`, token, time.Now().UTC().Format(time.RFC3339))
		return
	}
	if r.URL.Path != "/v2/" {
		u.log = append(u.log, r.Method+" "+strings.Join(r.Header.Values("Authorization"), ","))
	}
	if u.rejectAll || !u.valid[strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")] {
		w.Header().Set("Www-Authenticate", fmt.Sprintf(`Bearer realm="%s/token",service="fake"`, u.URL))
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if u.redirect != "" {
		http.Redirect(w, r, u.redirect, http.StatusTemporaryRedirect)
		return
	}
	if r.Method == http.MethodPut {
		w.WriteHeader(http.StatusCreated)
	}
}

// take returns the requests since the last call
func (u *tokenUpstream) take() []string {
	u.Lock()
	defer u.Unlock()
	log := u.log
	u.log = nil
	return log
}

func (u *tokenUpstream) revokeAll() {
	u.Lock()
	defer u.Unlock()
	u.valid = map[string]bool{}
}

func pullTestBlob(c Client, repo string) error {
	_, r, err := c.PullBlob(repo, retryTestDigest)
	if err != nil {
		return err
	}
	return r.Close()
}

func TestRetryWithNewTokenAfterRevocation(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run(method, func(t *testing.T) {
			u := newTokenUpstream(t)
			c := NewClient(u.URL, "ann", "pw", true)
			send := func() error {
				if method == http.MethodGet {
					return pullTestBlob(c, "a")
				}
				_, err := c.BlobExist("a", retryTestDigest)
				return err
			}
			require.NoError(t, send())
			u.take()

			u.revokeAll()
			require.NoError(t, send())
			require.Equal(t, []string{
				method + " Bearer ann/repository:a:pull/1",
				"token ann/repository:a:pull/2",
				method + " Bearer ann/repository:a:pull/2",
			}, u.take())
		})
	}
}

func TestRetryWithNoBody(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		t.Run(method, func(t *testing.T) {
			u := newTokenUpstream(t)
			c := NewClient(u.URL, "ann", "pw", true)
			send := func() error {
				req, err := http.NewRequest(method, u.URL+"/v2/a/manifests/latest", http.NoBody)
				require.NoError(t, err)
				resp, err := c.Do(req)
				if err != nil {
					return err
				}
				return resp.Body.Close()
			}
			require.NoError(t, send())
			u.take()

			u.revokeAll()
			require.NoError(t, send())
			require.Len(t, u.take(), 3, "refused request, new token, repeated request")
		})
	}
}

func TestRetryHappensOnlyOnce(t *testing.T) {
	u := newTokenUpstream(t)
	c := NewClient(u.URL, "ann", "pw", true)
	require.NoError(t, pullTestBlob(c, "a"))
	u.take()

	u.Lock()
	u.rejectAll = true
	u.Unlock()
	err := pullTestBlob(c, "a")
	require.True(t, errors.IsErr(err, errors.UnAuthorizedCode), "got %v", err)
	require.Equal(t, []string{
		"GET Bearer ann/repository:a:pull/1",
		"token ann/repository:a:pull/2",
		"GET Bearer ann/repository:a:pull/2",
	}, u.take())
}

func TestNoRetryWithFreshToken(t *testing.T) {
	u := newTokenUpstream(t)
	u.rejectAll = true
	c := NewClient(u.URL, "ann", "pw", true)
	err := pullTestBlob(c, "a")
	require.True(t, errors.IsErr(err, errors.UnAuthorizedCode), "got %v", err)
	require.Equal(t, []string{"token ann/repository:a:pull/1", "GET Bearer ann/repository:a:pull/1"}, u.take())
}

func TestNoRetryWithBodyOrOtherMethod(t *testing.T) {
	for _, tc := range []struct {
		name, method string
		body         io.Reader
	}{
		{"PUT with body", http.MethodPut, strings.NewReader("{}")},
		{"GET with body", http.MethodGet, strings.NewReader("{}")},
		{"DELETE without body", http.MethodDelete, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := newTokenUpstream(t)
			c := NewClient(u.URL, "ann", "pw", true)
			send := func(body io.Reader) error {
				req, err := http.NewRequest(tc.method, u.URL+"/v2/a/manifests/latest", body)
				require.NoError(t, err)
				resp, err := c.Do(req)
				if err != nil {
					return err
				}
				return resp.Body.Close()
			}
			require.NoError(t, send(nil))
			require.Len(t, u.take(), 2)

			u.revokeAll()
			err := send(tc.body)
			require.True(t, errors.IsErr(err, errors.UnAuthorizedCode), "got %v", err)
			require.Len(t, u.take(), 1, "one request, no new token")
		})
	}
}

// a storage backend that refuses the redirected request says nothing about the token
func TestNoRetryWhenRedirectTargetRejects(t *testing.T) {
	storage := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer storage.Close()
	u := newTokenUpstream(t)
	c := NewClient(u.URL, "ann", "pw", true)
	require.NoError(t, pullTestBlob(c, "a"))
	u.take()

	u.Lock()
	u.redirect = storage.URL
	u.Unlock()
	require.Error(t, pullTestBlob(c, "a"))
	require.Equal(t, []string{"GET Bearer ann/repository:a:pull/1"}, u.take())
}

func TestRetryDropsOnlyTheRejectedToken(t *testing.T) {
	u, other := newTokenUpstream(t), newTokenUpstream(t)
	ann, bob := NewClient(u.URL, "ann", "pw", true), NewClient(u.URL, "bob", "pw", true)
	annOther := NewClient(other.URL, "ann", "pw", true)
	require.NoError(t, pullTestBlob(ann, "a")) // token 1
	require.NoError(t, pullTestBlob(ann, "b")) // token 2
	require.NoError(t, pullTestBlob(bob, "a")) // token 3
	require.NoError(t, pullTestBlob(annOther, "a"))
	u.take()
	other.take()

	u.Lock()
	delete(u.valid, "ann/repository:a:pull/1")
	u.Unlock()
	require.NoError(t, pullTestBlob(ann, "a"))
	require.Equal(t, []string{
		"GET Bearer ann/repository:a:pull/1",
		"token ann/repository:a:pull/4",
		"GET Bearer ann/repository:a:pull/4",
	}, u.take())

	require.NoError(t, pullTestBlob(ann, "a"))
	require.NoError(t, pullTestBlob(ann, "b"))
	require.NoError(t, pullTestBlob(bob, "a"))
	require.NoError(t, pullTestBlob(annOther, "a"))
	require.Equal(t, []string{
		"GET Bearer ann/repository:a:pull/4",
		"GET Bearer ann/repository:b:pull/2",
		"GET Bearer bob/repository:a:pull/3",
	}, u.take(), "the other scope and the other credential keep their tokens")
	require.Equal(t, []string{"GET Bearer ann/repository:a:pull/1"}, other.take(), "the other endpoint keeps its token")
}
