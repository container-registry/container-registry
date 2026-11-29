# 8gcr Roadmap

Direction of 8gcr by focus area. What shipped in each release: [CHANGELOG.md](CHANGELOG.md) and the [release notes](https://github.com/container-registry/container-registry/releases).

Legend: ✅ Delivered · 🚧 In progress · 🗓️ Planned · 💲 Commercial

---

## Operational excellence

Resource and cost utilization, scalability, stability and load distribution.

- ✅ **Connection pooling** (2.15): pgx/v5 database driver with a built-in pool.
- ✅ **Database observability** 💲 (2.15): connection pool and query metrics over OpenTelemetry.
- ✅ **Scratch images** (2.15): ARM64 and AMD64 images with minimal size and attack surface.
- ✅ **Compose file** (2.15): non-root Compose deployment without `install.sh`, Docker and Podman.
- ✅ **Docker Distribution v3** (2.15), built with patches not yet released upstream (2.16).
- ✅ **Exporter in core** (2.16): no separate exporter deployment, Grafana dashboard with pool metrics.
- ✅ **Schema reconcile** (2.16): database schema reconciled on start, independent of migration numbers.
- ✅ **Feature flags** (2.16): optional features switched on and off in Configuration > Features.
- 🚧 **Multi-regional deployment** 💲: deploy across regions or cloud providers, active-passive first.
- 🗓 **Pull-through cache**: true pull-through proxy cache.
- 🗓 **Drop Redis**: Redis no longer needed for caching.
- 🗓 **Simplified stack**: one application container plus a database.
- 🗓 **Kubernetes-native day-2 operations**: manage Harbor with CRDs.

## Software supply chain transparency

The artifact backbone of the software supply chain.

- ✅ **Signed images** (2.15): keyless cosign signatures on every release image, daily CVE scan (2.16).
- ✅ **Audit log context** (2.16): client IP and user agent for push, pull and delete.
- ✅ **Audit log forwarding over OTLP** 💲 (2.16).
- ✅ **Model Sync** (beta, 2.16): import Hugging Face models as OCI artifacts.
- ✅ **Multi-format artifacts** 💲 (beta, 2.16): NPM, PyPI, Maven, Cargo, Nix, Go modules and Homebrew next to container images.
- 🚧 **Helm chart proxy**: proxy and replicate charts in ChartMuseum format.
- 🗓 **Risk-based vulnerability triage**: risk score from EPSS, CISA KEV, fixability and severity; suppression via OpenVEX/CSAF with owner, justification and expiry.
- 🗓 **Continuous rescanning**: scan-coverage visibility and automatic rescans when the CVE database updates.
- 🗓 **SBOM search**: find which images, tags and projects contain a given package version.
- 🗓 **Signature and attestation verification**: Sigstore, Notation, in-toto and SLSA via OCI referrers, with policy gates for proxy-cached artifacts.
- 🗓 **Compliance reports**: MTTR and SLA trends, exportable reports for EU CRA, NIS2 and NIST SSDF.
- 🗓 **AI model support**: sign, scan and proxy AI models beyond Hugging Face, such as GGUF, ONNX and Ollama.
- 🗓 **Running images**: show which images run in the cluster.
- 🗓 **Pluggable Scanner Spec v1.3**: generic image analysis and chaining beyond SBOM and vulnerabilities.

## Enterprise fit

Features outside the scope of the community edition, dedicated support and operations.

- ✅ **Kubernetes distributions** (2.15): tested on OpenShift, Rancher, k0s, k3s.
- ✅ **Production Helm chart** (2.16): released separately under `chart-v*` tags.
- ✅ **Harbor Satellite** (2.15): image replication to the edge.
- ✅ **Public landing page** (2.15): unauthenticated users browse public repositories.
- ✅ **Default project** (2.16): image references without a project resolve to a configurable project.
- ✅ **Federated robot accounts** 💲 (2.15): push and pull with short-lived OIDC tokens, Workload Identity Federation.
- ✅ **AWS RDS IAM authentication** 💲 (2.15): no static database passwords on RDS.
- ✅ **Hybrid authentication** 💲 (2.15): local users alongside LDAP or OIDC.
- ✅ **Branding** 💲 (2.15): product name, logo and login page via REST API and portal.
- ✅ **SFTP replication** 💲 (2.15): replicate artifacts to SFTP endpoints.
- 🗓 **Git provider group mapping**: map users to projects from GitHub, GitLab, Bitbucket, Forgejo, Gitea or OpenShift group memberships.
- 🗓 **Multi-tenancy**: dedicated database schema and object storage per tenant on one installation.
- 🗓 **Extension points**: extend Harbor at defined points.
- 🗓 **New portal**: a simple HTML multi-page app without Node or Angular.

## Project and contributors

- ✅ **CI/CD pipeline** (2.15): the same workflows locally and in pipelines.
- ✅ **PR builds** (2.15): every PR gets images to pull and test.
- ✅ **Dev environment** (2.15): local development environment with one command.
