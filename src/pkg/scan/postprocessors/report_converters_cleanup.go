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

	"github.com/goharbor/harbor/src/pkg/scan/dao/scan"
)

// cleanupLockedDao takes the unlinked record cleanup lock in ListByKeys, the first statement of
// every conversion transaction, so the lock covers the lookup, the writes and the links.
//
// A wrapper rather than a call in the conversion keeps that code identical to upstream Harbor,
// which has no cleanup job, so upstream changes to it apply without conflicts.
type cleanupLockedDao struct {
	scan.VulnerabilityRecordDao
}

func (d cleanupLockedDao) ListByKeys(ctx context.Context, registrationUUID string, keys []scan.RecordKey) ([]*scan.RecordState, error) {
	if err := d.LockForConversion(ctx); err != nil {
		return nil, err
	}
	return d.VulnerabilityRecordDao.ListByKeys(ctx, registrationUUID, keys)
}
