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

package postprocessors

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/pkg/scan/dao/scan"
	"github.com/goharbor/harbor/src/pkg/scan/vuln"
)

type lockRecordingDao struct {
	fakeVulnRecordDao
	calls   []string
	lockErr error
}

func (d *lockRecordingDao) LockForConversion(_ context.Context) error {
	d.calls = append(d.calls, "lock")
	return d.lockErr
}

func (d *lockRecordingDao) ListByKeys(_ context.Context, _ string, _ []scan.RecordKey) ([]*scan.RecordState, error) {
	d.calls = append(d.calls, "list")
	return nil, nil
}

func (d *lockRecordingDao) InsertBatch(ctx context.Context, records []*scan.VulnerabilityRecord) ([]*scan.RecordState, error) {
	d.calls = append(d.calls, "insert")
	return d.fakeVulnRecordDao.InsertBatch(ctx, records)
}

func TestConversionTakesTheCleanupLockBeforeTheLookup(t *testing.T) {
	dao := &lockRecordingDao{}
	c := &nativeToRelationalSchemaConverter{dao: cleanupLockedDao{dao}}
	rp := &vuln.Report{Vulnerabilities: []*vuln.VulnerabilityItem{{ID: "CVE-2026-1", Package: "p", Version: "1", Severity: vuln.High}}}

	require.NoError(t, c.toSchema(fakeContext(), "report-uuid", "registration-uuid", "", rp))
	require.Equal(t, []string{"lock", "list", "insert"}, dao.calls)
}

func TestConversionFailsWhenTheCleanupLockFails(t *testing.T) {
	dao := &lockRecordingDao{lockErr: errors.New("lock")}
	c := &nativeToRelationalSchemaConverter{dao: cleanupLockedDao{dao}}
	rp := &vuln.Report{Vulnerabilities: []*vuln.VulnerabilityItem{{ID: "CVE-2026-1", Package: "p", Version: "1", Severity: vuln.High}}}

	require.Error(t, c.toSchema(fakeContext(), "report-uuid", "registration-uuid", "", rp))
	require.Equal(t, []string{"lock"}, dao.calls)
}
