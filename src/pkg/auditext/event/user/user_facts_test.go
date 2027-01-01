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

package user

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common/rbac"
	"github.com/goharbor/harbor/src/controller/event/metadata/commonevent"
	"github.com/goharbor/harbor/src/controller/event/model"
	"github.com/goharbor/harbor/src/pkg/auditext/event"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	notifierevent "github.com/goharbor/harbor/src/pkg/notifier/event"
)

func TestUserDescriptionFactsCarried(t *testing.T) {
	names := map[string]string{"5": "alice", "7": "bob"}
	r := &userEventResolver{Resolver: event.Resolver{
		ResourceType:      rbac.ResourceUser.String(),
		SucceedCodes:      []int{http.StatusCreated, http.StatusOK},
		ShouldResolveName: true,
		IDToNameFunc:      func(_ context.Context, id string) string { return names[id] },
		ResourceIDPattern: urlPattern,
	}}
	resolve := func(url string) *model.CommonEvent {
		evt := &notifierevent.Event{}
		require.NoError(t, r.Resolve(&commonevent.Metadata{RequestMethod: http.MethodPut, RequestURL: url, ResponseCode: http.StatusOK}, evt))
		return evt.Data.(*model.CommonEvent)
	}
	a, b := resolve("/api/v2.0/users/5/sysadmin"), resolve("/api/v2.0/users/7/password")
	assert.Equal(t, "update user with name: alice, add/remove user as system administrator", a.OperationDescription)
	assert.Equal(t, "update user with name: bob, change user password", b.OperationDescription)
	facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)

	a, b = resolve("/api/v2.0/users/5"), resolve("/api/v2.0/users/7")
	assert.Equal(t, "update user with name: alice", a.OperationDescription)
	facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
}
