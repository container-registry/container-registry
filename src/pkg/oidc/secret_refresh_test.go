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
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/oauth2"

	"github.com/goharbor/harbor/src/common/models"
	"github.com/goharbor/harbor/src/common/utils"
	cfgModels "github.com/goharbor/harbor/src/lib/config/models"
	"github.com/goharbor/harbor/src/testing/mock"
	daoMock "github.com/goharbor/harbor/src/testing/pkg/oidc/dao"
)

const testEncryptKey = "naa4JtarA1Zsc3uY"

var testOIDCSetting = cfgModels.OIDCSetting{Endpoint: "https://idp.example.com", ClientID: "client", ClientSecret: "secret"}

func stubOIDCSetting(s cfgModels.OIDCSetting) {
	oidcSettingFn = func(context.Context) (*cfgModels.OIDCSetting, error) { return &s, nil }
}

func encryptToken(t *testing.T, token *Token) string {
	t.Helper()
	tb, err := json.Marshal(token)
	require.NoError(t, err)
	enc, err := utils.ReversibleEncrypt(string(tb), testEncryptKey)
	require.NoError(t, err)
	return enc
}

// setupVerifySecret stubs the package level dependencies of VerifySecret and returns a manager whose DAO
// returns an OIDC user holding the secret "Secret123" and each of the given tokens on successive reads, repeating
// the last one.
func setupVerifySecret(t *testing.T, username string, tokens ...*Token) (*defaultManager, *daoMock.MetaDAO) {
	t.Helper()
	oldKeyLoader, oldRefresh, oldUserInfo, oldSetting := keyLoader, refreshTokenFn, userInfoFromTokenFn, oidcSettingFn
	stubOIDCSetting(testOIDCSetting)
	keyLoader = &keyGetter{key: testEncryptKey}
	userInfoFromTokenFn = func(_ context.Context, tk *Token) (*UserInfo, error) {
		return &UserInfo{Username: username, Subject: tk.AccessToken}, nil
	}
	t.Cleanup(func() {
		keyLoader, refreshTokenFn, userInfoFromTokenFn, oidcSettingFn = oldKeyLoader, oldRefresh, oldUserInfo, oldSetting
		refreshFailures.Delete(username)
		refreshedTokens.Delete(username)
		rejectedTokens.Delete(username)
	})

	encSecret, err := utils.ReversibleEncrypt("Secret123", testEncryptKey)
	require.NoError(t, err)
	dao := &daoMock.MetaDAO{}
	for i, tk := range tokens {
		call := dao.On("GetByUsername", mock.Anything, username).
			Return(&models.OIDCUser{ID: 3, UserID: 3, Secret: encSecret, Token: encryptToken(t, tk)}, nil)
		// the last token repeats, as the database keeps returning it
		if i < len(tokens)-1 {
			call.Once()
		}
	}
	return &defaultManager{metaDao: dao}, dao
}

func expiredToken() *Token {
	return &Token{
		Token:      oauth2.Token{AccessToken: "old-access", RefreshToken: "old-refresh", Expiry: time.Now().Add(-time.Hour)},
		RawIDToken: "old-id-token",
	}
}

func refreshedToken(idToken string) *Token {
	return &Token{
		Token:      oauth2.Token{AccessToken: "new-access", RefreshToken: "new-refresh", Expiry: time.Now().Add(time.Hour)},
		RawIDToken: idToken,
	}
}

func storedToken(t *testing.T, dao *daoMock.MetaDAO) *Token {
	t.Helper()
	for _, call := range dao.Calls {
		if call.Method != "Update" {
			continue
		}
		tokenStr, err := utils.ReversibleDecrypt(call.Arguments.Get(1).(*models.OIDCUser).Token, testEncryptKey)
		require.NoError(t, err)
		tk := &Token{}
		require.NoError(t, json.Unmarshal([]byte(tokenStr), tk))
		return tk
	}
	t.Fatal("the refreshed token was not stored")
	return nil
}

func TestVerifySecretRefreshSucceeds(t *testing.T) {
	dm, dao := setupVerifySecret(t, "alice", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	refreshTokenFn = func(context.Context, *Token) (*Token, error) { return refreshedToken("new-id-token"), nil }

	info, err := dm.VerifySecret(context.Background(), "alice", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, "new-access", info.Subject)
	stored := storedToken(t, dao)
	assert.Equal(t, "new-refresh", stored.RefreshToken)
	assert.False(t, stored.IDTokenRetained)
}

func TestVerifySecretKeepsIDTokenWhenRefreshOmitsIt(t *testing.T) {
	dm, dao := setupVerifySecret(t, "bob", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	refreshTokenFn = func(context.Context, *Token) (*Token, error) { return refreshedToken(""), nil }

	_, err := dm.VerifySecret(context.Background(), "bob", "Secret123")
	require.NoError(t, err)
	stored := storedToken(t, dao)
	assert.Equal(t, "old-id-token", stored.RawIDToken)
	assert.True(t, stored.IDTokenRetained)
}

func TestConsolidateUserInfoRejectsRetainedIDTokenClaims(t *testing.T) {
	local := &UserInfo{Username: "bob", Groups: []string{"harbor-admins"}, AdminGroupMember: true}
	_, err := consolidateUserInfo(&Token{RawIDToken: "old-id-token", IDTokenRetained: true}, local, nil)
	require.Error(t, err)

	// userinfo without a groups claim must not take the groups of the retained ID token
	remote := &UserInfo{Subject: "sub-bob", Username: "bob"}
	local = &UserInfo{Subject: "sub-bob", Username: "bob", Groups: []string{"harbor-admins"}, AdminGroupMember: true, hasGroupClaim: true}
	info, err := consolidateUserInfo(&Token{RawIDToken: "old-id-token", IDTokenRetained: true}, local, remote)
	require.NoError(t, err)
	assert.Empty(t, info.Groups)
	assert.False(t, info.AdminGroupMember)

	local = &UserInfo{Username: "bob", Groups: []string{"harbor-admins"}, AdminGroupMember: true}
	info, err = consolidateUserInfo(&Token{RawIDToken: "new-id-token"}, local, nil)
	require.NoError(t, err)
	assert.Equal(t, "bob", info.Username)
}

func TestVerifySecretRejectsOnInvalidGrant(t *testing.T) {
	// the second read returns the same token, nothing was rotated meanwhile
	dm, dao := setupVerifySecret(t, "carol", expiredToken(), expiredToken())
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	}

	_, err := dm.VerifySecret(context.Background(), "carol", "Secret123")
	var verr *SecretVerifyError
	require.ErrorAs(t, err, &verr)
	assert.True(t, IsRefreshFailure(err))
	dao.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
	_, logged := refreshFailures.Load("carol")
	assert.True(t, logged)
}

func TestVerifySecretRejectsWhenIdPUnavailable(t *testing.T) {
	for name, refreshErr := range map[string]error{
		"server error": &oauth2.RetrieveError{Response: nil, ErrorCode: "server_error"},
		"timeout":      fmt.Errorf("dial tcp: i/o timeout"),
	} {
		t.Run(name, func(t *testing.T) {
			dm, dao := setupVerifySecret(t, "dave", expiredToken())
			refreshTokenFn = func(context.Context, *Token) (*Token, error) { return nil, refreshErr }

			_, err := dm.VerifySecret(context.Background(), "dave", "Secret123")
			var verr *SecretVerifyError
			require.ErrorAs(t, err, &verr)
			assert.True(t, IsRefreshFailure(err))
			// only the re-read before the refresh, none after it: the IdP did not reject the refresh token
			dao.AssertNumberOfCalls(t, "GetByUsername", 2)
		})
	}
}

func TestVerifySecretUsesTokenRotatedByConcurrentRequest(t *testing.T) {
	dm, dao := setupVerifySecret(t, "erin", expiredToken(), refreshedToken("rotated-id-token"))
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	}

	info, err := dm.VerifySecret(context.Background(), "erin", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, "new-access", info.Subject)
	dao.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
}

func TestVerifySecretMismatchIsNotRefreshFailure(t *testing.T) {
	dm, _ := setupVerifySecret(t, "frank", expiredToken())
	_, err := dm.VerifySecret(context.Background(), "frank", "wrong")
	require.Error(t, err)
	assert.False(t, IsRefreshFailure(err))
}

// setupStoredTokens is setupVerifySecret for a DAO that returns the given stored ciphertexts in order, repeating
// the last one, as the database does, so the manager can recognize a refresh token it already saw.  Each read
// returns a new record, as the database does.  It also returns the number of reads.
func setupStoredTokens(t *testing.T, username string, encTokens ...string) (*defaultManager, *daoMock.MetaDAO, *atomic.Int32) {
	t.Helper()
	dm, _ := setupVerifySecret(t, username)
	encSecret, err := utils.ReversibleEncrypt("Secret123", testEncryptKey)
	require.NoError(t, err)
	var reads atomic.Int32
	dao := &daoMock.MetaDAO{}
	dao.On("GetByUsername", mock.Anything, username).
		Return(func(context.Context, string) *models.OIDCUser {
			i := min(int(reads.Add(1)), len(encTokens)) - 1
			return &models.OIDCUser{ID: 3, UserID: 3, Secret: encSecret, Token: encTokens[i]}
		}, nil)
	dm.metaDao = dao
	return dm, dao, &reads
}

func setupStoredToken(t *testing.T, username string, token *Token) (*defaultManager, *daoMock.MetaDAO, *atomic.Int32) {
	t.Helper()
	return setupStoredTokens(t, username, encryptToken(t, token))
}

func TestVerifySecretSkipsRefreshOfRejectedToken(t *testing.T) {
	dm, _, _ := setupStoredToken(t, "grace", expiredToken())
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	}

	for range 3 {
		_, err := dm.VerifySecret(context.Background(), "grace", "Secret123")
		var verr *SecretVerifyError
		require.ErrorAs(t, err, &verr)
		assert.True(t, IsRefreshFailure(err))
	}
	assert.Equal(t, 1, calls, "a refresh token the IdP rejected must not be sent again")
}

func TestVerifySecretRefreshesAgainAfterTokenReplaced(t *testing.T) {
	// a UI login stored a new token after the previous refresh token was rejected
	newer := expiredToken()
	newer.RefreshToken = "login-refresh"
	dm, dao, _ := setupStoredToken(t, "heidi", newer)
	settings, _ := settingsDigest(context.Background())
	rejectedTokens.Store("heidi", rejection{token: sha256.Sum256([]byte(encryptToken(t, expiredToken()))), settings: settings, at: time.Now()})
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	refreshTokenFn = func(_ context.Context, tk *Token) (*Token, error) {
		assert.Equal(t, "login-refresh", tk.RefreshToken)
		return refreshedToken("new-id-token"), nil
	}

	info, err := dm.VerifySecret(context.Background(), "heidi", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, "new-access", info.Subject)
	_, rejected := rejectedTokens.Load("heidi")
	assert.False(t, rejected)
}

func TestVerifySecretRetriesRefreshAfterTransientError(t *testing.T) {
	dm, _, _ := setupStoredToken(t, "ivan", expiredToken())
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return nil, &oauth2.RetrieveError{ErrorCode: "server_error"}
	}

	for range 2 {
		_, err := dm.VerifySecret(context.Background(), "ivan", "Secret123")
		require.Error(t, err)
	}
	assert.Equal(t, 2, calls, "an IdP outage must not mark the refresh token as rejected")
}

func TestVerifySecretSharesConcurrentRefresh(t *testing.T) {
	dm, dao, reads := setupStoredToken(t, "judy", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	var calls atomic.Int32
	release := make(chan struct{})
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls.Add(1)
		<-release
		return refreshedToken("new-id-token"), nil
	}

	const n = 8
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for range n {
		wg.Go(func() {
			_, err := dm.VerifySecret(context.Background(), "judy", "Secret123")
			errs <- err
		})
	}
	// every request read the token and the refreshing one re-read it; a request that joins after the refresh
	// ended gets its result from refreshedTokens
	require.Eventually(t, func() bool { return reads.Load() == n+1 }, time.Second, time.Millisecond)
	close(release)
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	assert.Equal(t, int32(1), calls.Load(), "concurrent requests of one user must share one refresh")
	dao.AssertNumberOfCalls(t, "Update", 1)
}

func TestVerifySecretBoundsSharedRefresh(t *testing.T) {
	dm, _, _ := setupStoredToken(t, "ken", expiredToken())
	old := refreshTimeout
	refreshTimeout = 20 * time.Millisecond
	t.Cleanup(func() { refreshTimeout = old })
	refreshTokenFn = func(ctx context.Context, _ *Token) (*Token, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}

	// the request context never ends, only the refresh bound can stop a hung IdP call
	_, err := dm.VerifySecret(context.Background(), "ken", "Secret123")
	assert.True(t, IsRefreshFailure(err))
}

func TestVerifySecretStaleReaderReusesRefresh(t *testing.T) {
	// the DAO keeps returning the old ciphertext, as for a request that read it before the refresh stored a new one
	dm, dao, _ := setupStoredToken(t, "liam", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil).Run(func(args mock.Arguments) {
		_, ok := args.Get(0).(context.Context).Deadline()
		assert.True(t, ok, "the database write must be bounded, the shared refresh has no request deadline")
	})
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return refreshedToken("new-id-token"), nil
	}

	for range 2 {
		info, err := dm.VerifySecret(context.Background(), "liam", "Secret123")
		require.NoError(t, err)
		assert.Equal(t, "new-access", info.Subject)
	}
	assert.Equal(t, 1, calls, "a refresh token already used must not be sent again")
	v, ok := refreshedTokens.Load("liam")
	require.True(t, ok)
	assert.NotContains(t, v.(refreshResult).to, "new-refresh", "the shared result must stay encrypted")
}

func TestVerifySecretDropsExpiredRefreshResult(t *testing.T) {
	dm, dao, _ := setupStoredToken(t, "quinn", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		tk := refreshedToken("new-id-token")
		tk.Expiry = time.Now().Add(-time.Minute)
		return tk, nil
	}

	for range 2 {
		_, err := dm.VerifySecret(context.Background(), "quinn", "Secret123")
		require.NoError(t, err)
	}
	assert.Equal(t, 2, calls, "an expired shared result must not be handed out")
}

func TestVerifySecretCanceledWaiterReturnsEarly(t *testing.T) {
	dm, dao, _ := setupStoredToken(t, "mia", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	release := make(chan struct{})
	started := make(chan struct{})
	refreshTokenFn = func(ctx context.Context, _ *Token) (*Token, error) {
		close(started)
		<-release
		// the refresh must outlive the request that started it
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return refreshedToken("new-id-token"), nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := dm.VerifySecret(ctx, "mia", "Secret123")
		done <- err
	}()
	<-started
	cancel()
	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(time.Second):
		t.Fatal("a canceled request must not wait for the shared refresh")
	}
	close(release)
	// the refresh keeps running for the other requests and stores its result
	require.Eventually(t, func() bool { _, ok := refreshedTokens.Load("mia"); return ok }, time.Second, time.Millisecond)
}

func TestVerifySecretNewerTokenDoesNotJoinOlderRefresh(t *testing.T) {
	newer := expiredToken()
	newer.RefreshToken = "login-refresh"
	old := encryptToken(t, expiredToken())
	// reads: request 1 and its re-read before refreshing, request 2 (after a UI login) and its re-read, request
	// 1's re-read after the rejection
	enc := encryptToken(t, newer)
	dm, dao, _ := setupStoredTokens(t, "nina", old, old, enc, enc, old)
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	release := make(chan struct{})
	releaseOnce := sync.OnceFunc(func() { close(release) })
	t.Cleanup(releaseOnce)
	started := make(chan struct{})
	refreshTokenFn = func(_ context.Context, tk *Token) (*Token, error) {
		if tk.RefreshToken == "old-refresh" {
			close(started)
			<-release
			return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
		}
		return refreshedToken("new-id-token"), nil
	}

	done := make(chan error, 1)
	go func() {
		_, err := dm.VerifySecret(context.Background(), "nina", "Secret123")
		done <- err
	}()
	<-started
	// a shared key would make this request wait for the old token's refresh and inherit its rejection
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	info, err := dm.VerifySecret(ctx, "nina", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, "new-access", info.Subject)
	releaseOnce()
	assert.True(t, IsRefreshFailure(<-done))
}

func TestVerifySecretRejectedTokenUsesTokenStoredByOtherInstance(t *testing.T) {
	old := encryptToken(t, expiredToken())
	// reads: request 1, its re-read before and after the rejected refresh, request 2, which skips the refresh,
	// and its re-read after the recorded rejection, once another core instance stored a new token
	dm, _, _ := setupStoredTokens(t, "oscar", old, old, old, old, encryptToken(t, refreshedToken("rotated-id-token")))
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	}

	_, err := dm.VerifySecret(context.Background(), "oscar", "Secret123")
	require.True(t, IsRefreshFailure(err))
	info, err := dm.VerifySecret(context.Background(), "oscar", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, "new-access", info.Subject)
	assert.Equal(t, 1, calls)
}

func TestVerifySecretRetriesRejectedTokenAfterTTL(t *testing.T) {
	dm, _, _ := setupStoredToken(t, "paul", expiredToken())
	old := rejectionTTL
	rejectionTTL = 0
	t.Cleanup(func() { rejectionTTL = old })
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant", ErrorDescription: "Session not active"}
	}

	for range 2 {
		_, err := dm.VerifySecret(context.Background(), "paul", "Secret123")
		require.True(t, IsRefreshFailure(err))
		assert.ErrorContains(t, err, "Session not active")
	}
	assert.Equal(t, 2, calls, "an expired rejection must let the IdP decide again")
}

func TestVerifySecretRetriesOnceWhenIdPUnreachable(t *testing.T) {
	old := refreshRetryDelay
	refreshRetryDelay = 0
	t.Cleanup(func() { refreshRetryDelay = old })
	dialErr := &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("connection refused")}
	for name, tc := range map[string]struct {
		first     error
		wantCalls int
	}{
		"connection refused": {dialErr, 2},
		"bad gateway":        {&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusBadGateway}}, 2},
		"unavailable":        {&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusServiceUnavailable}}, 2},
		"gateway timeout":    {&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusGatewayTimeout}}, 2},
		"internal error":     {&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusInternalServerError}}, 1},
		"invalid client":     {&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusUnauthorized}, ErrorCode: "invalid_client"}, 1},
		"rate limited":       {&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusTooManyRequests}}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			dm, dao, _ := setupStoredToken(t, "rita", expiredToken())
			dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
			calls := 0
			refreshTokenFn = func(context.Context, *Token) (*Token, error) {
				calls++
				if calls == 1 {
					return nil, tc.first
				}
				return refreshedToken("new-id-token"), nil
			}

			_, err := dm.VerifySecret(context.Background(), "rita", "Secret123")
			assert.Equal(t, tc.wantCalls, calls)
			assert.Equal(t, tc.wantCalls == 2, err == nil)
		})
	}
}

func TestVerifySecretRetriesAtMostOnce(t *testing.T) {
	old := refreshRetryDelay
	refreshRetryDelay = 0
	t.Cleanup(func() { refreshRetryDelay = old })
	dm, _, _ := setupStoredToken(t, "sam", expiredToken())
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: fmt.Errorf("connection refused")}
	}

	_, err := dm.VerifySecret(context.Background(), "sam", "Secret123")
	assert.True(t, IsRefreshFailure(err))
	assert.Equal(t, 2, calls)
	_, rejected := rejectedTokens.Load("sam")
	assert.False(t, rejected, "an unreachable IdP must not mark the refresh token as rejected")
}

func TestVerifySecretRecognizesDexRejection(t *testing.T) {
	for desc, rejected := range map[string]bool{
		"Refresh token expired.": true,
		"Refresh token is invalid or has already been claimed by another client.": true,
		"Refresh token is being rotated by a concurrent request":                  false,
	} {
		t.Run(desc, func(t *testing.T) {
			dm, _, _ := setupStoredToken(t, "tina", expiredToken())
			calls := 0
			refreshTokenFn = func(context.Context, *Token) (*Token, error) {
				calls++
				return nil, &oauth2.RetrieveError{ErrorCode: "invalid_request", ErrorDescription: desc}
			}

			for range 2 {
				_, err := dm.VerifySecret(context.Background(), "tina", "Secret123")
				assert.True(t, IsRefreshFailure(err))
			}
			want := 2
			if rejected {
				want = 1
			}
			assert.Equal(t, want, calls)
		})
	}
}

func TestTransientAndRejectedMatchOAuth2Errors(t *testing.T) {
	refresh := func(tokenURL string) error {
		conf := &oauth2.Config{ClientID: "c", ClientSecret: "s", Endpoint: oauth2.Endpoint{TokenURL: tokenURL, AuthStyle: oauth2.AuthStyleInHeader}}
		_, err := conf.TokenSource(context.Background(), &oauth2.Token{RefreshToken: "r"}).Token()
		return err
	}
	respond := func(code int, body string) string {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(code)
			_, _ = w.Write([]byte(body))
		}))
		t.Cleanup(srv.Close)
		return srv.URL
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()

	assert.True(t, isTransient(refresh(closed.URL)), "connection refused")
	assert.True(t, isTransient(refresh(respond(http.StatusServiceUnavailable, ""))))
	assert.False(t, isTransient(refresh(respond(http.StatusBadRequest, `{"error":"invalid_grant"}`))))
	assert.True(t, isTokenRejected(refresh(respond(http.StatusBadRequest, `{"error":"invalid_grant"}`))))
	assert.True(t, isTokenRejected(refresh(respond(http.StatusBadRequest, `{"error":"invalid_request","error_description":"Refresh token expired."}`))))
	assert.False(t, isTokenRejected(refresh(respond(http.StatusBadRequest, `{"error":"invalid_request"}`))))
}

func TestTokenRejectionIgnoresServerErrors(t *testing.T) {
	for _, code := range []int{http.StatusInternalServerError, http.StatusServiceUnavailable} {
		resp := &http.Response{StatusCode: code}
		assert.False(t, isTokenRejected(&oauth2.RetrieveError{Response: resp, ErrorCode: "invalid_grant"}), code)
		assert.False(t, isTokenRejected(&oauth2.RetrieveError{Response: resp, ErrorCode: "invalid_request", ErrorDescription: "Refresh token expired."}), code)
	}
	assert.True(t, isTokenRejected(&oauth2.RetrieveError{Response: &http.Response{StatusCode: http.StatusBadRequest}, ErrorCode: "invalid_grant"}))
}

func TestVerifySecretEvictsRefreshResult(t *testing.T) {
	old := refreshResultTTL
	refreshResultTTL = 200 * time.Millisecond
	t.Cleanup(func() { refreshResultTTL = old })
	dm, dao, _ := setupStoredToken(t, "uma", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	refreshTokenFn = func(context.Context, *Token) (*Token, error) { return refreshedToken("new-id-token"), nil }

	_, err := dm.VerifySecret(context.Background(), "uma", "Secret123")
	require.NoError(t, err)
	_, ok := refreshedTokens.Load("uma")
	require.True(t, ok)
	require.Eventually(t, func() bool { _, ok := refreshedTokens.Load("uma"); return !ok }, 5*time.Second, 5*time.Millisecond,
		"a refresh result must not stay in memory once stale readers are done")
}

func TestVerifySecretKeepsRefreshResultWhenPersistFails(t *testing.T) {
	old := refreshResultTTL
	refreshResultTTL = time.Millisecond
	t.Cleanup(func() { refreshResultTTL = old })
	dm, dao, _ := setupStoredToken(t, "vera", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(fmt.Errorf("database unavailable"))
	refreshTokenFn = func(context.Context, *Token) (*Token, error) { return refreshedToken("new-id-token"), nil }

	_, err := dm.VerifySecret(context.Background(), "vera", "Secret123")
	require.NoError(t, err)
	time.Sleep(50 * time.Millisecond)
	_, ok := refreshedTokens.Load("vera")
	assert.True(t, ok, "the database still holds the used refresh token, the result is the only copy of the new one")
}

func TestVerifySecretUsesTokenStoredBeforeItsRefreshStarts(t *testing.T) {
	// the request read the old token, then two refreshes on other core instances stored a newer one
	old, newer := encryptToken(t, expiredToken()), encryptToken(t, refreshedToken("newer-id-token"))
	dm, _, _ := setupStoredTokens(t, "will", old, newer)
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	}

	info, err := dm.VerifySecret(context.Background(), "will", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, "new-access", info.Subject)
	assert.Zero(t, calls, "a refresh token already used by another refresh must not be sent")
}

func TestVerifySecretAsksIdPAgainAfterSettingsChange(t *testing.T) {
	dm, dao, _ := setupStoredToken(t, "xena", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	calls := 0
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		calls++
		s, err := oidcSettingFn(context.Background())
		if err != nil || s.ClientID != testOIDCSetting.ClientID {
			return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
		}
		return refreshedToken("new-id-token"), nil
	}

	wrong := testOIDCSetting
	wrong.ClientID = "other-client"
	stubOIDCSetting(wrong)
	for range 2 {
		_, err := dm.VerifySecret(context.Background(), "xena", "Secret123")
		require.True(t, IsRefreshFailure(err))
	}
	require.Equal(t, 1, calls)
	stubOIDCSetting(testOIDCSetting)
	_, err := dm.VerifySecret(context.Background(), "xena", "Secret123")
	require.NoError(t, err, "a rejection of another client says nothing about the restored one")
}

func TestVerifySecretDoesNotRecordRejectionAcrossSettingsChange(t *testing.T) {
	dm, _, _ := setupStoredToken(t, "yuri", expiredToken())
	refreshTokenFn = func(context.Context, *Token) (*Token, error) {
		changed := testOIDCSetting
		changed.ClientID = "other-client"
		stubOIDCSetting(changed)
		return nil, &oauth2.RetrieveError{ErrorCode: "invalid_grant"}
	}
	_, err := dm.VerifySecret(context.Background(), "yuri", "Secret123")
	require.True(t, IsRefreshFailure(err))
	_, ok := rejectedTokens.Load("yuri")
	assert.False(t, ok)
}

func TestVerifySecretRefreshesWithUnstoredRefreshToken(t *testing.T) {
	dm, dao, _ := setupStoredToken(t, "zoe", expiredToken())
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(fmt.Errorf("database unavailable"))
	var sent []string
	refreshTokenFn = func(_ context.Context, tk *Token) (*Token, error) {
		sent = append(sent, tk.RefreshToken)
		next := refreshedToken("new-id-token")
		if len(sent) == 1 {
			next.Expiry = time.Now().Add(-time.Minute)
		}
		return next, nil
	}

	for range 2 {
		_, err := dm.VerifySecret(context.Background(), "zoe", "Secret123")
		require.NoError(t, err)
	}
	assert.Equal(t, []string{"old-refresh", "new-refresh"}, sent, "the refresh token in the database is already used")
}

// setupFailedStore refreshes the token of username while the database refuses the write, and returns a pointer to
// the ciphertext the database holds and whether it accepts writes.
func setupFailedStore(t *testing.T, username string) (*defaultManager, *atomic.Value, *atomic.Bool) {
	t.Helper()
	dm, _ := setupVerifySecret(t, username)
	encSecret, err := utils.ReversibleEncrypt("Secret123", testEncryptKey)
	require.NoError(t, err)
	var stored atomic.Value
	stored.Store(encryptToken(t, expiredToken()))
	var writable atomic.Bool
	dao := &daoMock.MetaDAO{}
	dao.On("GetByUsername", mock.Anything, username).Return(func(context.Context, string) *models.OIDCUser {
		return &models.OIDCUser{ID: 3, UserID: 3, Secret: encSecret, Token: stored.Load().(string)}
	}, nil)
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(func(_ context.Context, u *models.OIDCUser, _ ...string) error {
		if !writable.Load() {
			return fmt.Errorf("database unavailable")
		}
		stored.Store(u.Token)
		return nil
	})
	dao.On("ReplaceToken", mock.Anything, int64(3), mock.Anything, mock.Anything).
		Return(func(_ context.Context, _ int64, oldToken, newToken string) (bool, error) {
			if !writable.Load() {
				return false, fmt.Errorf("database unavailable")
			}
			return stored.CompareAndSwap(oldToken, newToken), nil
		})
	dm.metaDao = dao
	refreshTokenFn = func(context.Context, *Token) (*Token, error) { return refreshedToken("new-id-token"), nil }
	_, err = dm.VerifySecret(context.Background(), username, "Secret123")
	require.NoError(t, err)
	return dm, &stored, &writable
}

func TestVerifySecretStoresTokenAgainAfterFailedWrite(t *testing.T) {
	dm, stored, writable := setupFailedStore(t, "abel")
	writable.Store(true)
	_, err := dm.VerifySecret(context.Background(), "abel", "Secret123")
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		tk := decryptToken(stored.Load().(string), testEncryptKey)
		return tk != nil && tk.RefreshToken == "new-refresh"
	}, 5*time.Second, time.Millisecond)
}

func TestStoreAgainKeepsNewerStoredToken(t *testing.T) {
	dm, stored, writable := setupFailedStore(t, "bea")
	v, ok := refreshedTokens.Load("bea")
	require.True(t, ok)
	writable.Store(true)
	login := encryptToken(t, refreshedToken("login-id-token"))
	stored.Store(login)
	dm.storeAgain(context.Background(), "bea", v.(refreshResult))
	require.Eventually(t, func() bool {
		v, ok := refreshedTokens.Load("bea")
		return ok && v.(refreshResult).stored
	}, 5*time.Second, time.Millisecond)
	assert.Equal(t, login, stored.Load(), "a token stored by a UI login is newer than the failed write")
}

func TestVerifySecretRefreshesNewerExpiredToken(t *testing.T) {
	newer := expiredToken()
	newer.RefreshToken = "newer-refresh"
	dm, dao, _ := setupStoredTokens(t, "carl", encryptToken(t, expiredToken()), encryptToken(t, newer))
	dao.On("Update", mock.Anything, mock.Anything, "token").Return(nil)
	var sent []string
	refreshTokenFn = func(_ context.Context, tk *Token) (*Token, error) {
		sent = append(sent, tk.RefreshToken)
		return refreshedToken("new-id-token"), nil
	}
	_, err := dm.VerifySecret(context.Background(), "carl", "Secret123")
	require.NoError(t, err)
	assert.Equal(t, []string{"newer-refresh"}, sent)
}
