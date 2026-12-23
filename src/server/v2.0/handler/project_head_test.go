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

package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-openapi/runtime"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common"
	commonmodels "github.com/goharbor/harbor/src/common/models"
	"github.com/goharbor/harbor/src/common/rbac"
	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/security/local"
	securityrobot "github.com/goharbor/harbor/src/common/security/robot"
	projectcontroller "github.com/goharbor/harbor/src/controller/project"
	robotcontroller "github.com/goharbor/harbor/src/controller/robot"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/permission/types"
	projectmodel "github.com/goharbor/harbor/src/pkg/project/models"
	robotmodel "github.com/goharbor/harbor/src/pkg/robot/model"
	operation "github.com/goharbor/harbor/src/server/v2.0/restapi/operations/project"
	testproject "github.com/goharbor/harbor/src/testing/controller/project"
)

func TestHeadProject(t *testing.T) {
	member := &commonmodels.User{UserID: 2, Username: "member"}
	outsider := &commonmodels.User{UserID: 3, Username: "outsider"}
	private := &projectmodel.Project{ProjectID: 1, Name: "private"}
	public := &projectmodel.Project{ProjectID: 2, Name: "public", Metadata: map[string]string{projectmodel.ProMetaPublic: "true"}}

	ctl := &testproject.Controller{}
	for _, p := range []*projectmodel.Project{private, public} {
		ctl.On("GetByName", mock.Anything, p.Name).Return(p, nil)
		ctl.On("Get", mock.Anything, p.ProjectID, mock.Anything).Return(p, nil)
		ctl.On("ListRoles", mock.Anything, p.ProjectID, outsider).Return([]int{}, nil)
	}
	ctl.On("ListRoles", mock.Anything, private.ProjectID, member).Return([]int{common.RoleGuest}, nil)
	ctl.On("GetByName", mock.Anything, "missing").
		Return(nil, errors.NotFoundError(nil).WithMessage("project missing not found"))

	previous := projectcontroller.Ctl
	projectcontroller.Ctl = ctl
	t.Cleanup(func() { projectcontroller.Ctl = previous })

	user := func(u *commonmodels.User) security.Context { return local.NewSecurityContext(u) }
	robot := func(resource rbac.Resource, action rbac.Action) security.Context {
		return securityrobot.NewSecurityContext(&robotcontroller.Robot{
			Robot: robotmodel.Robot{Name: "robot$private+ci", ProjectID: private.ProjectID},
			Level: robotcontroller.LEVELPROJECT,
			Permissions: []*robotcontroller.Permission{{
				Scope: "/project/1", Kind: robotcontroller.LEVELPROJECT, Namespace: private.Name,
				Access: []*types.Policy{{Resource: resource, Action: action}},
			}},
		})
	}
	notFound := func(name string) string {
		return `{"errors":[{"code":"NOT_FOUND","message":"project ` + name + ` not found"}]}`
	}
	unauthorized := `{"errors":[{"code":"UNAUTHORIZED","message":"unauthorized"}]}`

	for _, tc := range []struct {
		name    string
		sc      security.Context
		project string
		code    int
		body    string
	}{
		{"missing", user(outsider), "missing", http.StatusNotFound, notFound("missing")},
		{"private without access", user(outsider), "private", http.StatusNotFound, notFound("private")},
		{"private as member", user(member), "private", http.StatusOK, ""},
		{"private as system admin", user(&commonmodels.User{UserID: 3, Username: "outsider", SysAdminFlag: true}), "private", http.StatusOK, ""},
		{"private as robot with project read", robot(rbac.ResourceProject, rbac.ActionRead), "private", http.StatusOK, ""},
		{"private as robot without project read", robot(rbac.ResourceRepository, rbac.ActionPull), "private", http.StatusNotFound, notFound("private")},
		{"public without membership", user(outsider), "public", http.StatusOK, ""},
		{"missing anonymous", user(nil), "missing", http.StatusUnauthorized, unauthorized},
		{"private anonymous", user(nil), "private", http.StatusUnauthorized, unauthorized},
		{"public anonymous", user(nil), "public", http.StatusUnauthorized, unauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			api := &projectAPI{projectCtl: ctl}
			api.HeadProject(security.NewContext(context.Background(), tc.sc), operation.HeadProjectParams{ProjectName: tc.project}).
				WriteResponse(rec, runtime.JSONProducer())
			require.Equal(t, tc.code, rec.Code)
			if tc.body == "" {
				require.Empty(t, rec.Body.String())
			} else {
				require.JSONEq(t, tc.body, rec.Body.String())
			}
		})
	}
}
