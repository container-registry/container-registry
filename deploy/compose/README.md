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
mkdir -p config
openssl genpkey -algorithm RSA -outform PEM -pkeyopt rsa_keygen_bits:4096 \
  | openssl rsa -traditional -out config/token_service_key.pem
chmod 644 config/token_service_key.pem   # container UID 10000 ≠ host UID → needs world-readable

# 3. Generate the secret key Core uses to encrypt stored credentials (exactly 16 alphanumeric chars).
#    Generated once; see "Secret Key" below before touching an existing one.
[ -f config/secret_key ] || openssl rand -base64 32 | tr -dc 'A-Za-z0-9' | head -c 16 > config/secret_key
chmod 644 config/secret_key

# 4. Start. --remove-orphans also removes the registryctl container left over
#    from releases before the registry served the GC API itself.
docker compose up -d --remove-orphans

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

## PostgreSQL 19

The bundled database runs `postgres:19-alpine`. The `postgres-data` volume is
mounted at `/var/lib/postgresql` and the data lives in `19/docker` inside it,
the layout the PostgreSQL 19 image expects. The version is fixed in the
compose file and `POSTGRES_VERSION` is not read, because an older image on
this mount would ignore the existing data and start an empty database.

Before the database starts, the one-shot `postgresql-upgrade` service checks
the volume with `deploy/chart/files/pg-upgrade.sh`, the script the Helm chart
runs too. A volume from the previous compose file, with PostgreSQL 18 data in
`18/docker`, is upgraded in place with `pg_upgrade --link` from the
`tianon/postgres-upgrade:18-to-19` image. The new cluster keeps the old
superuser, encoding, locale, data checksum setting and WAL segment size, and
takes over `pg_hba.conf`, `pg_ident.conf` and `postgresql.auto.conf`. Changes
made directly in the old `postgresql.conf` are not carried over: set them
again with `ALTER SYSTEM`. `max_connections` is the exception. The compose
file starts postgres with `-c max_connections=1024`, which overrides both
config files, so change that value in the `command` of the `postgresql`
service or in a compose override file.
An empty volume or one already on 19 is left alone. Older data (a volume from
PostgreSQL 16 or 15 at `/var/lib/postgresql/data`) makes the service fail with
the directory it found; move it with a `pg_dump` from the old container and a
`psql` restore into a fresh volume, as below.

Dump the database before you update the compose file. After PostgreSQL 19
starts on the linked files, the PostgreSQL 18 copy can no longer be started:

```bash
cd deploy/compose

# 1. With the OLD compose file: stop Harbor's writers, dump the database
docker compose stop core jobservice &&
docker compose exec -T postgresql \
  sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB"' > harbor.sql &&
grep -q -- '-- PostgreSQL database dump complete' harbor.sql && echo "dump OK"

# 2. Only after "dump OK": switch to the new compose file, then restart.
#    The upgrade runs before the database.
grep -q -- '-- PostgreSQL database dump complete' harbor.sql &&
docker compose down --remove-orphans &&
docker compose up -d
docker compose logs postgresql-upgrade
```

The last log line starts with `upgraded 18/docker to 19/docker`. When Harbor
works, the old `18` directory on the volume can go:

```bash
docker compose exec postgresql rm -rf /var/lib/postgresql/18
```

Keep `harbor.sql` and `config/secret_key` together until the upgraded Harbor
works. If the upgrade fails, fix the cause shown in its log and run
`docker compose up -d` again: it retries from the start. Until the new cluster
is renamed to `19/docker`, the old compose file can still start `18/docker`. Once PostgreSQL 19 has
started, the dump is the only way back. Empty the database volume and restore
it; Harbor starts only when the restore succeeded:

```bash
docker compose down &&
docker compose run --rm --no-deps --entrypoint sh postgresql -c 'rm -rf /var/lib/postgresql/*' &&
docker compose up -d --wait postgresql &&
docker compose exec -T postgresql \
  sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -q -v ON_ERROR_STOP=1' < harbor.sql &&
docker compose up -d
```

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
  docker.io/library/postgres:19-alpine cp -a /from/. /to/ &&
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

TLS is enabled by default. Set `TLS_CERT` and `TLS_KEY` in `.env` to the certificate and key files on the host:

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
mkdir -p config/certs
openssl req -x509 -nodes -days 365 -newkey rsa:4096 \
  -keyout config/certs/tls.key -out config/certs/tls.crt \
  -subj "/CN=registry.example.com"
```

Then point `.env` at the generated files, replacing the Let's Encrypt paths:

```bash
TLS_CERT=./config/certs/tls.crt
TLS_KEY=./config/certs/tls.key
```

**Key permissions.** nginx in the portal container runs as UID and GID 65532
and must be able to read the key. Certbot and the `openssl` command above create
it with mode `0600`, so on Linux the portal exits with `cannot load certificate
key ... Permission denied`. Give group 65532 read access:

```bash
KEY=/etc/letsencrypt/live/registry.example.com/privkey.pem   # or ./config/certs/tls.key
sudo chgrp 65532 "$KEY" && sudo chmod 640 "$KEY"
```

For the Let's Encrypt path, `chgrp` follows the link to the current key, and
certbot keeps the group and its read bit on the keys it writes at renewal.
nginx reads the key only at start, so restart the portal after a renewal
(`docker compose restart portal`). Docker Desktop does not apply host
ownership inside containers, so the key is readable there without this step.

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

## Web Application Firewall

To expose Harbor to the internet without other protection in front of it, add a firewall with
the OWASP rules, automatic HTTPS and login rate limits. It is opt-in:

```bash
docker compose -f docker-compose.yaml -f docker-compose.waf.yaml up -d --build --remove-orphans
```

With `-f`, Compose no longer loads a `docker-compose.override.yaml` by itself. When you have one, add
`-f docker-compose.override.yaml` before `-f docker-compose.waf.yaml`, not after it: the last file
wins, and ports for the portal in your override would open a way around the firewall.

See [`waf/README.md`](waf/README.md) for the settings and for a variant with BunkerWeb.
For only automatic HTTPS and bans for password guessing, without a firewall, see
[`swag/README.md`](swag/README.md).

## Private CA Certificates

The core, jobservice, registry and exporter images trust the public CA bundle plus every PEM file in `/etc/harbor/ca` and `/harbor_cust_cert`. To reach an OIDC provider, LDAP server, S3 endpoint or replication target signed by a private CA, put the CA certificate in `config/ca/` and mount it with a `docker-compose.override.yaml` next to `docker-compose.yaml`, which `docker compose` loads automatically:

```yaml
x-ca: &ca
  volumes:
    - ./config/ca:/etc/harbor/ca:ro
services:
  core: *ca
  jobservice: *ca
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

This compose file needs `HARBOR_TAG` v2.17.0 or later, or `latest` (the main
branch build) until v2.17.0 is released. It has no registryctl service: the
registry serves the GC deletion API itself. With an older tag, garbage
collection fails: the older JobService sends deletes to `registryctl:8080`,
which does not exist here, and older registry images lack the API.

To upgrade an existing install from a compose file that still had registryctl,
raise `HARBOR_TAG` to v2.17.0 or later (or `latest`) first, then run
`docker compose up -d --remove-orphans` so the old registryctl container goes.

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
NO_PROXY=localhost,127.0.0.1,core,registry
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
                              └──┬──────────┬──┘
                  ┌──────────────┘          │
                  ▼                         ▼
          ┌───────────────┐         ┌───────────────┐
          │ "JobService"  │-------->│  "Registry"   │
          │    ":8888"    │         │    ":5000"    │
          └───────────────┘         └───────┬───────┘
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
![Diagram](https://kroki.io/svgbob/svg/eNpTUMAFlKxMTIwVNDxCQgKCNRUU9BUUrCwMIHxNJS4FosCjKU3Eqpy2h4uQWT2PpjSQiCYQNLQJ7NeA_KKSxBwl4twM06SRl56ZV6GpRKSmKTjcuAa382cMs3BWUHLOL0pVUiAtnIHpzsKAeE1TiAhYNAXYwpnEcJhBKDaAIU9krJAeAxMo0cuFGuJKXvlJwalFZZnJoIgCiuhCgR04PpSCUtMzi0uKKjGTPSK-gEAJOdpRZE0NDAyw5DTcGYRwkJOeuYjNWaTmL2JzGQ3zGtzJSkXQqNJNSSxJVCLaF5CYUtIoy88pzU0lsnwjNxLBcUFx4qc82YN8HFKUWVaJlHAhCd61ogBYO6QW4UrwSo4piQUIebRkjy0BkZfUydA1GAIWWLcWl6QXpQYH-iihBRCwLEnJLMZaFsDKChNjI_QIAYmbGZtbKg1gwAIA5C6Weg==)

- **Portal (nginx)** — serves the static Angular UI and reverse-proxies `/v2/*`, `/api/*`, `/pkg/*`, `/service/*`, and `/c/*` to Core.
- **Core** (`:8080`) — API gateway, authentication, and business logic.
- **JobService** (`:8888`) — asynchronous jobs (scan, replication, GC, retention).
- **Registry** (`:5000`) — `distribution/distribution` with the patches in `patches/distribution`; blob/manifest storage, plus the GC delete API (`/api/registry/*`) that JobService calls.
- **registry-data** — Docker volume mounted at `/var/lib/registry`.
- **core-spool** — Docker volume mounted at `/spool` in Core for the temporary files of large uploads and proxy fetches. Its disk needs room for all of them running at once. A file left by a killed Core is deleted only by a `docker compose up` more than a day later, not by a restart of Core alone.
- **Trivy Adapter** — vulnerability scanner. **Exporter** — Prometheus `/metrics`.
- **Infrastructure** — PostgreSQL (`:5432`) and Redis/Valkey (`:6379`) are shared by Core, JobService, Trivy, and Exporter; the Registry uses Redis db 1 for its blob descriptor cache.

## Verify Push/Pull

```bash
echo '<your-admin-password>' | docker login registry.example.com -u admin --password-stdin
docker tag alpine:latest registry.example.com/library/alpine:test
docker push registry.example.com/library/alpine:test
docker pull registry.example.com/library/alpine:test
```
