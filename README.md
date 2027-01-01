# 8gears Container Registry

<p align="center"><img alt="8gcr" width="256px" src="https://raw.githubusercontent.com/container-registry/container-registry/refs/heads/main/docs/img/8gcr-logo.svg"></p>

<!-- The stable badge filters on v2.16.*; change the filter when the maintained line moves. -->
[![Nightly](https://github.com/container-registry/container-registry/actions/workflows/nightly.yml/badge.svg)](https://github.com/container-registry/container-registry/actions/workflows/nightly.yml)
[![stable](https://img.shields.io/github/v/release/container-registry/container-registry?filter=v2.16.*&label=stable)](https://github.com/container-registry/container-registry/releases?q=v2.16)
[![beta](https://img.shields.io/github/v/release/container-registry/container-registry?include_prereleases&filter=*-beta&label=beta&color=orange)](https://github.com/container-registry/container-registry/releases?q=prerelease%3Atrue)
[![helm](https://img.shields.io/github/v/release/container-registry/container-registry?filter=chart-v*&label=helm&logo=helm&logoColor=white)](https://github.com/container-registry/container-registry/releases?q=chart)

8gears Container Registry (8gcr) is a distribution of [Harbor](https://goharbor.io), built by Harbor maintainers and contributors at [8gears](https://container-registry.com). Apache 2.0, with optional commercial extensions.

We build 8gcr backwards from the people who run it, with requirements from enterprises, public agencies and cloud providers.

- Same API and clients as Harbor. Switch between Harbor and 8gcr within a minor version.
- Includes upstream Harbor. Fixes and features made here are proposed upstream.
- Same minor releases as Harbor, more frequent patch and security releases.
- Ships features before upstream, mostly requested by customers of the commercial [8gcr](https://container-registry.com/8gcr).

If your organization wants to shape where 8gcr and Harbor go next, [reach out](https://container-registry.com/contact/).

## Differences from Harbor

8gcr focuses on operational excellence through resource and cost utilization, scalability, stability and load distribution, on software supply chain transparency, and on enterprise fit with features outside the scope of the community edition.

**Operations at scale**
- pgx/v5 database driver with a connection pool
- Exporter metrics served by core, Grafana dashboard with pool metrics
- Scheduled jobs spread across the minute instead of firing together
- Schema reconciled on start, independent of migration numbers
- Docker Distribution v3, with patches not yet released upstream
- [Compose deployment](deploy/compose/README.md) without `install.sh`, non-root, Docker and Podman

**Supply chain**
- Scratch-based, signed multi-arch images, scanned daily for CVEs
- Audit log: client IP and user agent for push, pull and delete, export, configuration page
- Conditional immutability rules: recently pushed, recently pulled, most recent N
- Model Sync from Hugging Face (beta)

**Enterprise requirements**
- Production [Helm chart](deploy/chart/README.md), tested on [OpenShift](deploy/chart/docs/guide/openshift.md), [Rancher](deploy/chart/docs/guide/rancher.md), [k3s](deploy/chart/docs/guide/k3s.md), [Nutanix (NKP)](deploy/chart/docs/guide/nutanix-kp.md)
- Replication to `sftp://` and `s3://` endpoints
- Harbor Satellite support
- Optional commercial extensions, see [Commercial](#commercial)
- Bookmarks for projects, repositories, tags and filtered lists (beta)


8gcr 2.15.x shipped 16 releases with 20 features, 125 fixes and 106 changes cherry-picked from Harbor.
8gcr 2.16.0 added 19 features, 113 fixes and 131 cherry-picks.

Full list: [release notes](https://github.com/container-registry/container-registry/releases), plans: [ROADMAP.md](/ROADMAP.md).

## Commercial

8gears offers commercial support for Harbor and 8gcr, and a set of extensions built on top of this open source code. Extensions are opt-in and require a commercial license when enabled.

- Branding: product name, login page and header colors
- Federated Robot Accounts: push and pull with short-lived OIDC tokens from GitHub, GitLab, Kubernetes and cloud providers, no static robot secrets
- Package Repositories (beta): NPM, PyPI, Maven, Cargo, Nix, Go modules and Homebrew next to container images
- SFTP Replication: replicate artifacts to SFTP endpoints
- OTLP Audit Logging: forward audit log events over OpenTelemetry
- PGX Monitoring: database connection pool metrics over OpenTelemetry
- AWS RDS IAM Authentication: connect to RDS without a database password

Full list: [release notes](https://github.com/container-registry/container-registry/releases)

## Harbor Features

* **Cloud native registry**: Stores container images and OCI artifacts, including Helm charts as OCI artifacts, for container runtimes and orchestration platforms.
* **Role based access control**: Users access repositories through 'projects', with per-project permissions on the artifacts they contain.
* **Policy based replication**: Replicate artifacts between registry instances by policy and filters (repository, tag, label) with automatic retries, for load balancing, high availability, and multi-datacenter/hybrid/multi-cloud deployments.
* **Vulnerability scanning**: Scans images for vulnerabilities and enforces policy checks to block vulnerable images from being deployed.
* **LDAP/AD support**: Integrates with enterprise LDAP/AD for authentication and group import, mapping groups to project permissions.
* **OIDC support**: Authenticates users via OpenID Connect against an external identity provider, with single sign-on into the portal.
* **Image deletion & garbage collection**: Delete artifacts and reclaim storage by running garbage collection on dangling manifests and unreferenced blobs.
* **Image signing & verification**: Released images are signed with keyless [cosign](https://github.com/sigstore/cosign) signatures, see [docs/signature-verification.md](docs/signature-verification.md).
* **Helm chart repositories as OCI**: A proxy cache project serves charts from classic Helm chart repositories to Helm 3.8 and later as OCI artifacts, see [docs/helm-chart-repositories.md](docs/helm-chart-repositories.md).
* **Graphical user portal**: Browse, search repositories, and manage projects from the web UI.
* **Auditing**: All repository operations are tracked through logs.
* **Grafana dashboards**: A [Harbor metrics dashboard](contrib/grafana-dashboard/README.md) and [Security Hub vulnerability dashboard](contrib/grafana-dashboard/security-hub.md), shippable with the Helm chart.
* **RESTful API**: REST APIs for administrative operations and integration, with an embedded Swagger UI for exploring and testing.
* **Easy deployment**: Deploy via Docker/Podman Compose or the 8gcr Helm chart.


## Architecture

For the architecture design of 8gcr, see [Architecture Overview](docs/architecture-overview.md).

## API

8gcr exposes a RESTful API for administrative operations and integration. Explore it in the [Swagger editor](https://editor.swagger.io/?url=https://raw.githubusercontent.com/container-registry/container-registry/main/api/v2.0/swagger.yaml) or from the source spec [`api/v2.0/swagger.yaml`](api/v2.0/swagger.yaml).

## Install

Images and the chart are published to `8gears.container-registry.com/8gcr/`.

- **Stable:** newest `v2.16.x`, built from `release-2.16`. Patch releases only.
- **Beta:** `v2.17.0-beta`, rebuilt nightly from `main`. The tag moves, pin a stable tag for anything you keep running.

Release notes for every tag: [releases page](https://github.com/container-registry/container-registry/releases).

### Docker Compose

Requires Docker Engine 24+ with Compose v2.24+, or Podman Compose.

Try it locally, no TLS, `http://localhost`, `admin` / `Harbor12345`:

```bash
git clone --branch v2.16.0 https://github.com/container-registry/container-registry.git
cd container-registry
task dev:release:up IMAGE_REPO=8gears.container-registry.com/8gcr/ TAG=v2.16.0
```

Production setup with TLS, secrets and upgrades: [deploy/compose/README.md](deploy/compose/README.md).

### Kubernetes (Helm)

```bash
helm install harbor oci://8gears.container-registry.com/8gcr/charts/harbor \
  --version 2.2.1 -n harbor --create-namespace -f my-values.yaml
```

The chart needs an external PostgreSQL. It has its own version (`chart-v*` tags); its `appVersion` is the 8gcr release it deploys.

- Local cluster: [k3d example](deploy/chart/example/k3d-local/README.md), with a throwaway PostgreSQL
- Values and options: [deploy/chart/README.md](deploy/chart/README.md)
- Platform guides: [k3s](deploy/chart/docs/guide/k3s.md), [OpenShift](deploy/chart/docs/guide/openshift.md), [Rancher](deploy/chart/docs/guide/rancher.md), [Nutanix](deploy/chart/docs/guide/nutanix-kp.md)
- More examples (Argo CD, Flux, EKS IRSA, private CA): [deploy/chart/example/](deploy/chart/example/)

## Development

Build and run 8gcr from source with hot reload, driven by [Task](https://taskfile.dev).

Requirements: Task v3, Docker or Podman, Go and Bun (versions in `versions.env`), Node.js 16+, Git. `task setup` installs `air`, `dlv` and `govulncheck`.

```bash
brew install go-task/tap/go-task   # or: sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d
task                               # full dev environment, portal on http://localhost:4200
```

Test locally built release images with Compose:

```bash
task images                        # build all images
task dev:release:up IMAGE_REPO=8gears.container-registry.com/8gcr/   # run them on http://localhost
```

```bash
task build               # build all binaries
task test                # all tests
task test:unit:pure      # unit tests without a database
task test:unit:db        # DB-backed unit tests
task lint                # API lint, Go lint, vuln-check
task -l                  # list all tasks
```

Details: [devenv/README.md](devenv/README.md).

## Contributing

Contributions are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for the PR workflow, commit conventions (Conventional Commits + DCO sign-off), squash-merge rules, and how releases work. New contributors can get a dev environment running with `task` (see [Development](#development)).

## Compatibility

The [compatibility list](https://goharbor.io/docs/edge/install-config/harbor-compatibility-list/) document provides compatibility information for the Harbor components.

* [Replication adapters](https://goharbor.io/docs/edge/install-config/harbor-compatibility-list/#replication-adapters)
* [OIDC adapters](https://goharbor.io/docs/edge/install-config/harbor-compatibility-list/#oidc-adapters)
* [Scanner adapters](https://goharbor.io/docs/edge/install-config/harbor-compatibility-list/#scanner-adapters)

## Community

* **Slack:** Join the [Cloud Native Computing Foundation](https://slack.cncf.io/) Slack and find us in the [#harbor-next](https://cloud-native.slack.com/archives/C0B3SFW2N4T) channel for discussion and questions.
* **Community Meetings:** We hold regular community meetings open to everyone. See the [meeting schedule and notes](https://hackmd.io/@harbor/meetings) for dates, agenda, and how to join.

## Demos

* **[Live Demo](https://demo.container-registry.com)** - A demo environment with the latest 8gcr release.
* **[Dev Env](https://8gcr.container-registry.dev)** - A test environment with the latest 8gcr build.
* **[Harbor Demo Videos](https://github.com/goharbor/harbor/wiki/Video-demos-for-Harbor)** - Demos for Harbor features and continuously updated.

## Partners and Users

For a list of users, please refer to [ADOPTERS.md](ADOPTERS.md).


## License

8gears Container Registry is available under the [Apache 2 license](LICENSE).

Commercial features of [8gcr](https://container-registry.com/8gcr) are optional extensions under a commercial license. They are not part of this repository and are not covered by the Apache 2 license. Everything in this repository works without them.
