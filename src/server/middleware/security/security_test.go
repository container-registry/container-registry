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

package security

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/goharbor/harbor/src/common"
	"github.com/goharbor/harbor/src/common/security"
	"github.com/goharbor/harbor/src/common/utils/test"
	"github.com/goharbor/harbor/src/lib/config"
	"github.com/goharbor/harbor/src/lib/log"
	"github.com/goharbor/harbor/src/lib/orm"
	pkguser "github.com/goharbor/harbor/src/pkg/user"
)

func TestMain(m *testing.M) {
	test.InitDatabaseFromEnv()
	restore := setAdminPassword("Harbor12345")
	code := m.Run()
	restore()
	os.Exit(code)
}

// setAdminPassword returns a func that restores the old password for the packages sharing the database.
func setAdminPassword(password string) func() {
	const adminID = 1
	ctx := orm.Context()
	o, err := orm.FromContext(ctx)
	if err != nil {
		log.Fatalf("failed to get the ormer: %v", err)
	}
	var hash, salt, version, updated string
	if err := o.Raw("SELECT password, salt, password_version, update_time::text FROM harbor_user WHERE user_id = ?", adminID).
		QueryRow(&hash, &salt, &version, &updated); err != nil {
		log.Fatalf("failed to read the admin password: %v", err)
	}
	if err := pkguser.Mgr.UpdatePassword(ctx, adminID, password); err != nil {
		log.Fatalf("failed to set the admin password: %v", err)
	}
	return func() {
		if err := orm.WithTransaction(func(ctx context.Context) error {
			tx, err := orm.FromContext(ctx)
			if err != nil {
				return err
			}
			// Without this, the update trigger of the table overwrites update_time.
			if _, err := tx.Raw("SET LOCAL session_replication_role = replica").Exec(); err != nil {
				return err
			}
			_, err = tx.Raw("UPDATE harbor_user SET password = ?, salt = ?, password_version = ?, update_time = ? WHERE user_id = ?",
				hash, salt, version, updated, adminID).Exec()
			return err
		})(ctx); err != nil {
			log.Fatalf("failed to restore the admin password: %v", err)
		}
	}
}

func TestSecurity(t *testing.T) {
	// Seed a loadable auth mode so config.AuthMode succeeds; the middleware now
	// rejects the request when the lookup fails.
	origMgr := config.DefaultCfgManager
	t.Cleanup(func() { config.DefaultCfgManager = origMgr })
	config.InitWithSettings(map[string]any{common.AUTHMode: common.DBAuth})
	var ctx security.Context
	var exist bool
	generators = []generator{&unauthorized{}}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, exist = security.FromContext(r.Context())
	})
	req, err := http.NewRequest("POST", "http://127.0.0.1:8080/api/users", nil)
	require.Nil(t, err)
	Middleware()(handler).ServeHTTP(nil, req)
	require.True(t, exist)
	assert.NotNil(t, ctx)
}
