The side navigation has two new entries. "What's new" opens the summary of the release you are running, with a link to the full release notes on GitHub. "Documentation" opens the documentation for your version on container-registry.com in a new tab.

The left sidebar has a new "Feedback" entry below "Documentation". It opens a short feedback form for the release in a new tab.

On new installations where the built-in admin account still uses the default password Harbor12345, Harbor now asks for a new password right after login and refuses all other API, registry and portal requests from that account until it is changed. Harbor detects a new installation by a marker it stores when it writes the default password into an empty database, so upgrades of existing installations are not affected, and neither are installations that set their own admin password at deploy time.

Beta: projects can host Debian packages and proxy Debian archives. Upload a `.deb` with `curl -T`, add the project to apt with its signing key, and install with `apt`. A proxy cache project checks the signature of the upstream archive with the OpenPGP keys stored on its registry endpoint, and a project that links other projects serves their packages as one archive.
