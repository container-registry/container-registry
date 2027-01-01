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

package aliacr

import (
	"errors"
	"net/http"
	"sync"
	"time"

	"github.com/goharbor/harbor/src/common/http/modifier"
	"github.com/goharbor/harbor/src/lib/log"
)

// Credential ...
type Credential modifier.Modifier

// Implements interface Credential
type aliyunAuthCredential struct {
	mu                  sync.Mutex // guards the cached credential, not held during the API call
	acrAPI              openapi
	cacheToken          *registryTemporaryToken
	cacheTokenExpiredAt time.Time
}

type registryTemporaryToken struct {
	user     string
	password string
}

var _ Credential = &aliyunAuthCredential{}

// NewAuth will get a temporary docker registry username and password via aliyun cr service API.
func NewAuth(acrAPI openapi) Credential {
	return &aliyunAuthCredential{
		acrAPI:     acrAPI,
		cacheToken: &registryTemporaryToken{},
	}
}

func (a *aliyunAuthCredential) Modify(r *http.Request) (err error) {
	a.mu.Lock()
	token, valid := a.cacheToken, a.isCacheTokenValid()
	a.mu.Unlock()
	if !valid {
		log.Debugf("[aliyunAuthCredential.Modify.updateToken]Host: %s\n", r.Host)
		if a.acrAPI == nil {
			return errors.New("acr api is nil")
		}
		v, err := a.acrAPI.GetAuthorizationToken()
		if err != nil {
			return err
		}
		token = &registryTemporaryToken{user: v.user, password: v.password}
		a.mu.Lock()
		a.cacheToken, a.cacheTokenExpiredAt = token, v.expiresAt
		a.mu.Unlock()
	} else {
		log.Debug("[aliyunAuthCredential] USE CACHE TOKEN!!!")
	}

	r.SetBasicAuth(token.user, token.password)
	return
}

func (a *aliyunAuthCredential) isCacheTokenValid() bool {
	if a.cacheTokenExpiredAt.IsZero() {
		return false
	}
	if a.cacheToken == nil {
		return false
	}
	if time.Now().After(a.cacheTokenExpiredAt) {
		return false
	}

	return true
}
