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

package adminpassword

import (
	"context"

	"github.com/goharbor/harbor/src/lib/orm"
)

// newInstallKey is not a known config item, so the configurations API can neither read nor write it.
const newInstallKey = "admin_password_seeded_with_default"

// The admin and anonymous rows share update_time until the admin password is first set, so an existing database never matches.
const markNewInstallSQL = `
INSERT INTO properties (k, v)
SELECT ?, 'true'
  FROM harbor_user a
  JOIN harbor_user b ON b.user_id = 2 AND b.username = 'anonymous'
 WHERE a.user_id = ?
   AND COALESCE(a.salt, '') = ''
   AND a.password = ''
   AND a.update_time = b.update_time
ON CONFLICT (k) DO NOTHING`

// MarkNewInstall records that a new database is about to get the default admin password, call it before setting that password.
func MarkNewInstall(ctx context.Context) error {
	o, err := orm.FromContext(ctx)
	if err != nil {
		return err
	}
	_, err = o.Raw(markNewInstallSQL, newInstallKey, adminUserID).Exec()
	return err
}

func isNewInstall(ctx context.Context) (bool, error) {
	o, err := orm.FromContext(ctx)
	if err != nil {
		return false, err
	}
	var n int64
	if err := o.Raw("SELECT COUNT(*) FROM properties WHERE k = ? AND v = 'true'", newInstallKey).QueryRow(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}
