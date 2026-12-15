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

package member

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/event/metadata/commonevent"
	"github.com/goharbor/harbor/src/controller/event/model"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	"github.com/goharbor/harbor/src/pkg/notifier/event"
)

func TestMemberDescriptionFactsCarried(t *testing.T) {
	defer stubLookups()()
	resolve := func(ce *commonevent.Metadata) *model.CommonEvent {
		evt := &event.Event{}
		require.NoError(t, (&resolver{}).Resolve(ce, evt))
		return evt.Data.(*model.CommonEvent)
	}
	tests := map[string]func(project, member, preResolved string) *commonevent.Metadata{
		"create": func(project, member, _ string) *commonevent.Metadata {
			return &commonevent.Metadata{RequestMethod: http.MethodPost, ResponseCode: http.StatusCreated,
				RequestURL: "/api/v2.0/projects/" + project + "/members", ResponseLocation: "/api/v2.0/projects/" + project + "/members/" + member}
		},
		"update": func(project, member, _ string) *commonevent.Metadata {
			return &commonevent.Metadata{RequestMethod: http.MethodPut, ResponseCode: http.StatusOK,
				RequestURL: "/api/v2.0/projects/" + project + "/members/" + member}
		},
		"delete": func(project, member, preResolved string) *commonevent.Metadata {
			return &commonevent.Metadata{RequestMethod: http.MethodDelete, ResponseCode: http.StatusOK,
				RequestURL: "/api/v2.0/projects/" + project + "/members/" + member, ResourceName: preResolved}
		},
	}
	for name, metadata := range tests {
		t.Run(name, func(t *testing.T) {
			a, b := resolve(metadata("1", "10", "g:developers")), resolve(metadata("team-b", "20", "u:testuser"))
			facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
		})
	}
}
