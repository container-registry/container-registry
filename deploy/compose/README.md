# Harbor Compose

Minimal Docker Compose deployment for Harbor

## Prerequisites

- Docker Engine 24+ with Compose v2.24+
- Harbor images — pulled from `8gears.container-registry.com/8gcr/` by default, or built locally with `task image:all-images`

## Quick Start

```bash
cd deploy/compose

# 1. Configure environment
cp .env.example .env
# Edit .env — set EXT_ENDPOINT, TLS_CERT, TLS_KEY, and all secrets

# 2. Generate token signing key (must be PKCS#1 / "RSA PRIVATE KEY" format)
openssl genpkey -algorithm RSA -outform PEM -pkeyopt rsa_keygen_bits:4096 \
  | openssl rsa -traditional -out config/token_service_key.pem
chmod 644 config/token_service_key.pem   # container UID 10000 ≠ host UID → needs world-readable

# 3. Generate the secret key Core uses to encrypt stored credentials (exactly 16 alphanumeric chars).
#    Generated once; see "Secret Key" below before touching an existing one.
[ -f config/secret_key ] || openssl rand -base64 32 | tr -dc 'A-Za-z0-9' | head -c 16 > config/secret_key
chmod 644 config/secret_key

# 4. Start
docker compose up -d

# 5. Verify
docker compose ps
curl https://registry.example.com/api/v2.0/systeminfo
```

## Secret Key

`config/secret_key` is the AES key Core uses to encrypt credentials stored in
the database (replication endpoints, scanner credentials, OIDC secrets). It
belongs to the database for the lifetime of the install: back it up together
with the `postgres-data` volume and never regenerate it while that volume
exists. With a different key Harbor cannot decrypt the stored credentials, the
same invariant the Helm chart documents for `secretKey` in
[`deploy/chart/docs/MIGRATION.md`](../chart/docs/MIGRATION.md).

**Upgrading an existing deployment.** Compose files before this one did not
mount the key, so an existing install has no `config/secret_key`. Create it once
with step 3 above before the first `docker compose up` on the new version, then
keep it. The mount is declared with `create_host_path: false`, so a missing
file fails the start instead of being created as an empty directory.

## PostgreSQL 18

The bundled database runs `postgres:18-alpine`. The `postgres-data` volume is
mounted at `/var/lib/postgresql` and the data lives in `18/docker` inside it,
the layout the PostgreSQL 18 image expects. The version is fixed in the compose
file and `POSTGRES_VERSION` is no longer read, because an older image on this
mount would ignore the existing data and start an empty database.

The compose file starts postgres with `-c max_connections=1024`, the value
upstream's harbor-db image uses, which overrides `postgresql.conf` and
`ALTER SYSTEM`. To change it, edit the `command` of the `postgresql` service or
use a compose override file.

Swapping the image does not upgrade a data directory. On a volume created by an
earlier compose file (PostgreSQL 16, or 15 if you pinned it), the PostgreSQL 18
container refuses to start and logs that it found data from an older version.
Move the data over with a dump and restore before you update the compose file:

```bash
cd deploy/compose

# 1. With the OLD compose file: stop Harbor, keep only the database running
docker compose down
docker compose up -d --wait postgresql

# 2. Dump the Harbor database as the configured user (DB_USER, DB_NAME)
docker compose exec -T postgresql \
  sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > harbor.sql
grep -q -- '-- PostgreSQL database dump complete' harbor.sql && echo "dump OK"

# 3. Remove the old volume, guarded so it only happens after a complete dump
project=$(docker compose config | sed -n 's/^name: //p')
docker compose down
grep -q -- '-- PostgreSQL database dump complete' harbor.sql \
  && docker volume rm "${project}_postgres-data"

# 4. Update to the new compose file, then restore into the fresh PostgreSQL 18
docker compose up -d --wait postgresql
docker compose exec -T postgresql \
  sh -c 'psql -v ON_ERROR_STOP=1 -q -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < harbor.sql > /dev/null \
  && echo "restore OK"

# 5. Start Harbor
docker compose up -d
```

Remove the old volume only after step 2 printed `dump OK`. Without it, keep
the old volume and the old compose file and look into the error first. If step
4 does not print `restore OK`, run `docker compose down`, remove the new volume
the same way as in step 3 and repeat step 4. Keep `harbor.sql` and
`config/secret_key` together until the upgraded Harbor works.

## Move from Upstream Harbor

These steps move a Harbor installed with the upstream installer (bundled
database, registry data on local disk) to this compose file on the same host.
They were tested from upstream 2.14.6, 2.15.5 and 2.16.0. External databases and
object storage are not covered. `/data` stands for the `data_volume` in
`harbor.yml`. The steps only read from it, so the old install can be started
again if something fails.

```bash
# 1. In the upstream installer directory: stop Harbor and dump the database
docker compose down
docker compose up -d postgresql
until docker compose exec -T postgresql pg_isready -U postgres; do sleep 2; done
docker compose exec -T postgresql pg_dump -U postgres -d registry > harbor.sql &&
grep -q -- '-- PostgreSQL database dump complete' harbor.sql && echo "dump OK" &&
docker compose down

# 2. After "dump OK", in deploy/compose: move harbor.sql here, create .env as in
#    the Quick Start, and take over both keys instead of generating new ones
mkdir -p config
sudo cat /data/secret/keys/secretkey > config/secret_key
sudo cat /data/secret/core/private_key.pem > config/token_service_key.pem
chmod 644 config/secret_key config/token_service_key.pem

# 3. Restore the database, copy the registry data and start Harbor. Each command
#    runs only if the one before it worked. Core migrates the database on its
#    first start
project=$(docker compose config | sed -n 's/^name: //p')
grep -q -- '-- PostgreSQL database dump complete' harbor.sql &&
docker compose up -d --wait postgresql &&
docker compose exec -T postgresql \
  sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -q -v ON_ERROR_STOP=1' < harbor.sql &&
docker compose create registry &&
docker run --rm -v /data/registry:/from:ro -v "${project}_registry-data:/to" \
  docker.io/library/postgres:18-alpine cp -a /from/. /to/ &&
docker compose up -d
```

Users keep their passwords, including `admin`: `HARBOR_ADMIN_PASSWORD` in `.env`
is ignored once the database has one. Other `harbor.yml` settings, such as the
certificate and proxy, have to be set again in `.env`. Webhooks to private
addresses are blocked by default here. If you use them, set
`HARBOR_WEBHOOK_EGRESS_POLICY=block_restricted` in `.env` before step 3.

## Core Stops with `Dirty database version`

Do not stop core during the first start after an upgrade. It migrates the
database then. On a large database `docker compose up -d` can report core as
unhealthy while the migration is still running. Leave it running, and run
`docker compose up -d` again when `docker compose ps` shows core as healthy.

If core was stopped during the migration to 2.16, it exits on every later start
with `Dirty database version 190. Fix and force version.` That migration runs in
one transaction and is safe to run again, so go back to version 181 and let core
repeat it:

```bash
cd deploy/compose

# 1. Stop core, jobservice and the portal. Check that the interrupted migration
#    has left the database: repeat the query until it returns no rows
docker compose stop core jobservice portal
docker compose exec -T postgresql sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <<'SQL'
SELECT pid, state, left(query, 60) FROM pg_stat_activity
WHERE datname = current_database() AND query ~ 'artifact_accessory ADD COLUMN' AND pid <> pg_backend_pid();
SQL

# 2. Back up the database, reset the version and start Harbor. Each command runs
#    only if the one before it worked. Core runs the migration again
docker compose exec -T postgresql \
  sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > before-repair.sql &&
grep -q -- '-- PostgreSQL database dump complete' before-repair.sql && echo "dump OK" &&
docker compose exec -T postgresql sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" \
  -c "UPDATE schema_migrations SET version = 181, dirty = false WHERE version = 190 AND dirty"' &&
docker compose up -d
```

For any other version, look in the core log for the statement that failed before
you change the version.

## TLS Certificates

TLS is enabled by default. Set `TLS_CERT` and `TLS_KEY` in `.env` to absolute paths on the host:

```bash
TLS_CERT=/etc/letsencrypt/live/registry.example.com/fullchain.pem
TLS_KEY=/etc/letsencrypt/live/registry.example.com/privkey.pem
```

**Obtain certificates with Let's Encrypt:**

```bash
certbot certonly --standalone -d registry.example.com
```

**Or generate a self-signed certificate for testing:**

```bash
openssl req -x509 -nodes -days 365 -newkey rsa:4096 \
  -keyout config/certs/tls.key -out config/certs/tls.crt \
  -subj "/CN=registry.example.com"
```

When using self-signed certs, Docker clients require `--insecure-registry` or the CA must be trusted on each host.

**Non-default HTTPS port.** Plain HTTP on `PORT_HTTP` redirects to HTTPS, and nginx
cannot read `PORT_HTTPS` from the environment. When `PORT_HTTPS` is not `443`, copy
`config/nginx/tls.conf`, set `$https_port` in the copy to the same port, and point
`TLS_CONF` at it:

```bash
mkdir -p config
sed 's/^set \$https_port 443;/set $https_port 8443;/' ../../config/nginx/tls.conf > config/tls.conf
# .env
PORT_HTTPS=8443
TLS_CONF=./config/tls.conf
```

## Private CA Certificates

The core, jobservice, registryctl, registry and exporter images trust the public CA bundle plus every PEM file in `/etc/harbor/ca` and `/harbor_cust_cert`. To reach an OIDC provider, LDAP server, S3 endpoint or replication target signed by a private CA, put the CA certificate in `config/ca/` and mount it with a `docker-compose.override.yaml` next to `docker-compose.yaml`, which `docker compose` loads automatically:

```yaml
x-ca: &ca
  volumes:
    - ./config/ca:/etc/harbor/ca:ro
services:
  core: *ca
  jobservice: *ca
  registryctl: *ca
  registry: *ca
  exporter: *ca
  trivy-adapter:
    <<: *ca
    environment:
      SSL_CERT_DIR: /etc/ssl/certs:/etc/harbor/ca
```

The Trivy adapter image does not set `SSL_CERT_DIR`, so it ignores `/etc/harbor/ca` until the override sets it. It needs the CA when it downloads the vulnerability database from a mirror signed by a private CA.

Certificate files must be world-readable (`chmod 644`), since the containers run as UID 10000. Restart the services after changing a certificate. See [`dockerfile/README.md`](../../dockerfile/README.md#trusted-ca-certificates) for details.

## Image Repository

`.env.example` defaults to pulling from the remote registry (`8gears.container-registry.com/8gcr/`).
To use locally built images instead, set `IMAGE_REPO=` (empty) in `.env`.

Images resolve to `${IMAGE_REPO}harbor-core:${HARBOR_TAG}`, so the value must end with `/`.

Keep `HARBOR_TAG` in step with this compose file. Its portal healthcheck probes
`127.0.0.1:8081/healthz`, which older portal images do not serve, so an older
portal image stays `unhealthy` even though it works. Pull or build a portal image
from the same version when updating the compose file.

## Registry Proxy

Set `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` in `.env` when the Registry
service must reach upstream registries through a proxy. Include Harbor's
internal service names in `NO_PROXY`, for example:

```env
HTTP_PROXY=http://proxy.example.com:8080
HTTPS_PROXY=http://proxy.example.com:8080
NO_PROXY=localhost,127.0.0.1,core,registry,registryctl
```

## Architecture

Portal (nginx) serves the Angular UI and reverse-proxies `/v2/`, `/api/`, `/pkg/`, `/service/`, and `/c/` to Core.

<!--
```SVGBob
                          ":443 (HTTPS)  /  :80 (HTTP)"
                                      │
                                      ▼
                              ┌────────────────┐
                              │    "Portal"    │
                              │    "(nginx)"   │
                              └───────┬────────┘
                                      │
                                      ▼
                              ┌────────────────┐
                              │     "Core"     │
                              │    ":8080"     │
                              └──┬─────┬─────┬─┘
                  ┌──────────────┘     │     └──────────────┐
                  ▼                    ▼                    ▼
          ┌───────────────┐   ┌───────────────┐   ┌────────────────┐
          │ "JobService"  │   │  "Registry"   │   │ "RegistryCtl"  │
          │    ":8888"    │   │    ":5000"    │   │    ":8080"     │
          └───────────────┘   └───────┬───────┘   └───────┬────────┘
                                      └───────────┬───────┘
                                                  │
                                                  ▼
                                          ┌────────────────┐
                                          │"registry-data" │
                                          │   "(volume)"   │
                                          └────────────────┘

          ┌───────────────┐   ┌───────────────┐
          │    "Trivy"    │   │  "Exporter"   │
          │   "Adapter"   │   │               │
          └───────────────┘   └───────────────┘

          ┌───────────────┐   ┌───────────────┐
          │ "PostgreSQL"  │   │    "Redis"    │
          │    ":5432"    │   │    ":6379"    │
          └───────────────┘   └───────────────┘
```
-->
![Diagram](https://kroki.io/svgbob/svg/eNpTUMAFlKxMTIwVNDxCQgKCNRUU9BUUrCwMIHxNJS4FosCjKU3Eqpy2h4uQWT2PpjSQiCYQNLQJ7NeA_KKSxBwl4twM06SRl56ZV6GpRKSmKTjcuAa382cMs3BWUHLOL0pVUiAtnIHpzsKAeE1TcAcsLhFs4UxiOMxA8Sfu2CY6-IAxhSMCCccr6XE4gY660DwMCjMlr_yk4NSissxkUOqAhCKYVApKTc8sLimqVFJAFocLO5fkKKEnC0S6AQIlBRSNYHFTAwMDbOK40hmJsQlNDaTn-Bm0LyeI8cgaCm0hr2QirZSieYmF5gmlImiC001JLElUItFfkBSmpFGWn1Oam0pkjUF6xGHE10AUCVgyYkhRZlkleoZTcq0oANa6qUVKCtgzsJJjSmIBQh6pdMWVvKidTwd1wALbLMUl6UWpwYE-SuglWVBqSmaxkoICzpLR1MTYCFsJaGZsbqk0gAELAEZlQZE=)

- **Portal (nginx)** — serves the static Angular UI and reverse-proxies `/v2/*`, `/api/*`, `/pkg/*`, `/service/*`, and `/c/*` to Core.
- **Core** (`:8080`) — API gateway, authentication, and business logic.
- **JobService** (`:8888`) — asynchronous jobs (scan, replication, GC, retention).
- **Registry** (`:5000`) — `docker/distribution`; blob/manifest storage.
- **RegistryCtl** (`:8080`) — direct storage operations (used by GC).
- **registry-data** — Docker volume mounted at `/var/lib/registry`, shared by Registry and RegistryCtl.
- **core-spool** — Docker volume mounted at `/spool` in Core for the temporary files of large uploads and proxy fetches. Its disk needs room for all of them running at once. A file left by a killed Core is deleted only by a `docker compose up` more than a day later, not by a restart of Core alone.
- **Trivy Adapter** — vulnerability scanner. **Exporter** — Prometheus `/metrics`.
- **Infrastructure** — PostgreSQL (`:5432`) and Redis/Valkey (`:6379`) are shared by Core, JobService, Trivy, and Exporter.

## Verify Push/Pull

```bash
echo '<your-admin-password>' | docker login registry.example.com -u admin --password-stdin
docker tag alpine:latest registry.example.com/library/alpine:test
docker push registry.example.com/library/alpine:test
docker pull registry.example.com/library/alpine:test
```
