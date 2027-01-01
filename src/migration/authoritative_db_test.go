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
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/goharbor/harbor/src/lib/dbpool"
	"github.com/goharbor/harbor/src/testing/dbenv"
)

func TestAuthoritativeSchemaAgainstPostgreSQL(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_schema_test_%d", time.Now().UnixNano())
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

	// Legacy tables created by the numbered migrations that harbor_next.sql
	// declares foreign keys against or reconciles in place.
	legacyDependencies := []string{
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)",
		"INSERT INTO project (name) VALUES ('library')",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE execution (id SERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)",
		"CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))",
		"CREATE TABLE registry (id SERIAL PRIMARY KEY)",
		"INSERT INTO registry DEFAULT VALUES",
	}
	for _, statement := range legacyDependencies {
		if _, err := schemaPool.DB().ExecContext(ctx, statement); err != nil {
			t.Fatalf("create legacy dependency: %v", err)
		}
	}

	path := authoritativeTestSchemaPath()
	errCh := make(chan error, 2)
	for range 2 {
		go func() {
			errCh <- applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, path)
		}()
	}
	for range 2 {
		if err := <-errCh; err != nil {
			t.Errorf("applyAuthoritativeSchema() concurrent run returned error: %v", err)
		}
	}

	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, path); err != nil {
		t.Fatalf("applyAuthoritativeSchema() repeat run returned error: %v", err)
	}

	objects := []string{
		"branding",
		"identity_providers",
		"robot_identity_providers",
		"claim_rules",
		"idx_claim_rules_lookup",
		"idx_identity_providers_jwks_cache",
		"package_repo_package",
		"package_repo_version",
		"idx_package_repo_package_proj_fmt",
		"idx_package_repo_version_pkg",
		"policy_version",
		"linked_project",
		"idx_linked_project_project",
		"idx_linked_project_linked",
	}
	for _, object := range objects {
		var exists bool
		if err := schemaPool.DB().QueryRowContext(ctx, "SELECT to_regclass($1) IS NOT NULL", object).Scan(&exists); err != nil {
			t.Errorf("look up %s: %v", object, err)
			continue
		}
		if !exists {
			t.Errorf("authoritative schema object %q does not exist", object)
		}
	}
	for signature, want := range map[string]bool{
		"linked_project_lookup(bigint,bigint,bigint)":      true,
		"linked_project_reach_count(bigint,bigint,bigint)": true,
		"linked_project_lookup(bigint,bigint)":             false,
		"linked_project_lookup(bigint,integer)":            false,
	} {
		var exists bool
		if err := schemaPool.DB().QueryRowContext(ctx, "SELECT to_regprocedure($1) IS NOT NULL", signature).Scan(&exists); err != nil {
			t.Errorf("look up %s: %v", signature, err)
			continue
		}
		if exists != want {
			t.Errorf("function %s exists = %v, want %v", signature, exists, want)
		}
	}

	defaultProject := func() string {
		var v string
		if err := schemaPool.DB().QueryRowContext(ctx, "SELECT v FROM properties WHERE k = 'default_project_name'").Scan(&v); err != nil {
			t.Fatalf("read default_project_name: %v", err)
		}
		return v
	}
	if got := defaultProject(); got != "library" {
		t.Errorf("default_project_name = %q, want library seeded", got)
	}
	if _, err := schemaPool.DB().ExecContext(ctx, "UPDATE properties SET v = '' WHERE k = 'default_project_name'"); err != nil {
		t.Fatalf("clear default_project_name: %v", err)
	}
	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, path); err != nil {
		t.Fatalf("applyAuthoritativeSchema() rerun returned error: %v", err)
	}
	if got := defaultProject(); got != "" {
		t.Errorf("default_project_name = %q after rerun, want admin-cleared value kept", got)
	}

	var triggers int
	if err := schemaPool.DB().QueryRowContext(ctx,
		"SELECT count(*) FROM pg_trigger WHERE tgname LIKE '%_notify_%' AND tgrelid IN (to_regclass('role_permission'), to_regclass('permission_policy'))").
		Scan(&triggers); err != nil {
		t.Fatalf("count policy triggers: %v", err)
	}
	if triggers != 6 {
		t.Errorf("policy notify triggers = %d after repeated runs, want 6", triggers)
	}
	policyVersion := func() int64 {
		var v int64
		if err := schemaPool.DB().QueryRowContext(ctx, "SELECT version FROM policy_version").Scan(&v); err != nil {
			t.Fatalf("read policy_version: %v", err)
		}
		return v
	}
	before := policyVersion()
	if _, err := schemaPool.DB().ExecContext(ctx, "INSERT INTO role_permission (role_type, role_id, permission_policy_id) VALUES ('robotaccount', 1, 1)"); err != nil {
		t.Fatalf("insert robot grant: %v", err)
	}
	if got := policyVersion(); got != before {
		t.Errorf("robot grant bumped policy_version to %d, want %d", got, before)
	}
	if _, err := schemaPool.DB().ExecContext(ctx, "INSERT INTO role_permission (role_type, role_id, permission_policy_id) VALUES ('project-role', 6, 1)"); err != nil {
		t.Fatalf("insert project role grant: %v", err)
	}
	if got := policyVersion(); got != before+1 {
		t.Errorf("project role grant left policy_version at %d, want %d", got, before+1)
	}
	if _, err := schemaPool.DB().ExecContext(ctx, "UPDATE role_permission SET role_type = 'robotaccount' WHERE role_type = 'project-role'"); err != nil {
		t.Fatalf("move project role grant to a robot: %v", err)
	}
	if got := policyVersion(); got != before+2 {
		t.Errorf("moving a grant off a project role left policy_version at %d, want %d", got, before+2)
	}

	columns := map[string][]string{
		"branding": {
			"id", "config", "update_time",
		},
		"identity_providers": {
			"id", "name", "description", "issuer", "audience", "openid_config_url",
			"offline_validation", "supported_algorithms", "claims_supported",
			"jwks_uri", "jwks_keys", "jwks_cached_at", "jwks_expires_at",
			"jwks_last_fetch_attempt", "project_id", "creation_time", "update_time", "ca_bundle",
		},
		"robot_identity_providers": {
			"id", "identity_provider_id", "robot_id", "creation_time",
		},
		"claim_rules": {
			"id", "identity_provider_id", "robot_id", "claim_path", "value", "creation_time",
		},
		"audit_log_ext": {
			"client_address", "user_agent",
		},
		"registry": {
			"signing_keys", "chart_repositories",
		},
	}
	for table, tableColumns := range columns {
		for _, column := range tableColumns {
			var exists bool
			err := schemaPool.DB().QueryRowContext(ctx, `
				SELECT EXISTS (
					SELECT 1
					FROM information_schema.columns
					WHERE table_schema = current_schema()
					  AND table_name = $1
					  AND column_name = $2
				)`, table, column).Scan(&exists)
			if err != nil {
				t.Errorf("look up column %s.%s: %v", table, column, err)
				continue
			}
			if !exists {
				t.Errorf("authoritative schema column %q does not exist", table+"."+column)
			}
		}
	}

	// reconciled in place on a table the numbered migrations own
	var revisionType string
	err = schemaPool.DB().QueryRowContext(ctx, `
		SELECT data_type
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'execution'
		  AND column_name = 'revision'`).Scan(&revisionType)
	if err != nil {
		t.Errorf("look up execution.revision type: %v", err)
	} else if revisionType != "bigint" {
		t.Errorf("execution.revision is %q, want bigint", revisionType)
	}

	// added to a table the numbered migrations own, which already has rows
	var signingKeysType, signingKeysNullable string
	err = schemaPool.DB().QueryRowContext(ctx, `
		SELECT data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'registry'
		  AND column_name = 'signing_keys'`).Scan(&signingKeysType, &signingKeysNullable)
	if err != nil {
		t.Errorf("look up registry.signing_keys type: %v", err)
	} else if signingKeysType != "text" || signingKeysNullable != "YES" {
		t.Errorf("registry.signing_keys is %q nullable=%q, want text nullable=YES", signingKeysType, signingKeysNullable)
	}
	var nullKeys int
	if err := schemaPool.DB().QueryRowContext(ctx, "SELECT count(*) FROM registry WHERE signing_keys IS NULL").Scan(&nullKeys); err != nil {
		t.Errorf("count registry rows: %v", err)
	} else if nullKeys != 1 {
		t.Errorf("existing registry rows with NULL signing_keys = %d, want 1", nullKeys)
	}
}

// claim_rule_match fails closed on NULL issuer keys, empties on TRUNCATE, and a
// re-apply leaves the claim_rules triggers in place instead of recreating them.
func TestClaimRuleMatchFailsClosedAndKeepsTriggers(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_claim_match_%d", time.Now().UnixNano())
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

	for _, statement := range []string{
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE execution (id SERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)",
		"CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("create legacy dependency: %v", err)
		}
	}

	path := authoritativeTestSchemaPath()
	triggers := func() string {
		var oids string
		if err := db.QueryRowContext(ctx, `SELECT string_agg(tgname || '=' || oid, ',' ORDER BY tgname)
			FROM pg_trigger WHERE tgrelid = 'claim_rules'::regclass AND NOT tgisinternal`).Scan(&oids); err != nil {
			t.Fatalf("list claim_rules triggers: %v", err)
		}
		return oids
	}
	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: db}, path); err != nil {
		t.Fatalf("first applyAuthoritativeSchema(): %v", err)
	}
	first := triggers()
	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: db}, path); err != nil {
		t.Fatalf("second applyAuthoritativeSchema(): %v", err)
	}
	if second := triggers(); second != first {
		t.Errorf("re-apply recreated triggers: %s, then %s", first, second)
	}

	for _, statement := range []string{
		"INSERT INTO robot (id) VALUES (7)",
		"INSERT INTO identity_providers (name, issuer) VALUES ('ci', 'https://issuer.example')",
		"INSERT INTO robot_identity_providers (identity_provider_id, robot_id) SELECT id, 7 FROM identity_providers",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'harbor' FROM identity_providers",
		"INSERT INTO claim_rules (identity_provider_id, robot_id, claim_path, value) SELECT id, 7, 'repo', 'a' FROM identity_providers",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("seed claim rules: %v", err)
		}
	}

	match := func(issuerKeys string) (missing *string, robot *int64) {
		if err := db.QueryRowContext(ctx, `SELECT missing_claim_path, matched_robot_id
			FROM claim_rule_match_robot((SELECT id FROM identity_providers), `+issuerKeys+`, ARRAY[claim_rule_key('repo', 'a')])`).Scan(&missing, &robot); err != nil {
			t.Fatalf("claim_rule_match_robot(%s): %v", issuerKeys, err)
		}
		return missing, robot
	}
	for _, keys := range []string{"NULL", "'{}'::text[]", "ARRAY[NULL]::text[]", "ARRAY['x', NULL]"} {
		if missing, _ := match(keys); missing == nil || *missing != "aud" {
			t.Errorf("issuer keys %s: missing claim = %v, want aud", keys, missing)
		}
	}
	if missing, robot := match("ARRAY[claim_rule_key('aud', 'harbor')]"); missing != nil || robot == nil || *robot != 7 {
		t.Errorf("all claims present: missing = %v, robot = %v, want nil, 7", missing, robot)
	}

	if _, err := db.ExecContext(ctx, "TRUNCATE claim_rules"); err != nil {
		t.Fatalf("truncate claim_rules: %v", err)
	}
	if _, robot := match("ARRAY[claim_rule_key('aud', 'harbor')]"); robot != nil {
		t.Errorf("after TRUNCATE robot %d still matches", *robot)
	}
}

// The revision guard resolves the execution table through search_path rather
// than current_schema(). This puts execution in a schema that is NOT first in
// search_path, which is where the original guard read false and skipped the
// widening in silence.
func TestExecutionRevisionGuardResolvesThroughSearchPath(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	suffix := time.Now().UnixNano()
	first := fmt.Sprintf("harbor_next_first_%d", suffix)
	later := fmt.Sprintf("harbor_next_later_%d", suffix)
	for _, name := range []string{first, later} {
		if _, err := adminPool.DB().ExecContext(ctx, "CREATE SCHEMA "+name); err != nil {
			t.Fatalf("create schema %s: %v", name, err)
		}
		t.Cleanup(func() {
			if _, err := adminPool.DB().ExecContext(ctx, "DROP SCHEMA "+name+" CASCADE"); err != nil {
				t.Errorf("drop schema %s: %v", name, err)
			}
		})
	}

	cfg.MaxOpenConns = 4
	schemaPool, err := dbpool.New(ctx, cfg, func(poolCfg *pgxpool.Config) {
		poolCfg.ConnConfig.RuntimeParams["search_path"] = first + ", " + later
	})
	if err != nil {
		t.Fatalf("create schema database pool: %v", err)
	}
	t.Cleanup(schemaPool.Close)

	// execution lives only in the later schema, which is the case the old
	// current_schema() guard could not see
	setup := []string{
		fmt.Sprintf("CREATE TABLE %s.execution (id SERIAL PRIMARY KEY, revision INTEGER)", later),
		fmt.Sprintf("CREATE TABLE %s.role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)", later),
		fmt.Sprintf("CREATE TABLE %s.permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))", later),
		fmt.Sprintf("CREATE TABLE %s.robot (id BIGSERIAL PRIMARY KEY)", first),
		fmt.Sprintf("CREATE TABLE %s.audit_log_ext (id BIGSERIAL PRIMARY KEY)", first),
		fmt.Sprintf("CREATE TABLE %s.project (project_id SERIAL PRIMARY KEY, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)", first),
		fmt.Sprintf("CREATE TABLE %s.properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)", first),
	}
	for _, statement := range setup {
		if _, err := schemaPool.DB().ExecContext(ctx, statement); err != nil {
			t.Fatalf("setup %q: %v", statement, err)
		}
	}

	if _, err := schemaPool.DB().ExecContext(ctx,
		fmt.Sprintf("INSERT INTO %s.execution (revision) VALUES (7)", later)); err != nil {
		t.Fatalf("seed execution row: %v", err)
	}

	path := authoritativeTestSchemaPath()
	// twice over: the widening must happen, and the repeat must not undo it
	for pass := 1; pass <= 2; pass++ {
		if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, path); err != nil {
			t.Fatalf("applyAuthoritativeSchema() pass %d: %v", pass, err)
		}

		var revisionType string
		if err := schemaPool.DB().QueryRowContext(ctx, `
			SELECT data_type
			FROM information_schema.columns
			WHERE table_schema = $1
			  AND table_name = 'execution'
			  AND column_name = 'revision'`, later).Scan(&revisionType); err != nil {
			t.Fatalf("look up execution.revision type on pass %d: %v", pass, err)
		}
		if revisionType != "bigint" {
			t.Fatalf("pass %d: execution.revision is %q, want bigint", pass, revisionType)
		}

		var revision int64
		if err := schemaPool.DB().QueryRowContext(ctx,
			fmt.Sprintf("SELECT revision FROM %s.execution", later)).Scan(&revision); err != nil {
			t.Fatalf("read seeded revision on pass %d: %v", pass, err)
		}
		if revision != 7 {
			t.Errorf("pass %d: seeded revision is %d, want 7 preserved across the widening", pass, revision)
		}
	}
}

// A relation named execution or registry that is not a table must not take
// the schema apply down with it. to_regclass resolves any relation, so an index of that
// name earlier in search_path shadows the table; the guard declines rather
// than sending ALTER TABLE at an index, which would abort the whole file.
func TestExecutionRevisionGuardIgnoresNonTableRelations(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_shadow_%d", time.Now().UnixNano())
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

	for _, statement := range []string{
		"CREATE TABLE decoy (id BIGSERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE INDEX execution ON decoy (revision)",
		"CREATE INDEX registry ON decoy (id)",
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)",
		"CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))",
	} {
		if _, err := schemaPool.DB().ExecContext(ctx, statement); err != nil {
			t.Fatalf("setup %q: %v", statement, err)
		}
	}

	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, authoritativeTestSchemaPath()); err != nil {
		t.Fatalf("applyAuthoritativeSchema() with a shadowing index returned error: %v", err)
	}
}

// A trusted issuer is identified by issuer plus audience, and the application
// keeps that pair unique. Databases created by the earlier revision of the
// authoritative schema have identity_providers without the audience column and
// with UNIQUE (issuer, project_id), which would block a second audience of one
// issuer in a project. The schema apply must add the column and drop the
// constraint, and the repeat must leave both as they are.
func TestIdentityProvidersAudienceReconcilesLegacyTable(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_audience_%d", time.Now().UnixNano())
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

	// identity_providers as the previous revision of harbor_next.sql created it
	for _, statement := range []string{
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, owner_id INTEGER, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE retention_policy (id SERIAL PRIMARY KEY, scope_level VARCHAR(20), scope_reference INTEGER, data TEXT)",
		"CREATE TABLE execution (id SERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255), role_id BIGINT, permission_policy_id BIGINT)",
		"CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255), resource VARCHAR(255), action VARCHAR(255), effect VARCHAR(255))",
		`CREATE TABLE identity_providers (
			id                      SERIAL PRIMARY KEY,
			name                    TEXT NOT NULL,
			description             TEXT,
			issuer                  TEXT NOT NULL,
			openid_config_url       TEXT,
			offline_validation      BOOLEAN NOT NULL DEFAULT FALSE,
			supported_algorithms    TEXT,
			claims_supported        TEXT,
			jwks_uri                TEXT,
			jwks_keys               JSONB,
			jwks_cached_at          TIMESTAMP,
			jwks_expires_at         TIMESTAMP,
			jwks_last_fetch_attempt TIMESTAMP,
			project_id              INT NOT NULL DEFAULT 0,
			creation_time           TIMESTAMP DEFAULT NOW(),
			update_time             TIMESTAMP DEFAULT NOW(),
			UNIQUE (issuer, project_id)
		)`,
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('legacy', 'https://issuer.example.com', 1)",
		`CREATE TABLE claim_rules (
			id                   SERIAL PRIMARY KEY,
			identity_provider_id INT NOT NULL REFERENCES identity_providers(id) ON DELETE CASCADE,
			robot_id             BIGINT NOT NULL DEFAULT 0,
			claim_path           TEXT NOT NULL,
			value                TEXT,
			creation_time        TIMESTAMP DEFAULT NOW()
		)`,
		// audience kept as the issuer-level aud claim before the column existed
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('aud-claim', 'https://aud.example.com', 0)",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'harbor' FROM identity_providers WHERE name = 'aud-claim'",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'sub', 'ci' FROM identity_providers WHERE name = 'aud-claim'",
		// two issuer-level aud values cannot pick one audience
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('two-auds', 'https://two.example.com', 0)",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'a' FROM identity_providers WHERE name = 'two-auds'",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'b' FROM identity_providers WHERE name = 'two-auds'",
		// a robot-level aud rule is not the trusted issuer's audience
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('robot-aud', 'https://robot.example.com', 0)",
		"INSERT INTO claim_rules (identity_provider_id, robot_id, claim_path, value) SELECT id, 7, 'aud', 'robot' FROM identity_providers WHERE name = 'robot-aud'",
		// one issuer URL in two projects with the same aud cannot both take it
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('shared-1', 'https://shared.example.com', 1)",
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('shared-2', 'https://shared.example.com', 2)",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'shared' FROM identity_providers WHERE name LIKE 'shared-%'",
		// a same-URL sibling that is ineligible (multiple aud values) does not disqualify an eligible sibling (#1282)
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('sibling-eligible', 'https://sibling.example.com', 1)",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'alpha' FROM identity_providers WHERE name = 'sibling-eligible'",
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('sibling-ineligible', 'https://sibling.example.com', 2)",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'alpha' FROM identity_providers WHERE name = 'sibling-ineligible'",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'beta' FROM identity_providers WHERE name = 'sibling-ineligible'",
	} {
		if _, err := schemaPool.DB().ExecContext(ctx, statement); err != nil {
			t.Fatalf("setup %q: %v", statement, err)
		}
	}

	var legacyConstraint bool
	if err := schemaPool.DB().QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_constraint
			WHERE conrelid = to_regclass('identity_providers')
			  AND conname = 'identity_providers_issuer_project_id_key'
		)`).Scan(&legacyConstraint); err != nil {
		t.Fatalf("look up legacy constraint: %v", err)
	}
	if !legacyConstraint {
		t.Fatalf("legacy fixture does not carry identity_providers_issuer_project_id_key; the test proves nothing")
	}

	path := authoritativeTestSchemaPath()
	for pass := 1; pass <= 2; pass++ {
		if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, path); err != nil {
			t.Fatalf("applyAuthoritativeSchema() pass %d: %v", pass, err)
		}

		for _, column := range []string{"audience", "ca_bundle"} {
			var dataType, isNullable, columnDefault string
			if err := schemaPool.DB().QueryRowContext(ctx, `
				SELECT data_type, is_nullable, COALESCE(column_default, '')
				FROM information_schema.columns
				WHERE table_schema = current_schema()
				  AND table_name = 'identity_providers'
				  AND column_name = $1`, column).Scan(&dataType, &isNullable, &columnDefault); err != nil {
				t.Fatalf("pass %d: look up identity_providers.%s: %v", pass, column, err)
			}
			if dataType != "text" || isNullable != "NO" || columnDefault != "''::text" {
				t.Errorf("pass %d: identity_providers.%s is %s nullable=%s default=%s, want text NOT NULL DEFAULT ''",
					pass, column, dataType, isNullable, columnDefault)
			}
		}

		var constraintExists bool
		if err := schemaPool.DB().QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_constraint
				WHERE conrelid = to_regclass('identity_providers')
				  AND conname = 'identity_providers_issuer_project_id_key'
			)`).Scan(&constraintExists); err != nil {
			t.Fatalf("pass %d: look up legacy constraint: %v", pass, err)
		}
		if constraintExists {
			t.Errorf("pass %d: identity_providers_issuer_project_id_key still exists", pass)
		}

		// rows written before the column existed take their single issuer-level aud
		// claim as the audience and otherwise keep the empty default
		for name, want := range map[string]string{
			"legacy":             "",
			"aud-claim":          "harbor",
			"two-auds":           "",
			"robot-aud":          "",
			"shared-1":           "",
			"shared-2":           "",
			"sibling-eligible":   "alpha",
			"sibling-ineligible": "",
		} {
			var audience string
			if err := schemaPool.DB().QueryRowContext(ctx,
				"SELECT audience FROM identity_providers WHERE name = $1", name).Scan(&audience); err != nil {
				t.Fatalf("pass %d: read %s row: %v", pass, name, err)
			}
			if audience != want {
				t.Errorf("pass %d: %s row audience is %q, want %q", pass, name, audience, want)
			}
		}

		// claims are left as they were
		for name, want := range map[string]string{
			"aud-claim":          "aud,sub",
			"two-auds":           "aud,aud",
			"robot-aud":          "aud",
			"shared-1":           "aud",
			"shared-2":           "aud",
			"sibling-eligible":   "aud",
			"sibling-ineligible": "aud,aud",
		} {
			var paths string
			if err := schemaPool.DB().QueryRowContext(ctx, `
				SELECT COALESCE(string_agg(cr.claim_path, ',' ORDER BY cr.claim_path), '')
				FROM claim_rules cr
				JOIN identity_providers ip ON ip.id = cr.identity_provider_id
				WHERE ip.name = $1`, name).Scan(&paths); err != nil {
				t.Fatalf("pass %d: read %s claim rules: %v", pass, name, err)
			}
			if paths != want {
				t.Errorf("pass %d: %s claim rules are %q, want %q", pass, name, paths, want)
			}
		}
	}

	// a legacy aud equal to the audience another trusted issuer of the same URL
	// already has is not taken over
	for _, statement := range []string{
		"INSERT INTO identity_providers (name, issuer, project_id) VALUES ('late', 'https://aud.example.com', 3)",
		"INSERT INTO claim_rules (identity_provider_id, claim_path, value) SELECT id, 'aud', 'harbor' FROM identity_providers WHERE name = 'late'",
	} {
		if _, err := schemaPool.DB().ExecContext(ctx, statement); err != nil {
			t.Fatalf("setup %q: %v", statement, err)
		}
	}
	if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: schemaPool.DB()}, path); err != nil {
		t.Fatalf("applyAuthoritativeSchema() with a colliding legacy issuer: %v", err)
	}
	var lateAudience string
	if err := schemaPool.DB().QueryRowContext(ctx,
		"SELECT audience FROM identity_providers WHERE name = 'late'").Scan(&lateAudience); err != nil {
		t.Fatalf("read late row: %v", err)
	}
	if lateAudience != "" {
		t.Errorf("late row audience is %q, want it left empty next to aud-claim", lateAudience)
	}

	// two audiences of one issuer in one project, which the dropped constraint forbade
	if _, err := schemaPool.DB().ExecContext(ctx,
		"INSERT INTO identity_providers (name, issuer, audience, project_id) VALUES ('second', 'https://issuer.example.com', 'harbor', 1)"); err != nil {
		t.Errorf("insert second audience of the same issuer in the same project: %v", err)
	}
}

// The cleanup block drops every project group row and leaves the Linked
// Projects (linked-project) grants alone.
func TestProjectGroupCleanupKeepsLinkedProjects(t *testing.T) {
	ctx := context.Background()
	cfg := dbenv.PostgreSQLConfig()
	adminPool, err := dbpool.New(ctx, cfg)
	if err != nil {
		t.Fatalf("create admin database pool: %v", err)
	}
	t.Cleanup(adminPool.Close)

	schemaName := fmt.Sprintf("harbor_next_project_group_%d", time.Now().UnixNano())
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

	// permission tables with the constraints of 0050_2.2.0_schema.up.sql
	for _, statement := range []string{
		"CREATE TABLE robot (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE audit_log_ext (id BIGSERIAL PRIMARY KEY)",
		"CREATE TABLE project (project_id SERIAL PRIMARY KEY, owner_id INTEGER, name VARCHAR(255), deleted BOOLEAN NOT NULL DEFAULT false)",
		"CREATE TABLE properties (id SERIAL PRIMARY KEY, k VARCHAR(64) NOT NULL UNIQUE, v VARCHAR(128) NOT NULL)",
		"CREATE TABLE execution (id SERIAL PRIMARY KEY, revision INTEGER)",
		"CREATE TABLE project_metadata (id SERIAL PRIMARY KEY, project_id INT NOT NULL, name VARCHAR(255) NOT NULL, value VARCHAR(255), UNIQUE (project_id, name))",
		`CREATE TABLE role_permission (id BIGSERIAL PRIMARY KEY, role_type VARCHAR(255) NOT NULL, role_id BIGINT NOT NULL,
			permission_policy_id BIGINT NOT NULL, creation_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT unique_role_permission UNIQUE (role_type, role_id, permission_policy_id))`,
		`CREATE TABLE permission_policy (id BIGSERIAL PRIMARY KEY, scope VARCHAR(255) NOT NULL, resource VARCHAR(255),
			action VARCHAR(255), effect VARCHAR(255), creation_time TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT unique_rbac_policy UNIQUE (scope, resource, action, effect))`,
		"CREATE TABLE multi_project_reference (id BIGSERIAL PRIMARY KEY, multi_project_id BIGINT, sub_project_id BIGINT)",
		"INSERT INTO multi_project_reference (multi_project_id, sub_project_id) VALUES (1, 2)",
		"INSERT INTO properties (k, v) VALUES ('enable_commercial_multi_format_artifacts', 'true')",
		`INSERT INTO project_metadata (project_id, name, value) VALUES
			(1, 'multi_project', 'true'), (1, 'public', 'false'), (2, 'composite_project', 'true'),
			(3, 'multi_project', 'true'), (3, 'composite_project', 'true'),
			(4, 'is_project_group', 'true'), (4, 'multi_project', 'true')`,
		`INSERT INTO permission_policy (id, scope, resource, action, effect) VALUES
			(1, '/project/*', 'sub-project', 'list', 'allow'),
			(2, '/project/*', 'sub-project', 'create', 'allow'),
			(3, '/project/*', 'linked-project', 'create', 'allow'),
			(4, '/project/2', 'linked-project', 'read', ''),
			(5, '/project/9', 'sub-project', 'list', NULL),
			(6, '/project/9', 'sub-project', 'list', NULL),
			(7, '/project/9', 'linked-project', 'list', NULL),
			(8, '/project/9', 'grouped-project', 'list', NULL),
			(9, '/project/1', 'repository', 'pull', 'allow')`,
		`INSERT INTO role_permission (role_type, role_id, permission_policy_id) VALUES
			('project-role', 1, 1), ('project-role', 1, 2), ('project-role', 1, 3),
			('project-role', 6, 4), ('robotaccount', 10, 2), ('robotaccount', 10, 9),
			('robotaccount', 30, 5), ('robotaccount', 30, 6), ('robotaccount', 30, 7), ('project-role', 31, 5)`,
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			t.Fatalf("prepare old rows: %v", err)
		}
	}

	path := authoritativeTestSchemaPath()
	for pass := 1; pass <= 2; pass++ {
		if err := applyAuthoritativeSchema(ctx, sqlSchemaDB{db: db}, path); err != nil {
			t.Fatalf("pass %d: applyAuthoritativeSchema(): %v", pass, err)
		}

		var table *string
		var groupKeys, groupPolicies, orphans int
		if err := db.QueryRowContext(ctx, `SELECT
			to_regclass('multi_project_reference')::text,
			(SELECT count(*) FROM project_metadata WHERE name IN ('is_project_group', 'multi_project', 'composite_project')),
			(SELECT count(*) FROM permission_policy WHERE resource IN ('grouped-project', 'sub-project')),
			(SELECT count(*) FROM role_permission rp LEFT JOIN permission_policy p ON p.id = rp.permission_policy_id WHERE p.id IS NULL)`,
		).Scan(&table, &groupKeys, &groupPolicies, &orphans); err != nil {
			t.Fatalf("pass %d: count group rows: %v", pass, err)
		}
		if table != nil || groupKeys != 0 || groupPolicies != 0 || orphans != 0 {
			t.Fatalf("pass %d: table=%v group keys=%d group policies=%d orphan grants=%d, want nil, 0, 0, 0",
				pass, table, groupKeys, groupPolicies, orphans)
		}

		var publicValue string
		if err := db.QueryRowContext(ctx, "SELECT value FROM project_metadata WHERE project_id = 1 AND name = 'public'").Scan(&publicValue); err != nil || publicValue != "false" {
			t.Fatalf("pass %d: project 1 public = %q (%v), want false", pass, publicValue, err)
		}

		var switches string
		if err := db.QueryRowContext(ctx, "SELECT string_agg(k || '=' || v, ',' ORDER BY k) FROM properties WHERE k LIKE 'enable_commercial_%'").Scan(&switches); err != nil {
			t.Fatalf("pass %d: read switches: %v", pass, err)
		}
		if switches != "enable_commercial_package_repositories=true" {
			t.Fatalf("pass %d: switches = %q, want enable_commercial_package_repositories=true", pass, switches)
		}
		// a stale legacy key must not overwrite the migrated one on the next pass
		if _, err := db.ExecContext(ctx, "INSERT INTO properties (k, v) VALUES ('enable_commercial_multi_format_artifacts', 'false')"); err != nil {
			t.Fatalf("pass %d: reinsert legacy switch: %v", pass, err)
		}

		rows, err := db.QueryContext(ctx, `SELECT rp.role_type || ':' || rp.role_id || ' ' || p.scope || ' ' || p.resource || ':' || p.action
			FROM role_permission rp JOIN permission_policy p ON p.id = rp.permission_policy_id ORDER BY 1`)
		if err != nil {
			t.Fatalf("pass %d: list grants: %v", pass, err)
		}
		var grants []string
		for rows.Next() {
			var grant string
			if err := rows.Scan(&grant); err != nil {
				t.Fatalf("pass %d: scan grant: %v", pass, err)
			}
			grants = append(grants, grant)
		}
		if err := rows.Close(); err != nil {
			t.Fatalf("pass %d: close grants: %v", pass, err)
		}
		want := []string{
			"project-role:1 /project/* linked-project:create",
			"project-role:6 /project/2 linked-project:read",
			"robotaccount:10 /project/1 repository:pull",
			"robotaccount:30 /project/9 linked-project:list",
		}
		if fmt.Sprint(grants) != fmt.Sprint(want) {
			t.Fatalf("pass %d: grants = %q, want %q", pass, grants, want)
		}
	}
}

func authoritativeTestSchemaPath() string {
	if dir := os.Getenv("POSTGRES_MIGRATION_SCRIPTS_PATH"); dir != "" {
		return filepath.Join(dir, authoritativeSchemaFile)
	}
	return filepath.Join("..", "..", "make", "migrations", "postgresql", authoritativeSchemaFile)
}
