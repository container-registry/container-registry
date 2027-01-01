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

package systemartifact

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/lib/q"
	"github.com/goharbor/harbor/src/pkg/systemartifact/dao"
	"github.com/goharbor/harbor/src/pkg/systemartifact/model"
)

type queryRecorder struct {
	dao.DAO
	query *q.Query
}

func (r *queryRecorder) List(_ context.Context, query *q.Query) ([]*model.SystemArtifact, error) {
	r.query = query
	return nil, nil
}

func TestDefaultCleanupWindowIsUTC(t *testing.T) {
	local := time.Local
	time.Local = time.FixedZone("Asia/Kolkata", 5*60*60+30*60)
	defer func() { time.Local = local }()

	recorder := &queryRecorder{}
	_, err := (&defaultSelector{dao: recorder}).List(context.Background())
	require.NoError(t, err)

	// read the cutoff the way a column without a zone does: the offset is ignored
	cutoff := recorder.query.Keywords["create_time"].(*q.Range).Max.(string)
	stored, err := time.Parse("2006-01-02T15:04:05", cutoff[:19])
	require.NoError(t, err)
	require.WithinDuration(t, time.Now().Add(-24*time.Hour), stored, time.Minute)
}
