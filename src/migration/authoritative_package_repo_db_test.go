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
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/goharbor/harbor/src/lib/dbpool"
	"github.com/goharbor/harbor/src/testing/dbenv"
)

func TestPackageRepoTablesRenameFromMultiFormat(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_pkgrepo_%d", time.Now().UnixNano())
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
	// the package tables as 2.16 created them, with one package and version
	for _, statement := range []string{
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, owner_id INTEGER, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE execution (id SERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)",
		"CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))",
		`CREATE TABLE multi_format_package (
			id BIGSERIAL PRIMARY KEY,
			project_id BIGINT NOT NULL,
			format VARCHAR(32) NOT NULL,
			native_name VARCHAR(512) NOT NULL,
			proj_version BIGINT NOT NULL DEFAULT 0,
			mutable_state JSONB NOT NULL DEFAULT '{}'::jsonb,
			last_index_digest VARCHAR(255) NOT NULL DEFAULT '',
			creation_time TIMESTAMP DEFAULT now(),
			update_time TIMESTAMP DEFAULT now(),
			UNIQUE (project_id, format, native_name)
		)`,
		`CREATE TABLE multi_format_version (
			id BIGSERIAL PRIMARY KEY,
			package_id BIGINT NOT NULL REFERENCES multi_format_package(id) ON DELETE CASCADE,
			version VARCHAR(255) NOT NULL,
			payload_digest VARCHAR(255) NOT NULL DEFAULT '',
			payload_size BIGINT NOT NULL DEFAULT 0,
			yanked BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMP NOT NULL DEFAULT now(),
			meta JSONB NOT NULL DEFAULT '{}'::jsonb,
			UNIQUE (package_id, version)
		)`,
		"CREATE INDEX idx_multi_format_package_proj_fmt ON multi_format_package(project_id, format)",
		"CREATE INDEX idx_multi_format_version_pkg ON multi_format_version(package_id)",
		"INSERT INTO multi_format_package (project_id, format, native_name) VALUES (1, 'npm', 'left-pad')",
		"INSERT INTO multi_format_version (package_id, version) SELECT id, '1.0.0' FROM multi_format_package",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("setup %q: %v", statement, err)
		}
	}

	path := authoritativeTestSchemaPath()
	for pass := 1; pass <= 2; pass++ {
		if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: db}, path); err != nil {
			t.Fatalf("applyAuthoritativeSchema() pass %d: %v", pass, err)
		}

		var names []string
		rows, err := db.QueryContext(ctx, `
			SELECT c.relname FROM pg_class c
			WHERE c.relnamespace = to_regnamespace(current_schema())
			  AND c.relname LIKE 'multi\_format%'
			UNION ALL
			SELECT conname FROM pg_constraint
			WHERE connamespace = to_regnamespace(current_schema())
			  AND conname LIKE 'multi\_format%'`)
		if err != nil {
			t.Fatalf("pass %d: list legacy names: %v", pass, err)
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatalf("pass %d: scan legacy name: %v", pass, err)
			}
			names = append(names, name)
		}
		rows.Close()
		if len(names) > 0 {
			t.Errorf("pass %d: legacy names left after the rename: %v", pass, names)
		}

		for _, name := range []string{
			"package_repo_package_id_seq",
			"package_repo_package_pkey",
			"package_repo_package_project_id_format_native_name_key",
			"package_repo_version_id_seq",
			"package_repo_version_pkey",
			"package_repo_version_package_id_version_key",
		} {
			var found bool
			if err := db.QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", name).Scan(&found); err != nil {
				t.Fatalf("pass %d: look up %s: %v", pass, name, err)
			}
			if !found {
				t.Errorf("pass %d: %s is missing", pass, name)
			}
		}

		var fkey bool
		if err := db.QueryRowContext(ctx, `
			SELECT EXISTS (SELECT 1 FROM pg_constraint
			WHERE conrelid = to_regclass('package_repo_version')
			  AND conname = 'package_repo_version_package_id_fkey')`).Scan(&fkey); err != nil {
			t.Fatalf("pass %d: look up foreign key: %v", pass, err)
		}
		if !fkey {
			t.Errorf("pass %d: package_repo_version_package_id_fkey is missing", pass)
		}

		var name, version string
		if err := db.QueryRowContext(ctx, `
			SELECT p.native_name, v.version
			FROM package_repo_package p JOIN package_repo_version v ON v.package_id = p.id`).Scan(&name, &version); err != nil {
			t.Fatalf("pass %d: read the migrated rows: %v", pass, err)
		}
		if name != "left-pad" || version != "1.0.0" {
			t.Errorf("pass %d: migrated rows are %s@%s, want left-pad@1.0.0", pass, name, version)
		}
	}

	// the renamed sequence keeps counting after the 2.16 rows
	var nextID int64
	if err := db.QueryRowContext(ctx,
		"INSERT INTO package_repo_package (project_id, format, native_name) VALUES (1, 'npm', 'is-odd') RETURNING id").Scan(&nextID); err != nil {
		t.Fatalf("insert after rename: %v", err)
	}
	if nextID != 2 {
		t.Errorf("new package id is %d, want 2", nextID)
	}

	// a 2.16 core started after the rename (rollback) recreates the legacy tables
	recreate := func(row bool) {
		t.Helper()
		statements := []string{
			"CREATE TABLE multi_format_package (id BIGSERIAL PRIMARY KEY, native_name VARCHAR(512))",
			"CREATE TABLE multi_format_version (id BIGSERIAL PRIMARY KEY, package_id BIGINT REFERENCES multi_format_package(id))",
		}
		if row {
			statements = append(statements, "INSERT INTO multi_format_package (native_name) VALUES ('written-by-2.16')")
		}
		for _, statement := range statements {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				t.Fatalf("recreate legacy tables %q: %v", statement, err)
			}
		}
	}
	legacyExists := func() bool {
		t.Helper()
		var found bool
		if err := db.QueryRowContext(ctx, "SELECT to_regclass('multi_format_package') IS NOT NULL").Scan(&found); err != nil {
			t.Fatalf("look up multi_format_package: %v", err)
		}
		return found
	}

	recreate(false)
	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: db}, path); err != nil {
		t.Fatalf("applyAuthoritativeSchema() with empty legacy tables: %v", err)
	}
	if legacyExists() {
		t.Error("empty legacy tables recreated by a 2.16 core were not dropped")
	}

	recreate(true)
	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: db}, path); err != nil {
		t.Fatalf("applyAuthoritativeSchema() with filled legacy tables: %v", err)
	}
	var legacyRows int
	var legacyVersion bool
	if err := db.QueryRowContext(ctx,
		"SELECT (SELECT count(*) FROM multi_format_package), to_regclass('multi_format_version') IS NOT NULL").Scan(&legacyRows, &legacyVersion); err != nil {
		t.Fatalf("legacy tables holding rows were dropped: %v", err)
	}
	if legacyRows != 1 || !legacyVersion {
		t.Errorf("legacy tables kept %d rows (want 1), multi_format_version kept = %v", legacyRows, legacyVersion)
	}
	var packages int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM package_repo_package").Scan(&packages); err != nil {
		t.Fatalf("count packages: %v", err)
	}
	if packages != 2 {
		t.Errorf("package_repo_package has %d rows, want 2", packages)
	}
}
