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

package project

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/controller/event/metadata/commonevent"
	"github.com/goharbor/harbor/src/controller/event/model"
	"github.com/goharbor/harbor/src/controller/project"
	"github.com/goharbor/harbor/src/pkg/auditext/fact/facttest"
	"github.com/goharbor/harbor/src/pkg/notifier/event"
	proModels "github.com/goharbor/harbor/src/pkg/project/models"
	mockproject "github.com/goharbor/harbor/src/testing/controller/project"
	ormtesting "github.com/goharbor/harbor/src/testing/lib/orm"
)

func TestProjectDescriptionFactsCarried(t *testing.T) {
	ormtesting.RegisterLimitedPool(t, 2)
	mockCtrl := &mockproject.Controller{}
	oldCtrl := project.Ctl
	project.Ctl = mockCtrl
	defer func() { project.Ctl = oldCtrl }()
	mockCtrl.On("Get", mock.Anything, int64(1)).Return(&proModels.Project{ProjectID: 1, Name: "library"}, nil)
	mockCtrl.On("Get", mock.Anything, int64(2)).Return(&proModels.Project{ProjectID: 2, Name: "team-b"}, nil)

	resolve := func(url string) *model.CommonEvent {
		evt := &event.Event{}
		ce := &commonevent.Metadata{Ctx: context.Background(), RequestURL: url, RequestMethod: http.MethodPut, ResponseCode: http.StatusOK}
		require.NoError(t, (&resolver{}).Resolve(ce, evt))
		return evt.Data.(*model.CommonEvent)
	}
	a, b := resolve("/api/v2.0/projects/1"), resolve("/api/v2.0/projects/2")
	facttest.AssertCarried(t, a.OperationDescription, a.OperationFacts, b.OperationDescription, b.OperationFacts)
}
