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

	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg"
	"github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/repository/model"
	"github.com/goharbor/harbor/src/pkg/tag"
	tagmodel "github.com/goharbor/harbor/src/pkg/tag/model/tag"
	htesting "github.com/goharbor/harbor/src/testing"
)

const deletedRepository = "library/delete-lock"

type deleteTestSuite struct {
	htesting.Suite
	repositoryID int64
}

func (s *deleteTestSuite) SetupTest() {
	var err error
	s.repositoryID, err = pkg.RepositoryMgr.Create(s.Context(), &model.RepoRecord{ProjectID: 1, Name: deletedRepository})
	s.Require().NoError(err)
	s.Require().NoError(s.store(s.Context(), "1.0"))
}

func (s *deleteTestSuite) TearDownTest() {
	s.ExecSQL("DELETE FROM tag WHERE repository_id = ?", s.repositoryID)
	s.ExecSQL("DELETE FROM artifact WHERE repository_id = ?", s.repositoryID)
	s.ExecSQL("DELETE FROM artifact_trash WHERE repository_name = ?", deletedRepository)
	s.ExecSQL("DELETE FROM repository WHERE repository_id = ?", s.repositoryID)
}

// store adds an artifact with one tag
func (s *deleteTestSuite) store(ctx context.Context, name string) error {
	id, err := pkg.ArtifactMgr.Create(ctx, &artifact.Artifact{
		ProjectID: 1, RepositoryID: s.repositoryID, RepositoryName: deletedRepository, Digest: s.DigestString(),
		Type: "IMAGE", MediaType: "application/vnd.oci.image.config.v1+json",
		ManifestMediaType: "application/vnd.oci.image.manifest.v1+json", PushTime: time.Now(),
	})
	if err != nil {
		return err
	}
	_, err = tag.Mgr.Create(ctx, &tagmodel.Tag{RepositoryID: s.repositoryID, ArtifactID: id, Name: name, PushTime: time.Now()})
	return err
}

func (s *deleteTestSuite) count(sql string, args ...any) (n int) {
	o, err := orm.FromContext(s.Context())
	s.Require().NoError(err)
	s.Require().NoError(o.Raw(sql, args...).QueryRow(&n))
	return n
}

// waitForBlockedDelete returns the database session of the delete once it waits for the
// repository row. The pattern is the statement of WithDeleteLock with any parameter.
func (s *deleteTestSuite) waitForBlockedDelete() (int, error) {
	var pid int
	if !s.Eventually(func() bool {
		pid = s.count(`SELECT COALESCE((SELECT pid FROM pg_stat_activity WHERE datname = current_database()
			AND wait_event_type = 'Lock'
			AND query LIKE 'SELECT repository_id FROM repository WHERE repository_id = %FOR UPDATE' LIMIT 1), 0)`)
		return pid != 0
	}, 10*time.Second, 10*time.Millisecond) {
		return 0, errors.New("the delete did not wait for the repository row")
	}
	return pid, nil
}

// The push has stored its artifact and bumped the repository, which holds the row until it commits.
func (s *deleteTestSuite) TestAnArtifactPushedDuringTheDeleteIsDeletedToo() {
	deleted := make(chan error, 1)
	var deletePID int
	s.Require().NoError(orm.WithTransaction(func(ctx context.Context) error {
		if err := s.store(ctx, "2.0"); err != nil {
			return err
		}
		if err := pkg.RepositoryMgr.Touch(ctx, s.repositoryID); err != nil {
			return err
		}
		go func() { deleted <- Ctl.Delete(s.Context(), s.repositoryID) }()
		var err error
		deletePID, err = s.waitForBlockedDelete()
		return err
	})(s.Context()))
	select {
	case err := <-deleted:
		s.Require().NoError(err)
	case <-time.After(30 * time.Second):
		// end the stuck delete, its locks would block the teardown
		s.ExecSQL("SELECT pg_terminate_backend(?)", deletePID)
		s.Require().Fail("the delete did not return within 30s of the push commit")
	}

	s.Zero(s.count("SELECT count(*) FROM repository WHERE repository_id = ?", s.repositoryID))
	s.Zero(s.count("SELECT count(*) FROM artifact WHERE repository_id = ?", s.repositoryID), "artifacts left behind")
	s.Zero(s.count("SELECT count(*) FROM tag WHERE repository_id = ?", s.repositoryID), "tags left behind")
	s.Equal(2, s.count("SELECT count(*) FROM artifact_trash WHERE repository_name = ?", deletedRepository), "garbage collection frees both")
}

func TestDeleteTestSuite(t *testing.T) {
	suite.Run(t, &deleteTestSuite{})
}
