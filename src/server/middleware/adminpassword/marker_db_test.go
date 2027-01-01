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

//go:build db

package adminpassword

import (
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg/user"
	htesting "github.com/goharbor/harbor/src/testing"
)

type markerSuite struct {
	htesting.Suite
	password, salt, version string
}

func (s *markerSuite) SetupSuite() {
	s.Suite.SetupSuite()
	o, err := orm.FromContext(orm.Context())
	s.Require().NoError(err)
	s.Require().NoError(o.Raw("SELECT password, COALESCE(salt, ''), password_version FROM harbor_user WHERE user_id = 1").
		QueryRow(&s.password, &s.salt, &s.version))
}

func (s *markerSuite) TearDownSuite() {
	s.exec("DELETE FROM properties WHERE k = ?", newInstallKey)
	s.exec("UPDATE harbor_user SET password = ?, salt = ?, password_version = ? WHERE user_id = 1", s.password, s.salt, s.version)
}

func (s *markerSuite) exec(sql string, args ...any) {
	o, err := orm.FromContext(orm.Context())
	s.Require().NoError(err)
	_, err = o.Raw(sql, args...).Exec()
	s.Require().NoError(err)
}

// SetupTest leaves both rows as the migrations do on an empty database.
func (s *markerSuite) SetupTest() {
	s.exec("DELETE FROM properties WHERE k = ?", newInstallKey)
	s.exec("UPDATE harbor_user SET password = '', salt = NULL WHERE user_id IN (1, 2)")
}

func (s *markerSuite) marked() bool {
	marked, err := isNewInstall(orm.Context())
	s.Require().NoError(err)
	return marked
}

func (s *markerSuite) TestNewDatabase() {
	s.False(s.marked())
	s.Require().NoError(MarkNewInstall(orm.Context()))
	s.Require().NoError(MarkNewInstall(orm.Context()))
	s.True(s.marked())

	s.Require().NoError(user.Mgr.UpdatePassword(orm.Context(), adminUserID, DefaultPassword))
	s.Require().NoError(MarkNewInstall(orm.Context()))
	s.True(s.marked())
}

func (s *markerSuite) TestExistingDatabase() {
	s.Require().NoError(user.Mgr.UpdatePassword(orm.Context(), adminUserID, DefaultPassword))
	for range 2 {
		s.Require().NoError(MarkNewInstall(orm.Context()))
		s.False(s.marked())
	}
}

func (s *markerSuite) TestExistingDatabaseWithPasswordClearedBySQL() {
	s.Require().NoError(user.Mgr.UpdatePassword(orm.Context(), adminUserID, DefaultPassword))
	s.exec("UPDATE harbor_user SET password = '', salt = '' WHERE user_id = 1")
	s.Require().NoError(MarkNewInstall(orm.Context()))
	s.False(s.marked())
}

func TestMarker(t *testing.T) {
	suite.Run(t, new(markerSuite))
}
