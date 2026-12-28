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

package repository

import (
	"context"
	"strconv"
	"time"

	"github.com/goharbor/harbor/src/lib/errors"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/orm"
)

// deleteLockWait bounds the wait for the repository row. Pushes share the row, so
// while they overlap it never becomes free.
var deleteLockWait = 10 * time.Second

// WithDeleteLock runs f in a transaction holding a row lock on the repository, so
// a writer that locks the row stores its artifact either before f or after the delete.
// It returns a conflict error when pushes hold the row for longer than deleteLockWait.
func WithDeleteLock(ctx context.Context, repositoryID int64, f func(context.Context) error) error {
	return orm.WithTransaction(func(ctx context.Context) error {
		o, err := orm.FromContext(ctx)
		if err != nil {
			return err
		}
		// not lock_timeout: that one starts again with each push the lock waits for
		if _, err := o.Raw("SELECT set_config('statement_timeout', ?, true)", strconv.FormatInt(deleteLockWait.Milliseconds(), 10)).Exec(); err != nil {
			return err
		}
		var ids []int64
		if _, err := o.Raw("SELECT repository_id FROM repository WHERE repository_id = ? FOR UPDATE", repositoryID).QueryRows(&ids); err != nil {
			if orm.IsQueryCanceledError(err) {
				log.G(ctx).Warningf("stopped waiting for the lock on repository %d: %v", repositoryID, err)
				return errors.ConflictError(nil).WithMessage("images are being pushed to the repository, delete it again when the pushes have finished")
			}
			return err
		}
		if _, err := o.Raw("SET LOCAL statement_timeout TO DEFAULT").Exec(); err != nil {
			return err
		}
		return f(ctx)
	})(orm.SetTransactionOpNameToContext(ctx, "tx-repository-delete"))
}
