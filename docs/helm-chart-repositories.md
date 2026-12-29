# Pull Charts From Helm Chart Repositories

A proxy cache project can serve charts from classic Helm chart repositories, the ones you add with `helm repo add`. Harbor reads the `index.yaml` of the repository, hands the chart to the client as an OCI artifact and keeps a copy in the project.

Clients need Helm 3.8 or later and no `helm repo add`.

## Set It Up

You need the right to create registry endpoints and projects.

1. Open **Registries**, select **New Endpoint** and choose the provider **Helm chart repository**.
2. Enter a name and, as **Endpoint URL**, the address you would give to `helm repo add`, for example `https://charts.jetstack.io`.
3. To serve more repositories from the same project, select **Add chart repository** for each of them. One endpoint takes up to 20, the endpoint URL included. Two entries with the same host and path are refused. A URL has no query and no fragment, and its path becomes part of the long chart name, so each part between `/` must be letters and digits joined by a single `.`, `_`, `__` or `-`s (no empty part, no `..`, none starting or ending with a separator).
4. Put the repositories in the order in which short names should be looked up. **Move up** on the first row below the endpoint URL makes that repository the endpoint URL.
5. Select **Test Connection**. The test passes when at least one of the repositories answers. For a saved endpoint it checks the saved addresses, so save a changed list before you test it.
6. Create a project, turn on **Proxy Cache** and select the endpoint.

### Repositories With A Login

A login is only possible when the endpoint has exactly one repository and **Any Public Repository** is off. Create a separate endpoint and project for each repository that needs one. If you add a second repository to an endpoint with a login, saving removes the stored login. A secret without an access ID is refused when you save, update or test the endpoint; if the server takes only a token, use any name as the access ID.

## Pull A Chart

The examples use the Harbor host `harbor.example.com` and the project `charts`. Log in first if the project is private:

```bash
helm registry login harbor.example.com
```

### Long Name

```
oci://<harbor>/<project>/<host>/<repo path>/<chart>
```

The long name contains the address of the chart repository without `https://` and without a port, in lowercase. It works for every repository of the endpoint.

| Chart repository | Command |
|---|---|
| `https://charts.jetstack.io` | `helm pull oci://harbor.example.com/charts/charts.jetstack.io/cert-manager --version v1.16.2` |
| `https://prometheus-community.github.io/helm-charts` | `helm pull oci://harbor.example.com/charts/prometheus-community.github.io/helm-charts/prometheus --version 25.27.0` |

### Short Name

```
oci://<harbor>/<project>/<chart>
```

```bash
helm pull oci://harbor.example.com/charts/cert-manager --version v1.16.2
```

Harbor looks for the chart in the endpoint URL first and then in the other repositories from top to bottom. The first repository that has the chart serves all its versions. If it lacks the version you ask for, the answer is 404, even when a repository further down has that version.

If a repository cannot be read and Harbor has no recent copy of its index, or if it answers with 401, 403, 404 or 410 (a copy is not used then), short names that would have to look there or further down get a 503. This keeps a later repository from serving a chart under a name that belongs to an earlier one. The core log names the repository. Long names of the other repositories keep working.

Harbor also answers 503, with a `Retry-After` header, when it is reading too many large indexes at once. Try again after that time.

The long and the short name of a chart from the same repository give the same digest.

### Use A Chart As A Dependency

Helm adds the chart name to the repository address, so leave it out in `Chart.yaml`:

```yaml
dependencies:
  - name: cert-manager
    version: v1.16.2
    repository: oci://harbor.example.com/charts/charts.jetstack.io
```

### Refusals And Limits

- A chart file whose sha256 differs from every checksum its `index.yaml` entry lists is refused with 412. Entries without a checksum are served only when the file is the chart the index names.
- A file that cannot be downloaded any more, or whose index entry is gone, gives a 404 with a text that says so.
- Entries with an `oci://` address are served too, from a registry that needs no login. Provenance files (`.prov`) are served next to their chart, so `helm pull --verify` works.
- An `index.yaml` of more than 100 MB is refused, and one from a public repository outside the list (see below) of more than 50 MB. A chart file of more than 100 MB is refused too. These limits count the bytes downloaded, the 128 MB below count the memory the parsed index takes.
- Harbor parses one index at a time per core (downloads run side by side), and all indexes it holds together take at most 128 MB. An index that no request asked for in the last 3 seconds makes room, the oldest first. A read that finds no room waits up to 5 seconds, then the answer is 503 with `Retry-After` of 10 seconds. For that time Harbor does not download the index again. An index that alone needs more than 128 MB is never held and always answers 503.
- Harbor remembers only the address, the checksum and the OCI description of the versions that were asked for, oldest first out, up to a fixed number per endpoint. Harbor reads the index again every 5 minutes, and drops one that nobody asked for in an hour.

## Any Public Repository

By default a long name with a host that is not in the list gets a 404. With **Any Public Repository** on, Harbor also fetches charts from public repositories outside the list. This works with the long name only, over HTTPS on port 443 and without a login. The switch cannot be combined with an unverified certificate.

The switch is off by default. Turning it on needs the permission to edit registries, so give that permission only to people you trust with it. Every user of the project can then make Harbor fetch from any public host, and can fill the project up to its quota. In a public project that includes users without a login, so use a private project for such an endpoint.

## Change The List Later

Stored charts keep their digest. If a different repository now comes first for a short name, its versions are served from then on, and a tag moves when the content differs.

The annotation `io.goharbor.chart.repository` of a chart names the repository it came from.
