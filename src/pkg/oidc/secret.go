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
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/sync/singleflight"

	"github.com/goharbor/harbor/src/common/models"
	"github.com/goharbor/harbor/src/common/utils"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/pkg/oidc/dao"
)

// SecretVerifyError wraps the different errors happened when verifying a secret for OIDC user.  When seeing this error,
// the caller should consider this an authentication error.
type SecretVerifyError struct {
	cause error
}

func (se *SecretVerifyError) Error() string {
	return fmt.Sprintf("failed to verify the secret: %v", se.cause)
}

func (se *SecretVerifyError) Unwrap() error {
	return se.cause
}

func verifyError(err error) error {
	return &SecretVerifyError{err}
}

var (
	errRefreshFailed = errors.New("failed to refresh token")
	errTokenRejected = fmt.Errorf("%w, the IdP rejected the refresh token", errRefreshFailed)
)

// IsRefreshFailure reports whether the secret was rejected because its token could not be refreshed, that
// failure is already logged once per user by VerifySecret.
func IsRefreshFailure(err error) bool {
	return errors.Is(err, errRefreshFailed)
}

// SecretManager is the interface for store and verify the secret
type SecretManager interface {
	// VerifySecret verifies the secret and the token associated with it, it refreshes the token in the DB if it's
	// refreshed during the verification.
	VerifySecret(ctx context.Context, username string, secret string) (*UserInfo, error)
}

type keyGetter struct {
	sync.RWMutex
	key string
}

func (kg *keyGetter) encryptKey() (string, error) {
	kg.RLock()
	if kg.key == "" {
		kg.RUnlock()
		kg.Lock()
		defer kg.Unlock()
		if kg.key == "" {
			k, err := config.SecretKey()
			if err != nil {
				return "", err
			}
			kg.key = k
		}
	} else {
		defer kg.RUnlock()
	}
	return kg.key, nil
}

var keyLoader = &keyGetter{}

type defaultManager struct {
	metaDao dao.MetaDAO
}

var m SecretManager = &defaultManager{
	metaDao: dao.NewMetaDao(),
}

// VerifySecret verifies the secret and the token associated with it, it refreshes the token in the DB if it's
// refreshed during the verification.  It returns a populated user model based on the ID token associated with the secret.
func (dm *defaultManager) VerifySecret(ctx context.Context, username string, secret string) (*UserInfo, error) {
	log.Debugf("Verifying the secret for user: %s", username)
	oidcUser, err := dm.metaDao.GetByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to get oidc user info, error: %v", err)
	}
	if oidcUser == nil {
		return nil, fmt.Errorf("user is not onboarded as OIDC user, username: %s", username)
	}
	key, err := keyLoader.encryptKey()
	if err != nil {
		return nil, fmt.Errorf("failed to load the key for encryption/decryption： %v", err)
	}
	plainSecret, err := utils.ReversibleDecrypt(oidcUser.Secret, key)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt secret from DB: %v", err)
	}
	if subtle.ConstantTimeCompare([]byte(secret), []byte(plainSecret)) != 1 {
		return nil, verifyError(fmt.Errorf("secret mismatch, username: %s", username))
	}
	tokenStr, err := utils.ReversibleDecrypt(oidcUser.Token, key)
	if err != nil {
		return nil, verifyError(err)
	}
	token := &Token{}
	err = json.Unmarshal(([]byte)(tokenStr), token)
	if err != nil {
		return nil, verifyError(err)
	}
	if !token.Valid() {
		if token, err = dm.refresh(ctx, username, oidcUser, token, key); err != nil {
			return nil, err
		}
	}
	info, err := userInfoFromTokenFn(ctx, token)
	if err != nil {
		return nil, verifyError(err)
	}
	return info, nil
}

// refresh returns a fresh token for the user.  Concurrent requests holding the same stored token share one
// refresh, and a stored token whose refresh token the IdP rejected is not sent to the IdP again.
func (dm *defaultManager) refresh(ctx context.Context, username string, oidcUser *models.OIDCUser, token *Token, key string) (*Token, error) {
	// the stored ciphertext is part of the key: a request that read a newer token must not get the result for an older one
	ch := refreshGroup.DoChan(username+"\x00"+oidcUser.Token, func() (any, error) {
		// a canceled request must not fail the requests sharing its refresh
		dctx := context.WithoutCancel(ctx)
		// checked inside the flight: a request that read the token while an earlier flight for it ran starts a
		// new flight after it, and must not send the refresh token that flight already used or saw rejected
		from := sha256.Sum256([]byte(oidcUser.Token))
		if v, ok := rejectedTokens.Load(username); ok {
			r := v.(rejection)
			if time.Since(r.at) >= rejectionTTL {
				rejectedTokens.CompareAndDelete(username, v)
			} else if settings, ok := settingsDigest(dctx); ok && r.token == from && r.settings == settings {
				return nil, rejectedError(username, r.cause)
			}
		}
		newest := token
		if v, ok := refreshedTokens.Load(username); ok {
			if r := v.(refreshResult); r.from == from {
				if t := decryptToken(r.to, key); t != nil {
					if t.Valid() {
						if !r.stored {
							dm.storeAgain(dctx, username, r)
						}
						return t, nil
					}
					// the refresh token in the database was used to get this one
					newest = t
				}
			}
		}
		// another core instance may have refreshed and stored a newer token since this request read it, its
		// refresh token is then already used
		rctx, cancel := context.WithTimeout(dctx, persistTimeout)
		u, t := dm.newerToken(rctx, username, oidcUser.Token, key)
		cancel()
		if t != nil {
			if t.Valid() {
				return t, nil
			}
			return dm.refresh(dctx, username, u, t, key)
		}
		return dm.refreshAndStore(dctx, username, oidcUser, newest, key)
	})
	var res singleflight.Result
	select {
	case res = <-ch:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if res.Err == nil {
		return res.Val.(*Token), nil
	}
	// each request re-reads on its own: another core instance may have stored a newer token after the read
	// done for the request that ran the refresh
	if errors.Is(res.Err, errTokenRejected) {
		if _, t := dm.newerToken(ctx, username, oidcUser.Token, key); t != nil && t.Valid() {
			return t, nil
		}
	}
	warnRefreshFailure(username, res.Err)
	return nil, res.Err
}

func (dm *defaultManager) refreshAndStore(ctx context.Context, username string, oidcUser *models.OIDCUser, token *Token, key string) (*Token, error) {
	log.Debug("Refreshing token")
	from := sha256.Sum256([]byte(oidcUser.Token))
	settings, hasSettings := settingsDigest(ctx)
	// the OIDC HTTP client has no timeout, a hung IdP would otherwise hold every later request of the user
	rctx, cancel := context.WithTimeout(ctx, refreshTimeout)
	refreshed, err := retryTransient(rctx, func() (*Token, error) { return refreshTokenFn(rctx, token) })
	cancel()
	if err != nil {
		if isTokenRejected(err) {
			// settings changed during the refresh leave open which ones the IdP rejected
			if cur, ok := settingsDigest(ctx); ok && hasSettings && cur == settings {
				rejectedTokens.Store(username, rejection{token: from, settings: settings, at: time.Now(), cause: err.Error()})
			}
			return nil, rejectedError(username, err.Error())
		}
		return nil, verifyError(fmt.Errorf("%w, username: %s, error: %v", errRefreshFailed, username, err))
	}
	refreshFailures.Delete(username)
	rejectedTokens.Delete(username)
	// a refresh response may omit the ID token, keep the previous one
	if refreshed.RawIDToken == "" {
		refreshed.RawIDToken, refreshed.IDTokenRetained = token.RawIDToken, true
	}
	tb, err := json.Marshal(refreshed)
	if err != nil {
		return nil, fmt.Errorf("failed to encode the refreshed token, error: %v", err)
	}
	encToken, _ := utils.ReversibleEncrypt(string(tb), key)
	result := refreshResult{from: from, to: encToken}
	refreshedTokens.Store(username, result)
	oidcUser.Token = encToken
	// the shared refresh runs without the request deadline, a stalled database would hold it open
	uctx, cancel := context.WithTimeout(ctx, persistTimeout)
	defer cancel()
	// only updates the token column of the record
	if err := dm.metaDao.Update(uctx, oidcUser, "token"); err != nil {
		// the result stays and is stored by a later request: it is the only copy of the new refresh token
		log.Errorf("Failed to persist token, user id: %d, error: %v", oidcUser.UserID, err)
		return refreshed, nil
	}
	markStored(username, result)
	log.Debug("Token refreshed and persisted")
	return refreshed, nil
}

// storeAgain writes a refresh result whose first write failed, in the background so that a stalled database does
// not hold up the request.
func (dm *defaultManager) storeAgain(ctx context.Context, username string, r refreshResult) {
	storeGroup.DoChan(username, func() (any, error) {
		ctx, cancel := context.WithTimeout(ctx, persistTimeout)
		defer cancel()
		u, err := dm.metaDao.GetByUsername(ctx, username)
		if err != nil || u == nil {
			return nil, err
		}
		// a token stored meanwhile, by a UI login or another core instance, is newer than the result
		if sha256.Sum256([]byte(u.Token)) == r.from {
			if _, err := dm.metaDao.ReplaceToken(ctx, u.ID, u.Token, r.to); err != nil {
				log.Debugf("Failed to persist token again, user id: %d, error: %v", u.UserID, err)
				return nil, err
			}
		}
		markStored(username, r)
		return true, nil
	})
}

// markStored schedules the removal of a stored result: only requests that read the replaced token before the
// write still need it.
func markStored(username string, r refreshResult) {
	stored := r
	stored.stored = true
	if refreshedTokens.CompareAndSwap(username, r, stored) {
		time.AfterFunc(refreshResultTTL, func() { refreshedTokens.CompareAndDelete(username, stored) })
	}
}

// settingsDigest identifies the IdP and the client a refresh token is sent with.
func settingsDigest(ctx context.Context) ([sha256.Size]byte, bool) {
	s, err := oidcSettingFn(ctx)
	if err != nil {
		return [sha256.Size]byte{}, false
	}
	return sha256.Sum256([]byte(s.Endpoint + "\x00" + s.ClientID + "\x00" + s.ClientSecret)), true
}

func rejectedError(username, cause string) error {
	return verifyError(fmt.Errorf("%w, username: %s, error: %s", errTokenRejected, username, cause))
}

// retryTransient repeats a token request once when the IdP could not be reached or its gateway failed.  Resending
// the refresh token or code is no riskier than not retrying: the answer to a request that did reach the IdP is
// lost either way, and with it the new token.
func retryTransient[T any](ctx context.Context, request func() (*T, error)) (*T, error) {
	token, err := request()
	if err == nil || !isTransient(err) {
		return token, err
	}
	t := time.NewTimer(refreshRetryDelay)
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
		return nil, err
	}
	return request()
}

func isTransient(err error) bool {
	var re *oauth2.RetrieveError
	if errors.As(err, &re) {
		if re.Response == nil {
			return false
		}
		switch re.Response.StatusCode {
		case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
			return true
		}
		return false
	}
	var ne net.Error
	return errors.As(err, &ne)
}

// isTokenRejected reports whether the IdP answered that the refresh token itself is no longer valid.  Dex
// answers an expired or already used refresh token with invalid_request instead of invalid_grant; other
// invalid_request answers, such as fosite's for concurrent refreshes, may succeed on a retry.
func isTokenRejected(err error) bool {
	var re *oauth2.RetrieveError
	// x/oauth2 parses the error code of any status, a 5xx carrying one is still an IdP failure
	if !errors.As(err, &re) || re.Response != nil && re.Response.StatusCode >= http.StatusInternalServerError {
		return false
	}
	switch re.ErrorCode {
	case "invalid_grant":
		return true
	case "invalid_request":
		return re.ErrorDescription == "Refresh token expired." ||
			re.ErrorDescription == "Refresh token is invalid or has already been claimed by another client."
	}
	return false
}

// newerToken re-reads the user and returns it with its token when that is no longer oldToken: another request or
// core instance stored a newer one, which may itself have expired.
func (dm *defaultManager) newerToken(ctx context.Context, username, oldToken, key string) (*models.OIDCUser, *Token) {
	u, err := dm.metaDao.GetByUsername(ctx, username)
	if err != nil || u == nil || u.Token == oldToken {
		return nil, nil
	}
	return u, decryptToken(u.Token, key)
}

func decryptToken(enc, key string) *Token {
	tokenStr, err := utils.ReversibleDecrypt(enc, key)
	if err != nil {
		return nil
	}
	t := &Token{}
	if err := json.Unmarshal([]byte(tokenStr), t); err != nil {
		return nil
	}
	return t
}

var (
	refreshTokenFn      = refreshToken
	userInfoFromTokenFn = UserInfoFromToken
	// refreshFailures records the users whose token refresh failed, so the failure is logged once per user
	// instead of once per request.  An entry is removed when a refresh for that user succeeds.
	refreshFailures sync.Map
	// rejectedTokens maps a username to the rejection of its stored token: the IdP answered its refresh token
	// with invalid_grant.  That answer is final for the token, so it is not sent again before rejectionTTL
	// passes; a UI login stores a new token and so a new ciphertext, which is refreshed normally.  The TTL
	// lets a user recover without a UI login when the rejection came from a temporary IdP misconfiguration,
	// and changed OIDC settings void it at once: another client or IdP answers for itself.
	rejectedTokens sync.Map
	rejectionTTL   = 15 * time.Minute
	// refreshedTokens maps a username to the last successful refresh: the stored token ciphertext it replaced
	// and the encrypted token it stored.  A request that read the replaced ciphertext before the refresh
	// finished gets the stored token instead of sending a refresh token the IdP may already have rotated.
	// Entries are encrypted like the database column and dropped refreshResultTTL after the token was stored.
	// When storing it failed, the entry stays and later requests write it again.
	refreshedTokens   sync.Map
	refreshGroup      singleflight.Group
	storeGroup        singleflight.Group
	refreshTimeout    = 30 * time.Second
	refreshRetryDelay = 500 * time.Millisecond
	refreshResultTTL  = time.Minute
	persistTimeout    = 30 * time.Second
)

// rejection and refreshResult hold sha256 digests of the stored token ciphertexts they compare against, not the
// ciphertexts, which carry the ID token and can be several kilobytes.
type rejection struct {
	token    [sha256.Size]byte
	settings [sha256.Size]byte
	at       time.Time
	cause    string
}

type refreshResult struct {
	from   [sha256.Size]byte
	to     string
	stored bool
}

func warnRefreshFailure(username string, err error) {
	if _, logged := refreshFailures.LoadOrStore(username, struct{}{}); logged {
		log.Debugf("Failed to refresh the OIDC token, username: %s, error: %v", username, err)
		return
	}
	if errors.Is(err, errTokenRejected) {
		log.Warningf("Failed to refresh the OIDC token, the CLI secret is rejected until the user logs in to the UI again, the IdP is asked again after %s, username: %s, error: %v", rejectionTTL, username, err)
		return
	}
	log.Warningf("Failed to refresh the OIDC token, the CLI secret is rejected until a refresh succeeds, username: %s, error: %v", username, err)
}

// VerifySecret calls the manager to verify the secret.
func VerifySecret(ctx context.Context, name string, secret string) (*UserInfo, error) {
	return m.VerifySecret(ctx, name, secret)
}
