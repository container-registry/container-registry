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

package registry

import (
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/pkg/reg/model"
	"github.com/goharbor/harbor/src/testing/mock"
)

// The manager keeps a credential only with an access ID, so create and update refuse a secret alone.
func (r *registryTestSuite) TestChartRepositorySecretNeedsAnAccessID() {
	alone := func() *model.Registry {
		return &model.Registry{Name: "charts", Type: model.RegistryTypeHelmRepository, URL: "https://charts.example.com",
			Credential: &model.Credential{AccessSecret: "secret"}}
	}
	_, err := r.ctl.Create(nil, alone())
	r.True(errors.IsErr(err, errors.BadRequestCode), "create: %v", err)
	r.ErrorContains(err, "a secret needs an access ID")
	// an update that removes the ID of a stored login leaves the secret alone
	removed := alone()
	removed.Credential.AccessKey = ""
	err = r.ctl.Update(nil, removed, "AccessKey")
	r.True(errors.IsErr(err, errors.BadRequestCode), "update: %v", err)
	r.ErrorContains(err, "a secret needs an access ID")
	r.regMgr.AssertNotCalled(r.T(), "Create", mock.Anything, mock.Anything)
	r.regMgr.AssertNotCalled(r.T(), "Update", mock.Anything, mock.Anything, mock.Anything)
}
