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

	"github.com/goharbor/harbor/src/lib/orm"
)

// WithDeleteLock runs f in a transaction holding a row lock on the repository, so
// a writer that locks the row stores its artifact either before f or after the delete
func WithDeleteLock(ctx context.Context, repositoryID int64, f func(context.Context) error) error {
	return orm.WithTransaction(func(ctx context.Context) error {
		o, err := orm.FromContext(ctx)
		if err != nil {
			return err
		}
		var ids []int64
		if _, err := o.Raw("SELECT repository_id FROM repository WHERE repository_id = ? FOR UPDATE", repositoryID).QueryRows(&ids); err != nil {
			return err
		}
		return f(ctx)
	})(orm.SetTransactionOpNameToContext(ctx, "tx-repository-delete"))
}
