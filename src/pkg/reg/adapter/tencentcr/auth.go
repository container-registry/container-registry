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

package tencentcr

import (
	"net/http"
	"strings"
	"sync"
	"time"

	tcr "github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/tcr/v20190924"

	"github.com/goharbor/harbor/src/common/http/modifier"
	"github.com/goharbor/harbor/src/lib/log"
)

// Credential ...
type Credential modifier.Modifier

var _ Credential = &qcloudAuthCredential{}

func (q *qcloudAuthCredential) Modify(r *http.Request) (err error) {
	q.mu.Lock()
	tokener, valid := q.cacheTokener, q.isCacheTokenValid()
	q.mu.Unlock()
	if !valid {
		var expiredAt time.Time
		tokener, expiredAt, err = q.getTempInstanceToken()
		log.Debugf("qcloudAuthCredential.Modify.isCacheTokenValid.updateToken=%s, err=%v", expiredAt, err)
		if err != nil {
			return
		}
		q.mu.Lock()
		q.cacheTokener, q.cacheTokenExpiredAt = tokener, expiredAt
		q.mu.Unlock()
	}
	r.SetBasicAuth(tokener.username, tokener.token)
	log.Debugf("[qcloudAuthCredential.Modify]Host: %v", r.Host)
	return
}

func (q *qcloudAuthCredential) isCacheTokenValid() (ok bool) {
	if q.cacheTokenExpiredAt.IsZero() {
		return
	}
	if q.cacheTokener == nil {
		return
	}
	if time.Now().After(q.cacheTokenExpiredAt) {
		return
	}
	return true
}

// Implements interface Credential
type qcloudAuthCredential struct {
	mu                  sync.Mutex // guards the cached credential, not held during the API call
	registryID          *string
	client              *tcr.Client
	cacheTokener        *temporaryTokener
	cacheTokenExpiredAt time.Time
}

type temporaryTokener struct {
	username string
	token    string
}

// NewAuth ...
func NewAuth(registryID *string, client *tcr.Client) Credential {
	return &qcloudAuthCredential{
		registryID:   registryID,
		client:       client,
		cacheTokener: &temporaryTokener{},
	}
}

func (q *qcloudAuthCredential) getTempInstanceToken() (tokener *temporaryTokener, expiredAt time.Time, err error) {
	var req = tcr.NewCreateInstanceTokenRequest()
	req.RegistryId = q.registryID
	var resp *tcr.CreateInstanceTokenResponse
	resp, err = q.client.CreateInstanceToken(req)
	if err != nil {
		return
	}

	tokener = &temporaryTokener{*resp.Response.Username, *resp.Response.Token}
	expiredAt = time.Unix(*resp.Response.ExpTime/1e3, *resp.Response.ExpTime%1e3)
	log.Debugf("[qcloudAuthCredential.getTempInstanceToken]Update temp token for user=%s, cacheTokenExpiredAt=%s, unix=%v", tokener.username,
		expiredAt.UTC().String(), *resp.Response.ExpTime)

	return
}

func isSecretID(key string) (ok bool) {
	return strings.Index(key, "AKID") == 0 || strings.Index(key, "IKID") == 0
}
