-- Harbor Next authoritative schema
--
-- This public, unversioned schema is reconciled after Harbor's numbered
-- migrations every time database migration is enabled. Keep every statement
-- idempotent: this file is intentionally executed more than once and is not
-- tracked in schema_migrations.
--
-- Only additive, data-preserving changes belong here. Destructive changes and
-- large data backfills require a separately reviewed operational procedure.
--
-- branding and identity_providers/robot_identity_providers/claim_rules were
-- formerly release-2.15 migrations 0181/0182; both numbers were later reused
-- by real upstream migrations, so they moved here instead of being renumbered.

-- Branding customization
CREATE TABLE IF NOT EXISTS branding (
    id           INTEGER PRIMARY KEY NOT NULL,
    config       TEXT NOT NULL,
    update_time  TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Workload identity federation
CREATE TABLE IF NOT EXISTS identity_providers (
    id                      SERIAL PRIMARY KEY,
    name                    TEXT NOT NULL,
    description             TEXT,
    issuer                  TEXT NOT NULL,
    audience                TEXT NOT NULL DEFAULT '',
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
    update_time             TIMESTAMP DEFAULT NOW()
);

-- A trusted issuer is identified by issuer plus audience; the application keeps
-- the pair unique, like the name.
ALTER TABLE identity_providers ADD COLUMN IF NOT EXISTS audience TEXT NOT NULL DEFAULT '';

-- PEM CA certificates trusted for the provider's HTTPS requests; empty means the system roots.
ALTER TABLE identity_providers ADD COLUMN IF NOT EXISTS ca_bundle TEXT NOT NULL DEFAULT '';

-- Drops the legacy uniqueness on (issuer, project_id); fresh installs never get it.
ALTER TABLE identity_providers DROP CONSTRAINT IF EXISTS identity_providers_issuer_project_id_key;

CREATE TABLE IF NOT EXISTS robot_identity_providers (
    id                   SERIAL PRIMARY KEY,
    identity_provider_id INT NOT NULL REFERENCES identity_providers(id) ON DELETE CASCADE,
    robot_id             BIGINT NOT NULL REFERENCES robot(id) ON DELETE CASCADE,
    creation_time        TIMESTAMP DEFAULT NOW(),
    UNIQUE (identity_provider_id, robot_id)
);

CREATE TABLE IF NOT EXISTS claim_rules (
    id                   SERIAL PRIMARY KEY,
    identity_provider_id INT NOT NULL REFERENCES identity_providers(id) ON DELETE CASCADE,
    robot_id             BIGINT NOT NULL DEFAULT 0,
    claim_path           TEXT NOT NULL,
    value                TEXT,
    creation_time        TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_claim_rules_lookup
    ON claim_rules (identity_provider_id, claim_path, value, robot_id);

-- Trusted issuers created before the audience column kept it as an issuer-level
-- aud claim rule. Copy it into the column so they keep matching tokens. Only an
-- empty audience with a single aud value is filled, so a later run changes nothing.
-- The aud claim stays, so a core rolled back to before the column still checks it.
UPDATE identity_providers ip
SET audience = cr.value
FROM claim_rules cr
WHERE ip.audience = ''
  AND cr.identity_provider_id = ip.id
  AND cr.robot_id = 0
  AND cr.claim_path = 'aud'
  AND cr.value <> ''
  AND NOT EXISTS (
      SELECT 1
      FROM claim_rules other
      WHERE other.identity_provider_id = ip.id
        AND other.robot_id = 0
        AND other.claim_path = 'aud'
        AND other.value <> cr.value
  )
  -- issuer plus audience must stay unique, so skip a value another trusted
  -- issuer of the same URL already has or would also get
  AND NOT EXISTS (
      SELECT 1
      FROM identity_providers same
      WHERE same.id <> ip.id
        AND same.issuer = ip.issuer
        AND (same.audience = cr.value
             OR (same.audience = ''
                 AND EXISTS (
                     SELECT 1
                     FROM claim_rules sc
                     WHERE sc.identity_provider_id = same.id
                       AND sc.robot_id = 0
                       AND sc.claim_path = 'aud'
                       AND sc.value = cr.value)))
  );

CREATE INDEX IF NOT EXISTS idx_identity_providers_jwks_cache
    ON identity_providers (id, jwks_expires_at, jwks_last_fetch_attempt);

-- Package repositories (npm, Maven): rebuildable Postgres projection over
-- the OCI `_index` control artifact. Authoritative mutable state lives in OCI
-- annotations; these tables are a derived view (reconcilable from `_index`).
-- Formerly numbered migration 0191.
--
-- 2.16 named them multi_format_*; rename in place, with their sequences,
-- indexes and constraints, so upgraded installs keep their rows. Idempotent.
DO $$
DECLARE
    tbl text;
    con record;
    legacy_rows boolean;
BEGIN
    FOREACH tbl IN ARRAY ARRAY['package', 'version'] LOOP
        IF to_regclass('multi_format_' || tbl) IS NOT NULL
           AND to_regclass('package_repo_' || tbl) IS NULL THEN
            EXECUTE format('ALTER TABLE %I RENAME TO %I', 'multi_format_' || tbl, 'package_repo_' || tbl);
        END IF;
        IF to_regclass('multi_format_' || tbl || '_id_seq') IS NOT NULL
           AND to_regclass('package_repo_' || tbl || '_id_seq') IS NULL THEN
            EXECUTE format('ALTER SEQUENCE %I RENAME TO %I',
                'multi_format_' || tbl || '_id_seq', 'package_repo_' || tbl || '_id_seq');
        END IF;
        -- pkey, unique, foreign key and (PostgreSQL 18+) NOT NULL constraints
        FOR con IN
            SELECT c.conname FROM pg_constraint c
             WHERE c.conrelid = to_regclass('package_repo_' || tbl)
               AND c.conname LIKE 'multi\_format\_%'
        LOOP
            IF NOT EXISTS (
                SELECT 1 FROM pg_constraint n
                 WHERE n.conrelid = to_regclass('package_repo_' || tbl)
                   AND n.conname = 'package_repo_' || substr(con.conname, 14)
            ) THEN
                EXECUTE format('ALTER TABLE %I RENAME CONSTRAINT %I TO %I', 'package_repo_' || tbl,
                    con.conname, 'package_repo_' || substr(con.conname, 14));
            END IF;
        END LOOP;
    END LOOP;
    -- a 2.16 core started after the rename (rollback) recreates empty legacy tables
    IF to_regclass('package_repo_package') IS NOT NULL AND to_regclass('multi_format_package') IS NOT NULL THEN
        -- lock first so a running 2.16 core cannot write between the check and the drop
        IF to_regclass('multi_format_version') IS NOT NULL THEN
            LOCK TABLE multi_format_package, multi_format_version IN ACCESS EXCLUSIVE MODE;
        ELSE
            LOCK TABLE multi_format_package IN ACCESS EXCLUSIVE MODE;
        END IF;
        legacy_rows := EXISTS (SELECT 1 FROM multi_format_package);
        IF NOT legacy_rows AND to_regclass('multi_format_version') IS NOT NULL THEN
            legacy_rows := EXISTS (SELECT 1 FROM multi_format_version);
        END IF;
        IF legacy_rows THEN
            RAISE WARNING 'multi_format_package/version hold rows written by a 2.16 core after the rename; kept for a manual merge into package_repo_*';
        ELSE
            DROP TABLE IF EXISTS multi_format_version;
            DROP TABLE multi_format_package;
        END IF;
    END IF;
    IF to_regclass('idx_multi_format_package_proj_fmt') IS NOT NULL
       AND to_regclass('idx_package_repo_package_proj_fmt') IS NULL THEN
        ALTER INDEX idx_multi_format_package_proj_fmt RENAME TO idx_package_repo_package_proj_fmt;
    END IF;
    IF to_regclass('idx_multi_format_version_pkg') IS NOT NULL
       AND to_regclass('idx_package_repo_version_pkg') IS NULL THEN
        ALTER INDEX idx_multi_format_version_pkg RENAME TO idx_package_repo_version_pkg;
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS package_repo_package (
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
);

CREATE TABLE IF NOT EXISTS package_repo_version (
  id BIGSERIAL PRIMARY KEY,
  package_id BIGINT NOT NULL REFERENCES package_repo_package(id) ON DELETE CASCADE,
  version VARCHAR(255) NOT NULL,
  payload_digest VARCHAR(255) NOT NULL DEFAULT '',
  payload_size BIGINT NOT NULL DEFAULT 0,
  yanked BOOLEAN NOT NULL DEFAULT FALSE,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  meta JSONB NOT NULL DEFAULT '{}'::jsonb,
  UNIQUE (package_id, version)
);

CREATE INDEX IF NOT EXISTS idx_package_repo_package_proj_fmt ON package_repo_package(project_id, format);
CREATE INDEX IF NOT EXISTS idx_package_repo_version_pkg ON package_repo_version(package_id);

-- Multi-project (project of projects): ordered sub-project references of a
-- multi-project. A project is marked as a multi-project by the
-- project_metadata key "multi_project" = "true"; this table holds which
-- projects it aggregates and the ranked order used for pull resolution
-- (lower rank resolves first). Sub-projects must not themselves be
-- multi-projects (enforced at the API layer, not by schema).
CREATE TABLE IF NOT EXISTS multi_project_reference (
  id BIGSERIAL PRIMARY KEY,
  multi_project_id BIGINT NOT NULL REFERENCES project(project_id),
  sub_project_id BIGINT NOT NULL REFERENCES project(project_id),
  rank BIGINT NOT NULL DEFAULT 0,
  creation_time TIMESTAMP DEFAULT now(),
  update_time TIMESTAMP DEFAULT now(),
  UNIQUE (multi_project_id, sub_project_id),
  CHECK (multi_project_id <> sub_project_id)
);

CREATE INDEX IF NOT EXISTS idx_multi_project_reference_multi ON multi_project_reference(multi_project_id, rank);
CREATE INDEX IF NOT EXISTS idx_multi_project_reference_sub ON multi_project_reference(sub_project_id);

-- Ranks are dense positions (1..N per multi-project), maintained by the
-- application on every insert/move/delete. Renormalize here so rows written
-- before that invariant existed (or drifted) are compacted; idempotent.
WITH ranked AS (
  SELECT id, ROW_NUMBER() OVER (PARTITION BY multi_project_id ORDER BY rank, id) AS rn
  FROM multi_project_reference
)
UPDATE multi_project_reference m
SET rank = ranked.rn
FROM ranked
WHERE m.id = ranked.id AND m.rank <> ranked.rn;

-- execution.revision is declared int64 in the Go model (src/pkg/task/dao/model.go)
-- while the column stayed integer. 0181 widened p2p_preheat_instance.setup_timestamp,
-- task.status_revision and schedule.revision to bigint and left this one behind, so
-- the model and the column disagree on the only revision column still 32-bit.
-- Unlike schedule.revision, which stores a job check-in unix timestamp and would
-- overflow in 2038, this one is an optimistic-locking counter (revision = revision+1
-- in pkg/task/dao/execution.go) and is widened for consistency with the model, not
-- because it is close to overflowing.
-- Guarded on the current type so repeat runs never rewrite the table.
DO $$
BEGIN
    -- Resolve the schema from the same relation the unqualified ALTER below
    -- resolves to. current_schema() is only the first entry in search_path, so
    -- it would miss an execution table living in a later one and skip the
    -- widening without a word. to_regclass returns NULL when there is no
    -- execution table at all, which leaves the guard false, as it should.
    --
    -- relkind keeps the guard on tables: to_regclass resolves any relation, so
    -- an index named execution earlier in search_path would otherwise match a
    -- pg_attribute row here and send ALTER TABLE at something it cannot alter.
    --
    -- The type is compared after resolving a domain to its base type, so a
    -- column already typed as a domain over bigint keeps the domain and its
    -- constraints instead of having them stripped off by the ALTER.
    IF EXISTS (
        SELECT 1
        FROM pg_attribute a
        JOIN pg_class c ON c.oid = a.attrelid
        JOIN pg_type t ON t.oid = a.atttypid
        WHERE a.attrelid = to_regclass('execution')
          AND c.relkind IN ('r', 'p')
          AND a.attname = 'revision'
          AND a.attnum > 0
          AND NOT a.attisdropped
          AND CASE WHEN t.typtype = 'd' THEN t.typbasetype ELSE a.atttypid END
              <> 'bigint'::regtype
    ) THEN
        ALTER TABLE execution ALTER COLUMN revision TYPE bigint;
    END IF;
END
$$;

-- Linked Projects: project_id links linked_project_id; lower rank is looked up
-- first. Ranks are dense (1..N per project), kept so by the application.
CREATE TABLE IF NOT EXISTS linked_project (
  id BIGSERIAL PRIMARY KEY,
  project_id BIGINT NOT NULL REFERENCES project(project_id),
  linked_project_id BIGINT NOT NULL REFERENCES project(project_id),
  rank BIGINT NOT NULL,
  creation_time TIMESTAMP DEFAULT now(),
  UNIQUE (project_id, linked_project_id),
  CHECK (project_id <> linked_project_id)
);

CREATE INDEX IF NOT EXISTS idx_linked_project_project ON linked_project(project_id, rank);
CREATE INDEX IF NOT EXISTS idx_linked_project_linked ON linked_project(linked_project_id);

-- Lookup order of root: depth-first preorder by rank, each project once at its
-- first position, root first. A visited set and an in-place stack keep dense
-- graphs cheap; a recursive CTE walks every path and explodes on diamonds. A
-- link back to root or to a project already visited is skipped, and so is a
-- deleted project. max_lookup > 0 caps the rows returned. max_depth > 0 keeps
-- only projects at most max_depth links from root by their shortest chain: a
-- breadth-first pass finds them and caches their links, then the same
-- depth-first walk runs over them, so link_path may be longer than the chain.
-- Older signatures are dropped first so calls never hit an ambiguous overload.
DROP FUNCTION IF EXISTS linked_project_lookup(BIGINT, INT);
DROP FUNCTION IF EXISTS linked_project_lookup(BIGINT, BIGINT);
CREATE OR REPLACE FUNCTION linked_project_lookup(root BIGINT, max_lookup BIGINT DEFAULT 0, max_depth BIGINT DEFAULT 0)
RETURNS TABLE (lookup_position BIGINT, project_id BIGINT, link_path BIGINT[])
LANGUAGE plpgsql STABLE AS $$
DECLARE
  -- visited[i] is the project at position i, reached from position parent_pos[i]
  visited BIGINT[] := ARRAY[]::BIGINT[];
  parent_pos INT[] := ARRAY[]::INT[];
  -- stack entries above sp are stale; overwritten in place, never sliced
  stack_ids BIGINT[] := ARRAY[root];
  stack_parent INT[] := ARRAY[0];
  sp INT := 1;
  pos INT := 0;
  cur BIGINT;
  cur_parent INT;
  child BIGINT;
  kids BIGINT[];
  p INT;
  -- with max_depth: reach[i] is within max_depth links; its links, highest
  -- rank first, are link_ids[link_from[i] .. link_from[i] + link_count[i] - 1]
  reach BIGINT[] := ARRAY[root];
  reach_depth INT[] := ARRAY[0];
  link_ids BIGINT[] := ARRAY[]::BIGINT[];
  link_from INT[] := ARRAY[]::INT[];
  link_count INT[] := ARRAY[]::INT[];
  q INT := 0;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM project pr WHERE pr.project_id = root AND NOT pr.deleted) THEN
    RETURN;
  END IF;
  IF max_depth > 0 THEN
    WHILE q < cardinality(reach) LOOP
      q := q + 1;
      SELECT COALESCE(array_agg(l.linked_project_id ORDER BY l.rank DESC, l.id DESC), ARRAY[]::BIGINT[]) INTO kids
      FROM linked_project l
      JOIN project pr ON pr.project_id = l.linked_project_id AND NOT pr.deleted
      WHERE l.project_id = reach[q];
      link_from[q] := cardinality(link_ids) + 1;
      link_count[q] := cardinality(kids);
      link_ids := link_ids || kids;
      CONTINUE WHEN reach_depth[q] >= max_depth;
      FOREACH child IN ARRAY kids LOOP
        IF NOT child = ANY(reach) THEN
          reach := reach || child;
          reach_depth := reach_depth || (reach_depth[q] + 1);
        END IF;
      END LOOP;
    END LOOP;
  END IF;
  WHILE sp > 0 LOOP
    cur := stack_ids[sp];
    cur_parent := stack_parent[sp];
    sp := sp - 1;
    CONTINUE WHEN cur = ANY(visited);
    pos := pos + 1;
    visited[pos] := cur;
    parent_pos[pos] := cur_parent;
    link_path := ARRAY[cur];
    p := cur_parent;
    WHILE p > 0 LOOP
      link_path := visited[p] || link_path;
      p := parent_pos[p];
    END LOOP;
    lookup_position := pos;
    project_id := cur;
    RETURN NEXT;
    EXIT WHEN max_lookup > 0 AND pos >= max_lookup;
    -- links come highest rank first, so the lowest rank pops first
    IF max_depth > 0 THEN
      q := array_position(reach, cur);
      kids := link_ids[link_from[q] : link_from[q] + link_count[q] - 1];
    ELSE
      SELECT COALESCE(array_agg(l.linked_project_id ORDER BY l.rank DESC, l.id DESC), ARRAY[]::BIGINT[]) INTO kids
      FROM linked_project l
      JOIN project pr ON pr.project_id = l.linked_project_id AND NOT pr.deleted
      WHERE l.project_id = cur;
    END IF;
    FOREACH child IN ARRAY kids LOOP
      IF NOT child = ANY(visited) AND (max_depth <= 0 OR child = ANY(reach)) THEN
        sp := sp + 1;
        stack_ids[sp] := child;
        stack_parent[sp] := pos;
      END IF;
    END LOOP;
  END LOOP;
END
$$;

-- Size of linked_project_lookup(root, 0, max_depth), counted breadth-first and
-- stopped at max_count > 0; limit checks need the size, not the order.
CREATE OR REPLACE FUNCTION linked_project_reach_count(root BIGINT, max_count BIGINT, max_depth BIGINT DEFAULT 0)
RETURNS BIGINT
LANGUAGE plpgsql STABLE AS $$
DECLARE
  reach BIGINT[] := ARRAY[root];
  reach_depth INT[] := ARRAY[0];
  q INT := 0;
  child BIGINT;
BEGIN
  IF NOT EXISTS (SELECT 1 FROM project pr WHERE pr.project_id = root AND NOT pr.deleted) THEN
    RETURN 0;
  END IF;
  WHILE q < cardinality(reach) AND (max_count <= 0 OR cardinality(reach) < max_count) LOOP
    q := q + 1;
    CONTINUE WHEN max_depth > 0 AND reach_depth[q] >= max_depth;
    FOR child IN
      SELECT l.linked_project_id FROM linked_project l
      JOIN project pr ON pr.project_id = l.linked_project_id AND NOT pr.deleted
      WHERE l.project_id = reach[q]
    LOOP
      IF NOT child = ANY(reach) THEN
        reach := reach || child;
        reach_depth := reach_depth || (reach_depth[q] + 1);
        EXIT WHEN max_count > 0 AND cardinality(reach) >= max_count;
      END IF;
    END LOOP;
  END LOOP;
  RETURN cardinality(reach);
END
$$;

-- Generated failed-task summary kept apart from the execution-origin status_message
-- so a refresh can replace it when tasks recover.
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_class
        WHERE oid = to_regclass('execution') AND relkind IN ('r', 'p')
    ) THEN
        ALTER TABLE execution ADD COLUMN IF NOT EXISTS task_status_message TEXT NOT NULL DEFAULT '';
    END IF;
END
$$;

-- Client address and User-Agent of the request behind an audit log entry. Upstream
-- v2.16.0 migration 0190 and the harbor-next 0190 from before #701 lack them, so
-- a database that already ran either never gets them. Guarded on the catalog so
-- a repeat run takes no ACCESS EXCLUSIVE lock on audit_log_ext.
DO $$
BEGIN
    IF to_regclass('audit_log_ext') IS NOT NULL THEN
        IF NOT EXISTS (
            SELECT 1 FROM pg_attribute
            WHERE attrelid = to_regclass('audit_log_ext')
              AND attname = 'client_address' AND NOT attisdropped
        ) THEN
            ALTER TABLE audit_log_ext ADD COLUMN client_address varchar(255) DEFAULT '';
        END IF;
        IF NOT EXISTS (
            SELECT 1 FROM pg_attribute
            WHERE attrelid = to_regclass('audit_log_ext')
              AND attname = 'user_agent' AND NOT attisdropped
        ) THEN
            ALTER TABLE audit_log_ext ADD COLUMN user_agent varchar(1024) DEFAULT '';
        END IF;
    END IF;
END
$$;

-- Linked pull audit resources can pass 1024 characters; varchar to text needs no rewrite.
-- Short lock_timeout + retries so a long audit purge cannot queue every audit query behind it.
DO $$
DECLARE
    tries int := 0;
    prev text := current_setting('lock_timeout');
BEGIN
    IF to_regclass('audit_log_ext') IS NULL OR NOT EXISTS (
        SELECT 1 FROM pg_attribute
        WHERE attrelid = to_regclass('audit_log_ext')
          AND attname = 'resource' AND NOT attisdropped
          AND atttypid <> 'text'::regtype
    ) THEN
        RETURN;
    END IF;
    PERFORM set_config('lock_timeout', '2s', true);
    LOOP
        BEGIN
            ALTER TABLE audit_log_ext ALTER COLUMN resource TYPE text;
            EXIT;
        EXCEPTION WHEN lock_not_available THEN
            tries := tries + 1;
            IF tries >= 30 THEN
                RAISE;
            END IF;
            PERFORM pg_sleep(1);
        END;
    END LOOP;
    PERFORM set_config('lock_timeout', prev, true);
END
$$;

-- Policy change notification for the in-memory role policy store
-- (goharbor/harbor#24029). Every core replica reloads its policy when this
-- fires, and compares policy_version on a timer in case a NOTIFY is missed.
-- The trigger sends NOTIFY inside the writing transaction, so a rollback sends
-- nothing; the payload is only the new version and the writing replica.
CREATE TABLE IF NOT EXISTS policy_version (
  only_row    boolean   PRIMARY KEY DEFAULT TRUE,
  version     bigint    NOT NULL DEFAULT 1,
  update_time timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  CONSTRAINT policy_version_single_row CHECK (only_row)
);
INSERT INTO policy_version (only_row) VALUES (TRUE) ON CONFLICT DO NOTHING;

CREATE OR REPLACE FUNCTION harbor_policy_bump() RETURNS void AS $$
DECLARE
  v bigint;
BEGIN
  UPDATE policy_version
     SET version = version + 1, update_time = CURRENT_TIMESTAMP
   WHERE only_row
  RETURNING version INTO v;

  PERFORM pg_notify(
    'harbor_policy',
    v::text || ':' || coalesce(current_setting('harbor.origin', TRUE), '?'));
END;
$$ LANGUAGE plpgsql;

-- Robots write to the same tables, so only rows linked to a project role
-- bump the version; otherwise creating a robot would reload every replica.
-- An UPDATE also checks the old rows: moving a grant away from a project role
-- removes it from the policy.
CREATE OR REPLACE FUNCTION harbor_role_permission_notify() RETURNS trigger AS $$
BEGIN
  IF EXISTS (SELECT 1 FROM changed WHERE role_type = 'project-role') THEN
    PERFORM harbor_policy_bump();
  ELSIF TG_OP = 'UPDATE' THEN
    -- a separate statement: "previous" exists only in the UPDATE trigger
    IF EXISTS (SELECT 1 FROM previous WHERE role_type = 'project-role') THEN
      PERFORM harbor_policy_bump();
    END IF;
  END IF;
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION harbor_permission_policy_notify() RETURNS trigger AS $$
BEGIN
  IF EXISTS (
    SELECT 1
      FROM role_permission rp
      JOIN changed c ON c.id = rp.permission_policy_id
     WHERE rp.role_type = 'project-role'
  ) THEN
    PERFORM harbor_policy_bump();
  END IF;
  RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Statement-level triggers with transition tables, one per event. They are
-- created only when missing: this file runs on every core start, and
-- DROP/CREATE TRIGGER would take an exclusive lock on both tables each time.
DO $$
DECLARE
  t record;
BEGIN
  FOR t IN SELECT * FROM (VALUES
      ('role_permission',   'role_permission_notify_ins',   'INSERT', 'NEW', 'harbor_role_permission_notify'),
      ('role_permission',   'role_permission_notify_upd',   'UPDATE', 'OLD TABLE AS previous NEW', 'harbor_role_permission_notify'),
      ('role_permission',   'role_permission_notify_del',   'DELETE', 'OLD', 'harbor_role_permission_notify'),
      ('permission_policy', 'permission_policy_notify_ins', 'INSERT', 'NEW', 'harbor_permission_policy_notify'),
      ('permission_policy', 'permission_policy_notify_upd', 'UPDATE', 'NEW', 'harbor_permission_policy_notify'),
      ('permission_policy', 'permission_policy_notify_del', 'DELETE', 'OLD', 'harbor_permission_policy_notify')
    ) AS v(tbl, name, event, transition, fn)
  LOOP
    IF NOT EXISTS (
      SELECT 1 FROM pg_trigger
       WHERE tgrelid = to_regclass(t.tbl) AND tgname = t.name
    ) THEN
      EXECUTE format(
        'CREATE TRIGGER %I AFTER %s ON %I REFERENCING %s TABLE AS changed FOR EACH STATEMENT EXECUTE FUNCTION %I()',
        t.name, t.event, t.tbl, t.transition, t.fn);
    END IF;
  END LOOP;
END
$$;

-- Seed default_project_name with library only if it exists and is still unset
INSERT INTO properties (k, v)
SELECT 'default_project_name', 'library'
 WHERE EXISTS (SELECT 1 FROM project WHERE name = 'library' AND NOT deleted)
ON CONFLICT (k) DO NOTHING;

-- Replication: tag each copy with its source revision (revision_tag) and
-- optionally rename the copied repository (dest_repository); linked_projects_mode
-- picks how a rule copies linked projects. Checked through
-- pg_attribute so a repeat run takes no ACCESS EXCLUSIVE lock on replication_policy.
DO $$
BEGIN
    IF to_regclass('replication_policy') IS NOT NULL THEN
        IF NOT EXISTS (
            SELECT 1 FROM pg_attribute
            WHERE attrelid = to_regclass('replication_policy')
              AND attname = 'revision_tag' AND NOT attisdropped
        ) THEN
            ALTER TABLE replication_policy ADD COLUMN revision_tag BOOLEAN NOT NULL DEFAULT FALSE;
        END IF;
        IF NOT EXISTS (
            SELECT 1 FROM pg_attribute
            WHERE attrelid = to_regclass('replication_policy')
              AND attname = 'dest_repository' AND NOT attisdropped
        ) THEN
            ALTER TABLE replication_policy ADD COLUMN dest_repository VARCHAR(256) NOT NULL DEFAULT '';
        END IF;
        IF NOT EXISTS (
            SELECT 1 FROM pg_attribute
            WHERE attrelid = to_regclass('replication_policy')
              AND attname = 'linked_projects_mode' AND NOT attisdropped
        ) THEN
            ALTER TABLE replication_policy ADD COLUMN linked_projects_mode VARCHAR(16) NOT NULL DEFAULT 'plain';
        END IF;
    END IF;
END
$$;

-- Linked Projects: grant linked-project to the shipped projectAdmin role on
-- databases already seeded. A fresh database gets it from the boot seed, and
-- an operator-edited role keeps its edit.
DO $$
BEGIN
    IF to_regclass('role') IS NULL OR to_regclass('permission_policy') IS NULL
       OR NOT EXISTS (SELECT 1 FROM role_permission WHERE role_type = 'project-role' AND role_id = 1) THEN
        RETURN;
    END IF;
    INSERT INTO permission_policy (scope, resource, action, effect)
    SELECT '/project/*', 'linked-project', a.action, 'allow'
      FROM unnest(ARRAY['create', 'read', 'update', 'delete', 'list']) AS a(action)
     WHERE NOT EXISTS (
           SELECT 1 FROM permission_policy pp
            WHERE pp.scope = '/project/*' AND pp.resource = 'linked-project'
              AND pp.action = a.action AND pp.effect = 'allow')
    ON CONFLICT DO NOTHING;
    IF NOT EXISTS (SELECT 1 FROM role WHERE role_id = 1 AND NOT modified) THEN
        RETURN;
    END IF;
    INSERT INTO role_permission (role_type, role_id, permission_policy_id)
    SELECT 'project-role', 1, pp.id
      FROM permission_policy pp
     WHERE pp.scope = '/project/*' AND pp.resource = 'linked-project' AND pp.effect = 'allow'
       AND NOT EXISTS (
           SELECT 1 FROM role_permission rp
            WHERE rp.role_type = 'project-role' AND rp.role_id = 1 AND rp.permission_policy_id = pp.id);
END
$$;
