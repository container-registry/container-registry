The side navigation has two new entries. "What's new" opens the summary of the release you are running, with a link to the full release notes on GitHub. "Documentation" opens the documentation for your version on container-registry.com in a new tab.

The left sidebar has a new "Feedback" entry below "Documentation". It opens a short feedback form for the release in a new tab.

On new installations where the built-in admin account still uses the default password Harbor12345, Harbor now asks for a new password right after login and refuses all other API, registry and portal requests from that account until it is changed. Harbor detects a new installation by a marker it stores when it writes the default password into an empty database, so upgrades of existing installations are not affected, and neither are installations that set their own admin password at deploy time.

The Vulnerabilities tab of an artifact now says when a scan failed or was stopped and no result is available. Before, the empty table read "No recognizable vulnerability detected" in both cases.

Garbage collection with "delete untagged artifacts" now deletes the SBOM and signatures of an image together with the image. Before, an image with a generated SBOM was deleted and its SBOM and signatures were left behind.

The audit log now says when a scan job generated an SBOM: "alice generated the SBOM of artifact library/nginx@sha256:... (Trivy)" instead of "alice scanned artifact ...". The operation is still `scan`, so disabled event types, purge schedules and operation filters work as before. Log rules that search the description for "scanned" no longer match new SBOM rows.

The portal no longer shows an empty box with a copy button when there is nothing to copy.

Registry endpoints can now store the armored OpenPGP public keys their content is signed with, so a pull-through cache can check upstream signatures itself.

The signing keys of a registry endpoint are refused when the text names a private key block anywhere. Remove it and save the public keys only.

Proxy projects for npm, PyPI, Maven, Cargo, Go, Homebrew and Debian endpoints work with the default Helm chart and Compose settings in builds that include these formats. If you override `PERMITTED_REGISTRY_TYPES_FOR_PROXY_CACHE` or `REPLICATION_ADAPTER_WHITELIST` yourself, your list still applies: remove the override or add the new types to it.

Compose: core now keeps temporary files of large uploads and proxy fetches on disk, in the new `core-spool` volume, instead of in 256 MB of memory. The disk needs room for all of them running at once.
