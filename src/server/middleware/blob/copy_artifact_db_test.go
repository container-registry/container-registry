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

package blob

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/docker/distribution/manifest/schema2"
	"github.com/stretchr/testify/suite"

	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/controller/blob"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/lib/q"
	"github.com/goharbor/harbor/src/pkg"
	pkgart "github.com/goharbor/harbor/src/pkg/artifact"
	blob_models "github.com/goharbor/harbor/src/pkg/blob/models"
	"github.com/goharbor/harbor/src/pkg/repository/model"
	htesting "github.com/goharbor/harbor/src/testing"
)

const copyManifestType = "application/vnd.oci.image.manifest.v1+json"

type copyArtifactTestSuite struct{ htesting.Suite }

func TestCopyArtifactMiddlewareTestSuite(t *testing.T) { suite.Run(t, &copyArtifactTestSuite{}) }

func (s *copyArtifactTestSuite) SetupSuite() {
	s.Suite.SetupSuite()
	s.ClearTables = []string{"artifact", "repository", "blob", "artifact_blob", "project_blob", "artifact_trash"}
}

func (s *copyArtifactTestSuite) count(sql string, args ...any) (n int) {
	o, err := orm.FromContext(s.Context())
	s.Require().NoError(err)
	s.Require().NoError(o.Raw(sql, args...).QueryRow(&n))
	return n
}

func (s *copyArtifactTestSuite) store(ctx context.Context, projectID int64, repo, manifest string) (int64, error) {
	repositoryID, err := pkg.RepositoryMgr.Create(ctx, &model.RepoRecord{ProjectID: projectID, Name: repo})
	if err != nil {
		return 0, err
	}
	return pkg.ArtifactMgr.Create(ctx, &pkgart.Artifact{Type: "IMAGE", MediaType: "application/vnd.oci.image.config.v1+json",
		ManifestMediaType: copyManifestType, ProjectID: projectID, RepositoryID: repositoryID, RepositoryName: repo,
		Digest: manifest, PushTime: time.Now()})
}

// link records the manifest and its layer for the project
func (s *copyArtifactTestSuite) link(projectID int64, manifest, layer string) {
	for _, d := range []string{manifest, layer} {
		_, err := blob.Ctl.Ensure(s.Context(), d, copyManifestType, 5)
		s.Require().NoError(err)
		s.Require().NoError(blob.Ctl.AssociateWithProjectByDigest(s.Context(), d, projectID))
	}
	s.Require().NoError(blob.Ctl.AssociateWithArtifact(s.Context(), []string{layer}, manifest))
}

// copy sends the copy request and stores the artifact as the API does
func (s *copyArtifactTestSuite) copy(ctx context.Context, target int64, targetName, from, manifest string) int {
	req := httptest.NewRequest(http.MethodPost, "/api/v2.0/projects/"+targetName+"/repositories/copy/artifacts?from="+from+"@"+manifest, nil)
	rec := httptest.NewRecorder()
	CopyArtifactMiddleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := s.store(r.Context(), target, targetName+"/copy", manifest); err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusCreated)
	})).ServeHTTP(rec, req.WithContext(ctx))
	return rec.Code
}

// copyWhileDeleting starts the copy when the delete has run and not committed
func (s *copyArtifactTestSuite) copyWhileDeleting(deleted int64, target int64, targetName, from, manifest, layer string) {
	copied := make(chan int, 1)
	s.Require().NoError(orm.WithTransaction(func(ctx context.Context) error {
		if err := artifact.Ctl.Delete(ctx, deleted); err != nil {
			return err
		}
		go func() {
			code := 0
			_ = orm.WithTransaction(func(ctx context.Context) error {
				code = s.copy(ctx, target, targetName, from, manifest)
				return nil
			})(s.Context())
			copied <- code
		}()
		// the copy either ends or waits for a row of the delete
		s.Require().Eventually(func() bool {
			return len(copied) > 0 || s.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database()
				AND wait_event_type = 'Lock' AND query LIKE '%project_blob%' AND query NOT LIKE '%pg_stat_activity%'`) > 0
		}, 10*time.Second, 5*time.Millisecond)
		return nil
	})(s.Context()))
	s.Require().Equal(http.StatusCreated, <-copied)

	_, err := pkg.ArtifactMgr.GetByDigest(s.Context(), targetName+"/copy", manifest)
	s.Require().NoError(err, "the copy is stored")
	for _, d := range []string{manifest, layer} {
		linked, err := blob.Ctl.Exist(s.Context(), d, blob.IsAssociatedWithProject(target))
		s.Require().NoError(err)
		s.True(linked, "a blob of the copy lost its project")
	}
}

// runTogether starts the writers while the link of the gate blob is locked and lets them go on
// when all of them wait. Writers with different lock orders then hold what the other one needs.
func (s *copyArtifactTestSuite) runTogether(projectID, gate int64, writers ...func(ctx context.Context) int) {
	codes := make(chan int, len(writers))
	s.Require().NoError(orm.WithTransaction(func(ctx context.Context) error {
		o, err := orm.FromContext(ctx)
		if err != nil {
			return err
		}
		var id int64
		if err := o.Raw(`SELECT blob_id FROM project_blob WHERE project_id = ? AND blob_id = ? FOR UPDATE`, projectID, gate).QueryRow(&id); err != nil {
			return err
		}
		for _, write := range writers {
			go func() {
				code := 0
				_ = orm.WithTransaction(func(ctx context.Context) error {
					if code = write(ctx); code != http.StatusCreated {
						return fmt.Errorf("status %d", code)
					}
					return nil
				})(s.Context())
				codes <- code
			}()
		}
		s.Eventually(func() bool {
			return s.count(`SELECT count(*) FROM pg_stat_activity WHERE datname = current_database()
				AND wait_event_type = 'Lock' AND query LIKE '%project_blob%' AND query NOT LIKE '%pg_stat_activity%'`) == len(writers)
		}, 10*time.Second, 5*time.Millisecond, "all writers wait")
		return nil
	})(s.Context()))
	for range writers {
		s.Equal(http.StatusCreated, <-codes, "a writer failed")
	}
}

// layers creates blobs with ascending IDs and links them to the project
func (s *copyArtifactTestSuite) layers(projectID int64, n int) (ids []int64, digests []string) {
	for range n {
		d := s.DigestString()
		id, err := blob.Ctl.Ensure(s.Context(), d, schema2.MediaTypeLayer, 5)
		s.Require().NoError(err)
		s.Require().NoError(blob.Ctl.AssociateWithProjectByID(s.Context(), id, projectID))
		ids, digests = append(ids, id), append(digests, d)
	}
	return ids, digests
}

// push sends a manifest that lists the layers in the given order
func (s *copyArtifactTestSuite) push(name string, layers ...string) func(ctx context.Context) int {
	var list []string
	for _, d := range layers {
		list = append(list, fmt.Sprintf(`{"mediaType": %q, "size": 5, "digest": %q}`, schema2.MediaTypeLayer, d))
	}
	body := fmt.Sprintf(`{"schemaVersion": 2, "mediaType": %q, "config": {"mediaType": %q, "size": 5, "digest": %q}, "layers": [%s]}`,
		schema2.MediaTypeManifest, schema2.MediaTypeImageConfig, s.DigestString(), strings.Join(list, ","))
	return func(ctx context.Context) int {
		req := httptest.NewRequest(http.MethodPut, "/v2/"+name+"/push/manifests/latest", strings.NewReader(body))
		req.Header.Set("Content-Type", schema2.MediaTypeManifest)
		rec := httptest.NewRecorder()
		PutManifestMiddleware()(s.NextHandler(http.StatusCreated, nil)).ServeHTTP(rec, req.WithContext(ctx))
		return rec.Code
	}
}

// lastBlobFirst lists the blobs with the highest ID first. The query has no order, so the database may do that too.
type lastBlobFirst struct{ blob.Controller }

func (c lastBlobFirst) List(ctx context.Context, query *q.Query) ([]*blob_models.Blob, error) {
	blobs, err := c.Controller.List(ctx, query)
	slices.SortFunc(blobs, func(a, b *blob_models.Blob) int { return cmp.Compare(b.ID, a.ID) })
	return blobs, err
}

func (s *copyArtifactTestSuite) TestTwoPushesWithTheSameLayersInOppositeOrder() {
	s.WithProject(func(projectID int64, name string) {
		ids, l := s.layers(projectID, 3)
		s.runTogether(projectID, ids[1], s.push(name, l[0], l[1], l[2]), s.push(name, l[2], l[1], l[0]))
	})
}

func (s *copyArtifactTestSuite) TestCopyAndPushWithTheSameLayers() {
	s.WithProject(func(projectID int64, name string) {
		ids, l := s.layers(projectID, 3)
		manifest := s.DigestString()
		_, err := s.store(s.Context(), projectID, name+"/a", manifest)
		s.Require().NoError(err)
		s.link(projectID, manifest, l[2])
		for _, d := range l[:2] {
			s.ExecSQL(`INSERT INTO artifact_blob (digest_af, digest_blob) VALUES (?, ?)`, manifest, d)
		}
		defer func(c blob.Controller) { blobController = c }(blobController)
		blobController = lastBlobFirst{blobController}

		s.runTogether(projectID, ids[1], s.push(name, l[0], l[1], l[2]), func(ctx context.Context) int {
			return s.copy(ctx, projectID, name, name+"/a", manifest)
		})
	})
}

func (s *copyArtifactTestSuite) TestCopyInsideAProjectWhileItsSourceIsDeleted() {
	s.WithProject(func(projectID int64, name string) {
		manifest, layer := s.DigestString(), s.DigestString()
		source, err := s.store(s.Context(), projectID, name+"/a", manifest)
		s.Require().NoError(err)
		s.link(projectID, manifest, layer)
		s.copyWhileDeleting(source, projectID, name, name+"/a", manifest, layer)
	})
}

func (s *copyArtifactTestSuite) TestCopyToAProjectThatDeletesAnImageWithTheSameLayer() {
	s.WithProject(func(sourceProject int64, sourceName string) {
		s.WithProject(func(projectID int64, name string) {
			manifest, layer, other := s.DigestString(), s.DigestString(), s.DigestString()
			_, err := s.store(s.Context(), sourceProject, sourceName+"/a", manifest)
			s.Require().NoError(err)
			s.link(sourceProject, manifest, layer)
			b, err := s.store(s.Context(), projectID, name+"/b", other)
			s.Require().NoError(err)
			s.link(projectID, other, layer)
			s.copyWhileDeleting(b, projectID, name, sourceName+"/a", manifest, layer)
		})
	})
}
