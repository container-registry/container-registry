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

package migration

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/goharbor/harbor/src/lib/dbpool"
	"github.com/goharbor/harbor/src/testing/dbenv"
)

// 2.16.0 project groups as harbor_next.sql left them, with one member of each
// kind the copy must skip. linked_projects_max_lookup = 3 keeps group 1 to two links.
var projectGroupRows = []string{
	`CREATE TABLE multi_project_reference (
		id BIGSERIAL PRIMARY KEY,
		multi_project_id BIGINT NOT NULL REFERENCES project(project_id),
		sub_project_id BIGINT NOT NULL REFERENCES project(project_id),
		rank BIGINT NOT NULL DEFAULT 0,
		creation_time TIMESTAMP DEFAULT now(),
		update_time TIMESTAMP DEFAULT now(),
		UNIQUE (multi_project_id, sub_project_id),
		CHECK (multi_project_id <> sub_project_id))`,
	// group 1 (private): 3, 2, deleted 4, opted-out 9, then 11 and 12 past the limit
	// group 5 (public): private 6, public 7; it already links 2
	// group 8 (proxy cache): 2
	`INSERT INTO multi_project_reference (multi_project_id, sub_project_id, rank) VALUES
		(1, 2, 2), (1, 3, 1), (1, 4, 3), (1, 9, 4), (1, 11, 5), (1, 12, 6),
		(5, 6, 1), (5, 7, 2), (8, 2, 1)`,
}

// clearGateOverrides keeps an ambient Harbor environment out of the switch tests.
func clearGateOverrides(t *testing.T) {
	t.Helper()
	t.Setenv("HARBOR_ENABLE_COMMERCIAL_LINKED_PROJECTS", "")
	os.Unsetenv("HARBOR_ENABLE_COMMERCIAL_LINKED_PROJECTS")
	t.Setenv("CONFIG_OVERWRITE_JSON", "")
}

func TestProjectGroupsCarryIntoLinkedProjects(t *testing.T) {
	clearGateOverrides(t)
	db := projectGroupSchema(t, "")
	path := authoritativeTestSchemaPath()
	want := []string{"1->3@1", "1->2@2", "5->2@1", "5->7@2"}
	for pass := 1; pass <= 2; pass++ {
		if pass == 2 {
			// a run that stopped before the DROP leaves the group table behind
			for _, statement := range projectGroupRows {
				mustExec(t, db, statement)
			}
		}
		if err := applyAuthoritativeSchema(context.Background(), sqlSchemaDB{db: db}, path); err != nil {
			t.Fatalf("pass %d: applyAuthoritativeSchema(): %v", pass, err)
		}
		if got := linkRows(t, db); !reflect.DeepEqual(got, want) {
			t.Fatalf("pass %d: links = %v, want %v", pass, got, want)
		}
		if got := gateValue(t, db); got != "true" {
			t.Fatalf("pass %d: enable_commercial_linked_projects = %q, want true", pass, got)
		}
	}
	var lookup string
	if err := db.QueryRow("SELECT array_to_string(ARRAY(SELECT project_id FROM linked_project_lookup(1)), ',')").Scan(&lookup); err != nil {
		t.Fatalf("lookup group 1: %v", err)
	}
	if lookup != "1,3,2" {
		t.Fatalf("lookup of group 1 = %s, want 1,3,2", lookup)
	}
}

func TestProjectGroupsKeepTheLinkedProjectsSwitchAsSet(t *testing.T) {
	for _, tt := range []struct {
		name, stored, env, want string
	}{
		{name: "stored false", stored: "false", want: "false"},
		{name: "environment variable", env: "HARBOR_ENABLE_COMMERCIAL_LINKED_PROJECTS", want: ""},
		{name: "config overwrite", env: "CONFIG_OVERWRITE_JSON", want: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clearGateOverrides(t)
			if tt.env != "" {
				t.Setenv(tt.env, "false")
			}
			db := projectGroupSchema(t, tt.stored)
			if err := applyAuthoritativeSchema(context.Background(), sqlSchemaDB{db: db}, authoritativeTestSchemaPath()); err != nil {
				t.Fatalf("applyAuthoritativeSchema(): %v", err)
			}
			if got := len(linkRows(t, db)); got != 4 {
				t.Fatalf("links = %d, want 4", got)
			}
			if got := gateValue(t, db); got != tt.want {
				t.Fatalf("enable_commercial_linked_projects = %q, want %q", got, tt.want)
			}
		})
	}
}

// A project that already links a group keeps its own lookup within the limits:
// with 10 -> 1 and linked_projects_max_lookup = 3, group 1 may copy only one link.
func TestProjectGroupsRespectLimitsOfProjectsReachingTheGroup(t *testing.T) {
	for _, tt := range []struct {
		name, setting string
		want          []string
	}{
		{name: "lookup", setting: "linked_projects_max_lookup", want: []string{"1->3@1", "5->2@1", "5->7@2", "10->1@1"}},
		// depth 1 from 10 holds only group 1, so group 1 copies nothing
		{name: "depth", setting: "linked_projects_max_depth", want: []string{"5->2@1", "5->7@2", "10->1@1"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clearGateOverrides(t)
			db := projectGroupSchema(t, "")
			if tt.setting == "linked_projects_max_depth" {
				mustExec(t, db, "UPDATE properties SET v = '25' WHERE k = 'linked_projects_max_lookup'")
				mustExec(t, db, "INSERT INTO properties (k, v) VALUES ('linked_projects_max_depth', '1')")
			}
			mustExec(t, db, "INSERT INTO linked_project (project_id, linked_project_id, rank) VALUES (10, 1, 1)")
			if err := applyAuthoritativeSchema(context.Background(), sqlSchemaDB{db: db}, authoritativeTestSchemaPath()); err != nil {
				t.Fatalf("applyAuthoritativeSchema(): %v", err)
			}
			if got := linkRows(t, db); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("links = %v, want %v", got, tt.want)
			}
		})
	}
}

func projectGroupSchema(t *testing.T, storedGate string) *sql.DB {
	t.Helper()
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_group_copy_%d", time.Now().UnixNano())
	if _, err := adminPool.DB().ExecContext(ctx, "CREATE SCHEMA "+schemaName); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	t.Cleanup(func() {
		if _, err := adminPool.DB().ExecContext(ctx, "DROP SCHEMA "+schemaName+" CASCADE"); err != nil {
			t.Errorf("drop test schema: %v", err)
		}
	})
	cfg.MaxOpenConns = 4
	schemaPool, err := dbpool.New(ctx, cfg, func(poolCfg *pgxpool.Config) {
		poolCfg.ConnConfig.RuntimeParams["search_path"] = schemaName
	})
	if err != nil {
		t.Fatalf("create schema database pool: %v", err)
	}
	t.Cleanup(schemaPool.Close)
	db := schemaPool.DB()

	statements := []string{
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, owner_id INTEGER, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false, registry_id INTEGER)",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE execution (id SERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE TABLE project_metadata (id SERIAL PRIMARY KEY, project_id INT NOT NULL, name VARCHAR(255) NOT NULL, value VARCHAR(255), UNIQUE (project_id, name))",
		"CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)",
		"CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))",
		"INSERT INTO project (project_id, name) SELECT i, 'p' || i FROM generate_series(1, 12) i",
		"UPDATE project SET deleted = true WHERE project_id = 4",
		"UPDATE project SET registry_id = 1 WHERE project_id = 8",
		`INSERT INTO project_metadata (project_id, name, value) VALUES
			(1, 'multi_project', 'true'), (5, 'multi_project', 'true'), (8, 'multi_project', 'true'),
			(2, 'public', 'true'), (5, 'public', 'true'), (6, 'public', 'false'), (7, 'public', 'true'),
			(9, 'linked_projects_opt_out', 'true')`,
		"INSERT INTO properties (k, v) VALUES ('linked_projects_max_lookup', '3')",
		// the Linked Projects table as a dev build already created it, with one link
		`CREATE TABLE linked_project (id BIGSERIAL PRIMARY KEY, project_id BIGINT NOT NULL REFERENCES project(project_id),
			linked_project_id BIGINT NOT NULL REFERENCES project(project_id), rank BIGINT NOT NULL,
			creation_time TIMESTAMP DEFAULT now(), UNIQUE (project_id, linked_project_id), CHECK (project_id <> linked_project_id))`,
		"INSERT INTO linked_project (project_id, linked_project_id, rank) VALUES (5, 2, 1)",
	}
	if storedGate != "" {
		statements = append(statements, fmt.Sprintf("INSERT INTO properties (k, v) VALUES ('enable_commercial_linked_projects', '%s')", storedGate))
	}
	for _, statement := range append(statements, projectGroupRows...) {
		mustExec(t, db, statement)
	}
	return db
}

func mustExec(t *testing.T, db *sql.DB, statement string) {
	t.Helper()
	if _, err := db.Exec(statement); err != nil {
		t.Fatalf("exec %q: %v", strings.SplitN(statement, "\n", 2)[0], err)
	}
}

func linkRows(t *testing.T, db *sql.DB) []string {
	t.Helper()
	rows, err := db.Query("SELECT project_id || '->' || linked_project_id || '@' || rank FROM linked_project ORDER BY project_id, rank")
	if err != nil {
		t.Fatalf("list links: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var link string
		if err := rows.Scan(&link); err != nil {
			t.Fatalf("scan link: %v", err)
		}
		out = append(out, link)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list links: %v", err)
	}
	return out
}

func gateValue(t *testing.T, db *sql.DB) string {
	t.Helper()
	var v string
	err := db.QueryRow("SELECT v FROM properties WHERE k = 'enable_commercial_linked_projects'").Scan(&v)
	if err != nil && err != sql.ErrNoRows {
		t.Fatalf("read switch: %v", err)
	}
	return v
}
