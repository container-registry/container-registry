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

package role

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common/rbac"
	"github.com/goharbor/harbor/src/controller/event/metadata/commonevent"
	"github.com/goharbor/harbor/src/controller/event/model"
	"github.com/goharbor/harbor/src/pkg/auditext/event"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	notifierevent "github.com/goharbor/harbor/src/pkg/notifier/event"
)

func TestRoleDescriptionFactsCarried(t *testing.T) {
	names := map[string]string{"5": "dev", "7": "ops"}
	r := &event.Resolver{
		ResourceType:      rbac.ResourceRole.String(),
		SucceedCodes:      []int{http.StatusCreated, http.StatusOK},
		ShouldResolveName: true,
		IDToNameFunc:      func(_ context.Context, id string) string { return names[id] },
		ResourceIDPattern: urlPattern,
	}
	resolve := func(method, id string) *model.CommonEvent {
		ce := &commonevent.Metadata{RequestMethod: method, RequestURL: "/api/v2.0/roles/" + id, ResponseCode: http.StatusOK}
		if method == http.MethodPost {
			ce.RequestURL, ce.ResponseLocation = "/api/v2.0/roles", "/api/v2.0/roles/"+id
		} else if method == http.MethodDelete {
			ce.ResourceName = names[id]
		}
		evt := &notifierevent.Event{}
		require.NoError(t, r.Resolve(ce, evt))
		return evt.Data.(*model.CommonEvent)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			a, b := resolve(method, "5"), resolve(method, "7")
			facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
		})
	}
}
