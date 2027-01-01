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

package artifact

import (
	"context"
	"testing"

	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/pkg"
	"github.com/goharbor/harbor/src/pkg/artifact"
	"github.com/goharbor/harbor/src/pkg/repository/model"
	htesting "github.com/goharbor/harbor/src/testing"
)

const pushedRepository = "library/push-hold"

type ensureTestSuite struct {
	htesting.Suite
	ctl          *controller
	repositoryID int64
}

func TestEnsureTestSuite(t *testing.T) { suite.Run(t, &ensureTestSuite{}) }

func (s *ensureTestSuite) SetupTest() {
	s.ctl = NewController().(*controller)
	// the real one reads the manifest from the registry
	s.ctl.abstractor = stubAbstractor{fn: func(_ context.Context, art *artifact.Artifact) error {
		art.MediaType, art.ManifestMediaType = "application/vnd.oci.image.config.v1+json", "application/vnd.oci.image.manifest.v1+json"
		return nil
	}}
	var err error
	s.repositoryID, err = pkg.RepositoryMgr.Create(s.Context(), &model.RepoRecord{ProjectID: 1, Name: pushedRepository})
	s.Require().NoError(err)
}

func (s *ensureTestSuite) TearDownTest() {
	s.ExecSQL("DELETE FROM artifact WHERE repository_id = ?", s.repositoryID)
	s.ExecSQL("DELETE FROM repository WHERE repository_id = ?", s.repositoryID)
}

func (s *ensureTestSuite) inTx(f func(ctx context.Context) error) error {
	return orm.WithTransaction(f)(s.Context())
}

func (s *ensureTestSuite) count(sql string, args ...any) (n int) {
	o, err := orm.FromContext(s.Context())
	s.Require().NoError(err)
	s.Require().NoError(o.Raw(sql, args...).QueryRow(&n))
	return n
}

// The delete has removed the repository row and not committed.
func (s *ensureTestSuite) TestPushDuringARepositoryDeleteIsRefused() {
	s.Require().NoError(s.inTx(func(ctx context.Context) error {
		s.Require().NoError(pkg.RepositoryMgr.Delete(ctx, s.repositoryID))
		err := s.inTx(func(ctx context.Context) error {
			_, _, err := s.ctl.ensureArtifact(ctx, pushedRepository, s.DigestString())
			return err
		})
		s.True(errors.IsNotFoundErr(err), "got %v", err)
		return nil
	}))
	s.Zero(s.count("SELECT count(*) FROM artifact WHERE repository_id = ?", s.repositoryID), "artifact without a repository")
}

// A pull count update holds the repository row when the push gets there.
func (s *ensureTestSuite) TestPushHoldsTheRepositoryUntilItCommits() {
	s.Require().NoError(s.inTx(func(push context.Context) error {
		s.Require().NoError(s.inTx(func(pull context.Context) error {
			s.Require().NoError(pkg.RepositoryMgr.AddPullCount(pull, s.repositoryID, 1))
			_, _, err := s.ctl.ensureArtifact(push, pushedRepository, s.DigestString())
			return err
		}))
		s.Zero(s.count("SELECT count(*) FROM (SELECT 1 FROM repository WHERE repository_id = ? FOR UPDATE SKIP LOCKED) r", s.repositoryID),
			"a delete could take the repository before the push commits")
		return nil
	}))
}
