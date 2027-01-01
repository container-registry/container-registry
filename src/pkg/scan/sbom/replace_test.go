//go:build db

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

package sbom

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common/job/models"
	"github.com/goharbor/harbor/src/controller/artifact"
	"github.com/goharbor/harbor/src/controller/robot"
	scanCtl "github.com/goharbor/harbor/src/controller/scan"
	"github.com/goharbor/harbor/src/controller/scanner"
	"github.com/goharbor/harbor/src/jobservice/job"
	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/orm"
	"github.com/goharbor/harbor/src/lib/q"
	accessoryModel "github.com/goharbor/harbor/src/pkg/accessory/model"
	basemodel "github.com/goharbor/harbor/src/pkg/accessory/model/base"
	art "github.com/goharbor/harbor/src/pkg/artifact"
	_ "github.com/goharbor/harbor/src/pkg/config/db"
	v1 "github.com/goharbor/harbor/src/pkg/scan/rest/v1"
	sbomModel "github.com/goharbor/harbor/src/pkg/scan/sbom/model"
	"github.com/goharbor/harbor/src/pkg/task"
	taskdao "github.com/goharbor/harbor/src/pkg/task/dao"
	htesting "github.com/goharbor/harbor/src/testing"
	artifactTest "github.com/goharbor/harbor/src/testing/controller/artifact"
	scannerTest "github.com/goharbor/harbor/src/testing/controller/scanner"
	"github.com/goharbor/harbor/src/testing/mock"
)

func swap[T any](t *testing.T, global *T, v T) {
	old := *global
	*global = v
	t.Cleanup(func() { *global = old })
}

// TestOldSBOMIsDeletedOnlyWhenTheJobIsTaken runs the scan controller on a real database, with a
// jobservice that takes or refuses the job of each image.
func TestOldSBOMIsDeletedOnlyWhenTheJobIsTaken(t *testing.T) {
	db := &htesting.Suite{}
	db.SetT(t)
	db.SetupSuite()

	for i, tc := range []struct {
		name  string
		old   bool   // the images have an SBOM already
		taken []bool // per image of the index
	}{
		{"refused", true, []bool{false}},
		{"first SBOM refused", false, []bool{false}},
		{"taken", true, []bool{true}},
		{"index with one job refused", true, []bool{true, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := db.Context()
			jobs, committed, wantTaken := 0, 0, 0
			jobservice := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				req := &models.JobRequest{}
				if json.NewDecoder(r.Body).Decode(req) == nil {
					// a job may start at once, so another connection must see its task
					id, _ := strconv.ParseInt(path.Base(req.Job.StatusHook), 10, 64)
					if _, err := taskdao.NewTaskDAO().Get(db.Context(), id); err == nil {
						committed++
					}
				}
				jobs++
				if !tc.taken[jobs-1] {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				w.WriteHeader(http.StatusAccepted)
				fmt.Fprintf(w, `{"job":{"id":"sbom-job-%d"}}`, jobs)
			}))
			defer jobservice.Close()
			t.Setenv("JOBSERVICE_URL", jobservice.URL)

			root := &artifact.Artifact{Artifact: art.Artifact{ID: int64(434300 + 10*i), ProjectID: 1, Type: "IMAGE",
				RepositoryName: "library/photon", Digest: "sha256:root"}}
			artifacts, scanners := &artifactTest.Controller{}, &scannerTest.Controller{}
			var images []*artifact.Artifact
			var oldReports []string
			for n := range tc.taken {
				img := &artifact.Artifact{Artifact: art.Artifact{ID: root.ID + int64(n) + 1, ProjectID: 1, Type: "IMAGE",
					RepositoryName: "library/photon", Digest: fmt.Sprintf("sha256:image%d", n), ManifestMediaType: v1.MimeTypeDockerArtifact}}
				t.Cleanup(func() { require.NoError(t, Mgr.DeleteByArtifactID(ctx, img.ID)) })
				if tc.old {
					img.Accessories = []accessoryModel.Accessory{&basemodel.Default{Data: accessoryModel.AccessoryData{
						ArtifactID: 10 * img.ID, Type: accessoryModel.TypeHarborSBOM}}}
					uuid, err := Mgr.Create(ctx, &sbomModel.Report{ArtifactID: img.ID, RegistrationUUID: registeredScanner.UUID,
						MimeType: v1.MimeTypeSBOMReport, MediaType: sbomMediaTypeSpdx, ReportSummary: `{"sbom_digest": "sha256:old"}`})
					require.NoError(t, err)
					oldReports = append(oldReports, uuid)
				}
				artifacts.On("Get", mock.Anything, img.ID, mock.Anything).Return(img, nil)
				artifacts.On("Delete", mock.Anything, 10*img.ID).Return(nil)
				images = append(images, img)
			}
			mock.OnAnything(artifacts, "HasUnscannableLayer").Return(false, nil)
			mock.OnAnything(artifacts, "Walk").Return(nil).Run(func(args mock.Arguments) {
				for _, img := range images {
					require.ErrorIs(t, args.Get(2).(func(*artifact.Artifact) error)(img), artifact.ErrSkip)
				}
			})
			mock.OnAnything(scanners, "GetRegistrationByProject").Return(registeredScanner, nil)
			swap[artifact.Controller](t, &artifact.Ctl, artifacts)
			swap[scanner.Controller](t, &scanner.DefaultController, scanners)
			swap(t, &task.Mgr, task.NewManager())

			robotsBefore, err := robot.Ctl.Count(ctx, q.New(q.KeyWords{"ProjectID": 1}))
			require.NoError(t, err)
			err = scanCtl.NewController().Scan(ctx, root, scanCtl.WithScanType(v1.ScanTypeSbom))
			robotsAfter, countErr := robot.Ctl.Count(ctx, q.New(q.KeyWords{"ProjectID": 1}))
			require.NoError(t, countErr)

			for n, img := range images {
				reports, err := Mgr.GetBy(ctx, img.ID, registeredScanner.UUID, v1.MimeTypeSBOMReport, sbomMediaTypeSpdx)
				require.NoError(t, err)
				if tc.old {
					require.Len(t, reports, 1)
					require.Equal(t, oldReports[n], reports[0].UUID)
				}
				if tc.taken[n] {
					wantTaken++
					require.Empty(t, reports[0].ReportSummary, "the old report must be cleared")
					artifacts.AssertCalled(t, "Delete", mock.Anything, 10*img.ID)
					continue
				}
				artifacts.AssertNotCalled(t, "Delete", mock.Anything, 10*img.ID)
				if tc.old {
					require.Contains(t, reports[0].ReportSummary, "sha256:old")
				} else {
					require.Empty(t, reports)
				}
			}

			runs, countErr := task.ExecMgr.List(ctx, q.New(q.KeyWords{"VendorType": job.SBOMJobVendorType, "VendorID": root.ID}))
			require.NoError(t, countErr)
			if wantTaken == 0 {
				require.Error(t, err)
				require.Empty(t, runs)
			} else {
				require.NoError(t, err)
				require.Len(t, runs, 1)
				tasks, err := task.Mgr.List(ctx, q.New(q.KeyWords{"ExecutionID": runs[0].ID}))
				require.NoError(t, err)
				for _, tsk := range tasks {
					if tsk.Status != job.ErrorStatus.String() {
						robotID, ok := task.Int64FromAny(tsk.ExtraAttrs["robot_id"])
						require.True(t, ok)
						require.NoError(t, robot.Ctl.Delete(ctx, robotID))
						require.NoError(t, task.Mgr.Update(ctx, &task.Task{ID: tsk.ID, Status: job.SuccessStatus.String()}, "Status"))
					}
				}
				require.NoError(t, task.ExecMgr.Delete(ctx, runs[0].ID))
			}
			require.EqualValues(t, wantTaken, robotsAfter-robotsBefore, "only a job that was taken keeps its robot account")
			require.Equal(t, len(tc.taken), jobs)
			require.Equal(t, jobs, committed, "the records must be committed before the job is submitted")
		})
	}
}

// TestSecondRequestConflicts sends a second request while the records of the first are not committed yet.
func TestSecondRequestConflicts(t *testing.T) {
	db := &htesting.Suite{}
	db.SetT(t)
	db.SetupSuite()

	for i, old := range []bool{true, false} {
		t.Run(fmt.Sprintf("old SBOM %t", old), func(t *testing.T) {
			ctx := db.Context()

			img := &artifact.Artifact{Artifact: art.Artifact{ID: int64(434390 + i), ProjectID: 1, ManifestMediaType: v1.MimeTypeDockerArtifact}}
			handler := &scanHandler{SBOMMgrFunc: func() Manager { return Mgr }, TaskMgrFunc: func() task.Manager { return task.Mgr }}
			if old {
				_, err := Mgr.Create(ctx, &sbomModel.Report{ArtifactID: img.ID, RegistrationUUID: registeredScanner.UUID,
					MimeType: v1.MimeTypeSBOMReport, MediaType: sbomMediaTypeSpdx, ReportSummary: `{"sbom_digest": "sha256:old"}`})
				require.NoError(t, err)
			}
			t.Cleanup(func() { require.NoError(t, Mgr.DeleteByArtifactID(ctx, img.ID)) })
			execID, err := task.ExecMgr.Create(ctx, job.SBOMJobVendorType, img.ID, task.ExecutionTriggerManual)
			require.NoError(t, err)

			var taskID int64
			second := make(chan error, 1)
			require.NoError(t, orm.WithTransaction(func(txCtx context.Context) error {
				rps, err := handler.MakePlaceHolder(txCtx, img, registeredScanner)
				if err != nil {
					return err
				}
				if taskID, err = task.Mgr.CreateRecord(txCtx, execID, map[string]any{"report_uuids": []string{rps[0].UUID}}); err != nil {
					return err
				}
				go func() {
					second <- orm.WithTransaction(func(ctx context.Context) error {
						_, err := handler.MakePlaceHolder(ctx, img, registeredScanner)
						return err
					})(db.Context())
				}()
				time.Sleep(500 * time.Millisecond) // time for the second one to reach the row
				return nil
			})(ctx))
			t.Cleanup(func() {
				require.NoError(t, task.Mgr.Update(ctx, &task.Task{ID: taskID, Status: job.SuccessStatus.String()}, "Status"))
				require.NoError(t, task.ExecMgr.Delete(ctx, execID))
			})
			err = <-second
			require.True(t, errors.IsConflictErr(err), "only one of two requests may start a job, got: %v", err)
			require.EqualError(t, err, conflictMessage)
		})
	}
}
