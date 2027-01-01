# 8gcr Agent Notes

Enhanced fork of [goharbor/harbor](https://github.com/goharbor/harbor). Go backend in `src/`, Angular frontend in `src/portal/`, build automation via Taskfile.

## Commands

```bash
task build        # Build Go binaries
task test:quick   # API lint + unit tests
task test:ci      # Full CI pipeline
task images       # Build/push Docker images
task dev:up       # Local dev with hot reload
task apply-patches # Apply branches listed in taskfile/commercial-patches with jj
task release-ready # Verify those patches against a clean clone
```

Go test/build need generated API first: `task build:gen-apis`.

## PRs

- Branch off `main`, never push direct.
- Conventional Commits, capitalized subject: `feat: Add Foo`, `fix: Resolve Bar`, `upstream: Cherry-Pick Harbor Fix`.
- DCO sign-off required: `git commit -s`.
- Squash and merge only; other merge types break release-please.
- No `Co-Authored-By` or AI attribution trailers.
- `feat:` and `fix:` PRs end the description with a `## Release Notes` section: notes when users are affected, otherwise `N/A`; a breaking (`!`) PR always needs notes. At most 550 rendered characters, no headings, no alert boxes. It is shown under the PR's entry on the GitHub Release; criteria in CONTRIBUTING.md, "Adding Release Notes to Your PR".

## GitHub Actions

- Self-hosted runners are intentionally minimal. When adding a workflow shell command that calls a CLI or interpreter, explicitly install or set up that tool in the same job before using it. Do not assume runner images or JavaScript action runtimes expose tools on `PATH`.
- Pin actions by full commit SHA and keep a version comment, matching the existing workflow style.
- If a workflow calls `node`, add an explicit `actions/setup-node` step first.

## Release-Please

`main` uses `always-bump-minor`; `VERSION` on `main` tracks the next development release while `.release-please-manifest.json` tracks the published release. `release-X.Y` branches use patch-only versioning. `ci:`, `build:`, `chore:`, `test:` are hidden from release notes.

**exclude-paths:** changes touching only `.github/`, `docs/`, `tests/`, or `taskfile/` don't bump version. Use `ci:` for CI-only changes.

## Release Statistics for `.0` Releases

After the workflow writes an `X.Y.0` GitHub Release, add one line at the top of the body, above `## Highlights`. The container-registry.com page is generated from the body and picks it up on its nightly sync.

`**vX.Y.0 in numbers:** 19 features, 125 fixes and improvements, 131 cherry-picks from upstream Harbor and 25 changes to 3 commercial features, in 555 commits since vX.(Y-1).0.`

- Features, fixes and improvements, cherry-picks and commercial changes: count the top-level entries in that body's `### Features`, `### Fixes` + `### Updates`, `### Upstream` and `## Commercial Features` (plus its `###` headings), so the reader can check them against the list.
- Commits: `git rev-list --count vX.(Y-1).0..vX.Y.0` in a fresh clone of `container-registry/container-registry`. Not in a checkout that also fetches `goharbor/harbor` tags: both repositories tag `vX.Y.0`. Commercial commits live in `8gcr-ee` and are not counted.
- `task release-notes:update` rewrites the body and drops the line; add it again.

## Registry

Default: `8gears.container-registry.com/8gcr/`. Override with `REGISTRY_ADDRESS` / `REGISTRY_PROJECT`. Publishing needs `REGISTRY_USERNAME` / `REGISTRY_PASSWORD` secrets.
