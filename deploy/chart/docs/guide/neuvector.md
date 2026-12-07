# Scan images with NeuVector

A ready-made values file for this scenario lives at
[`example/neuvector/values.yaml`](../../example/neuvector/values.yaml). This
guide explains how Harbor and NeuVector connect and what each value does.

## How it fits together

NeuVector ships a Harbor pluggable-scanner adapter,
[`neuvector/registry-adapter`](https://github.com/neuvector/registry-adapter).
It does not scan by itself: every request goes over gRPC to the NeuVector
controller, which hands the image to a NeuVector scanner pod. Run it from the
NeuVector chart (`neuvector/core`, `cve.adapter.enabled: true`) so it sits next
to the controller and uses NeuVector's own internal certificates. Harbor needs
nothing but the adapter's URL and credentials.

The adapter reports vulnerabilities only, no SBOMs. Keep `trivy.enabled: true`
if you also want SBOM generation; each project picks its scanner, and
`DEFAULT_SCANNER` sets the one new projects use.

Tested with NeuVector 5.7.0 (`neuvector/core` chart 2.12.0, adapter v0.2.14).

## Registering the scanner

Core registers the scanners listed in `SCANNER_REGISTRATIONS` (a JSON list in
`core.config`) on every start:

| Field | Value for NeuVector |
|-------|---------------------|
| `name` | `NeuVector`, shown in the UI and used by `DEFAULT_SCANNER`; `Trivy` is reserved |
| `url` | `https://neuvector-service-registry-adapter.<namespace>.svc:9443/endpoint` |
| `auth` | `Basic` |
| `access_credential_env` | the env var holding `username:password` (or `access_credential` inline) |
| `skip_cert_verify` | `true` while the adapter serves its generated self-signed certificate |

Further fields: `description`, `use_internal_addr`.

- **The URL must end in `/endpoint`.** The adapter serves the scanner API under
  `/endpoint/api/v1/` and answers 404 on every other path. Without the suffix,
  Harbor's metadata call fails and the scanner shows as unhealthy.
- **The credentials are the adapter's, not Harbor's.** NeuVector's
  `cve.adapter.harbor.secretName` sets the username and password the adapter
  accepts; Harbor sends them. A Harbor robot account plays no part.
  The example builds `username:password` from a Secret with
  `core.extraEnv` and Kubernetes `$(VAR)` expansion, so the credential never
  enters the ConfigMap.
- **The adapter answers only after NeuVector is ready.** It opens port 9443
  once the scanner has loaded its CVE database into the controller, which took
  about four minutes on a fresh install. Until then Harbor reports connection
  refused; nothing needs restarting.
- **NeuVector pulls the image from `externalURL`.** Harbor gives the adapter its
  external endpoint, so NeuVector must reach it and trust its certificate.
  `use_internal_addr: true` hands over the internal core URL instead; that only
  works when NeuVector resolves `<release>-core` in Harbor's namespace.
- **The adapter runs as one replica.** It keeps its job queue in memory; more
  replicas behind one Service can lose reports.

## Lifecycle

Core reconciles the list on every start, so changes apply when core restarts:

- **Added or changed entries** are registered or updated. Registrations from
  `SCANNER_REGISTRATIONS` are immutable: the UI and API cannot edit or delete
  them.
- **A renamed entry keeps its registration** when the URL stays the same, so
  scan results and project assignments survive. The same goes for a scanner
  registered by hand with the same name or URL: core takes it over.
- **A removed entry is released, not deleted.** It becomes an ordinary
  registration that an administrator can edit or delete in the UI. This keeps
  a core pod that still runs the old configuration during a rollout from
  deleting scanners the new configuration added.
- **`DEFAULT_SCANNER` is enforced on every start**, including scale-ups and
  restarts. Leave it unset to let administrators choose the default in the UI;
  the bundled Trivy then becomes default only when nothing else is.
- **Rotating the adapter credential needs a core restart**
  (`kubectl rollout restart deployment/<release>-core`): core reads it at
  startup, and a changed Secret does not roll the Deployment.

An invalid list (malformed JSON, an unknown field, a missing credential
variable) stops core at startup with the offending entry in the log.
