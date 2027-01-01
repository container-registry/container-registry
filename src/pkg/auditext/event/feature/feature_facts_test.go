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

package feature

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/event/metadata/commonevent"
	"github.com/goharbor/harbor/src/controller/event/model"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	"github.com/goharbor/harbor/src/pkg/notifier/event"
)

func TestFeatureDescriptionFactsCarried(t *testing.T) {
	resolve := func(feature, payload string) *model.CommonEvent {
		evt := &event.Event{}
		ce := &commonevent.Metadata{RequestMethod: http.MethodPut, RequestURL: "/api/v2.0/features/" + feature,
			RequestPayload: payload, ResponseCode: http.StatusOK}
		require.NoError(t, (&resolver{}).Resolve(ce, evt))
		return evt.Data.(*model.CommonEvent)
	}
	a, b := resolve("bookmarks", `{"enabled":true}`), resolve("linked_projects", `{"enabled":false}`)
	facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
	a, b = resolve("bookmarks", `{}`), resolve("linked_projects", `{}`)
	facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
}
