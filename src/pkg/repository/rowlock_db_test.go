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

package repository

import (
	"context"
	"testing"
	"time"

	beegoorm "github.com/beego/beego/v2/client/orm"
	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg/repository/model"
	htesting "github.com/goharbor/harbor/src/testing"
)

type deleteLockTestSuite struct {
	htesting.Suite
	id int64
}

func TestDeleteLockTestSuite(t *testing.T) { suite.Run(t, &deleteLockTestSuite{}) }

func (s *deleteLockTestSuite) SetupTest() {
	var err error
	s.id, err = New().Create(s.Context(), &model.RepoRecord{ProjectID: 1, Name: "library/delete-lock-wait"})
	s.Require().NoError(err)
}

func (s *deleteLockTestSuite) TearDownTest() {
	s.ExecSQL("DELETE FROM repository WHERE repository_id = ?", s.id)
}

// push begins a push that holds the repository until the returned transaction ends
func (s *deleteLockTestSuite) push() beegoorm.TxOrmer {
	tx, err := beegoorm.NewOrm().Begin()
	s.Require().NoError(err)
	s.Require().NoError(New().HoldForPush(orm.NewContext(s.Context(), tx), s.id))
	return tx
}

// Each push starts before the one before it ends, so the repository is never free.
func (s *deleteLockTestSuite) TestDeleteGivesUpWhilePushesOverlap() {
	defer func(d time.Duration) { deleteLockWait = d }(deleteLockWait)
	deleteLockWait = 500 * time.Millisecond

	deleted := make(chan error, 1)
	current := s.push()
	go func() {
		deleted <- WithDeleteLock(s.Context(), s.id, func(context.Context) error { return nil })
	}()
	for range 50 {
		next := s.push()
		s.Require().NoError(current.Commit())
		current = next
		select {
		case err := <-deleted:
			s.Require().NoError(current.Commit())
			s.True(errors.IsConflictErr(err), "got %v", err)
			s.Contains(err.Error(), "images are being pushed to the repository")
			s.NotContains(err.Error(), "SQLSTATE")
			s.NotContains(err.Error(), "ERROR:")
			return
		case <-time.After(100 * time.Millisecond):
		}
	}
	s.Require().NoError(current.Commit())
	<-deleted
	s.Fail("the delete waited as long as pushes went on")
}

func (s *deleteLockTestSuite) TestTheLimitEndsWithTheWait() {
	timeout := func(ctx context.Context) (v string) {
		o, err := orm.FromContext(ctx)
		s.Require().NoError(err)
		s.Require().NoError(o.Raw("SELECT current_setting('statement_timeout')").QueryRow(&v))
		return v
	}
	before := timeout(s.Context())
	s.NoError(WithDeleteLock(s.Context(), s.id, func(ctx context.Context) error {
		s.Equal(before, timeout(ctx), "the delete itself is not limited")
		return nil
	}))
}
