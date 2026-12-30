# Contributing to 8gears Container Registry

8gcr is developed in the open and improved by its users, contributors and maintainers. Reports, reviews and tests from people who run it decide what we build next.

## Before you open a pull request

Please do not open unsolicited pull requests. Open an [issue](https://github.com/container-registry/container-registry/issues) or ask in [Slack](https://cloud-native.slack.com/archives/C0B3SFW2N4T) first. Describe the problem and wait for a maintainer to agree on the approach. Pull requests opened without that agreement may be closed without review. Report undisclosed security vulnerabilities privately, see [SECURITY.md](SECURITY.md).

Often the most useful contribution is not new code:

- **Review open pull requests:** look for bugs, edge cases and missing tests.
- **Test pull request builds:** many PRs publish preview images, linked in a PR comment. Run them against your setup and report what works and what breaks.
- **Report bugs** with steps to reproduce, the version and logs.
- **Add your use case** to existing issues.

Thank you for contributing! This guide explains how to open PRs and merge them correctly so the automated release pipeline works as expected.

> **Working on the Helm chart (`deploy/chart/`)?** Additional guidelines apply — see [deploy/chart/CONTRIBUTING.md](deploy/chart/CONTRIBUTING.md) for the chart change workflow, its CI quality gate, and the backward-compatibility rules.

## Table of Contents

- [Workflow Overview](#workflow-overview)
- [Creating a Pull Request](#creating-a-pull-request)
- [Merging a Pull Request](#merging-a-pull-request)
- [How Releases Work](#how-releases-work)
- [Adding Release Notes to Your PR](#adding-release-notes-to-your-pr)
- [Local Development Setup](#local-development-setup)

---

## Workflow Overview

```
fork/branch -> commit (conventional) -> PR -> CI passes -> squash merge -> release-please -> release
```

All changes go through PRs. Never push directly to `main`.

---

## Creating a Pull Request

### 1. Branch Naming

<<<<<<< HEAD
Use a short, descriptive branch name prefixed by the change type:

```
feat/oidc-federated-login
fix/x509-negative-serial
ci/parallel-image-builds
docs/contributing-guide
=======

Ensure your GOPATH and PATH have been configured in accordance with the Go environment instructions.

#### Web

Harbor web UI is built based on [Clarity](https://clarity.design/) and [Angular](https://angular.io/) web framework. To setup a web UI development environment, please make sure that the [npm](https://www.npmjs.com/get-npm) tool is installed first.

|  Harbor  |  Requires Angular  |  Requires Clarity  |
|----------|--------------------|--------------------|
|   1.1    |      2.4.1         |       0.8.7        |
|   1.2    |      4.1.3         |       0.9.8        |
|   1.3    |      4.3.0         |       0.10.17      |
|   1.4    |      4.3.0         |       0.10.17      |
|   1.5    |      4.3.0         |       0.10.27      |
|   1.6    |      4.3.0         |       0.10.27      |
|   1.7    |      6.0.3         |       0.12.10      |
|   1.8    |      7.1.3         |       1.0.0        |
|   1.9    |      7.1.3         |       1.0.0        |
|   1.10   |      8.2.0         |       2.2.0        |
|   2.0    |      8.2.0         |       2.3.8        |
|   2.1    |      8.2.0         |       2.3.8        |
|   2.2    |      10.1.2        |       4.0.2        |
|   2.3    |      10.1.2        |       4.0.2        |
|   2.4    |      12.0.3        |       5.3.0        |

To run the Web UI code, please refer to the UI [start](https://github.com/goharbor/harbor/tree/main/src/portal) guideline.

To run the code, please refer to the [build](https://goharbor.io/docs/edge/build-customize-contribute/compile-guide/) guideline.

## Contribute Workflow

PR are always welcome, even if they only contain small fixes like typos or a few lines of code. If there will be a significant effort, please document it as an issue and get a discussion going before starting to work on it.

Please submit a PR broken down into small changes bit by bit. A PR consisting of a lot of features and code changes may be hard to review. It is recommended to submit PRs in an incremental fashion.

Note: If you split your pull request to small changes, please make sure any of the changes goes to `main` will not break anything. Otherwise, it can not be merged until this feature completed.

### Fork and clone

Fork the Harbor repository and clone the code to your local workspace. Per Go's [workspace instructions](https://golang.org/doc/code.html#Workspaces), place Harbor's code on your `GOPATH`. Refer to section [Fork Repository](#fork-repository) for details.

Define a local working directory:
```sh
working_dir=$GOPATH/src/github.com/goharbor
```

Set user to match your github profile name:
```sh
user={your github profile name}
```

Both `$working_dir` and `$user` are mentioned in the figure above.

### Branch
Changes should be made on your own fork in a new branch. The branch should be named  `XXX-description` where XXX is the number of the issue. PR should be rebased on top of `main` without multiple branches mixed into the PR. If your PR do not merge cleanly, use commands listed below to get it up to date.

```sh
#goharbor is the origin upstream

cd $working_dir/harbor
git fetch goharbor
git checkout main
git rebase goharbor/main
```

Branch from the updated `main` branch:

```sh
git checkout -b my_feature main
```

### Develop, Build and Test

Write code on the new branch in your fork. The coding style used in Harbor is suggested by the Golang community. See the [style doc](https://github.com/golang/go/wiki/CodeReviewComments) for details.

Try to limit column width to 120 characters for both code and markdown documents such as this one.

Before committing Go changes, run the project's `golangci-lint` checks from the repository root.
Use the version required by `GOLANGCI_LINT_VERSION` in the [Makefile](Makefile).
If the linter is missing or has the wrong version, `make lint` prints the matching installation command.

On a fresh checkout, generate the API code before linting. API generation requires a running Docker daemon.

```sh
make gen_apis
make lint
```

The `lint` target runs in the Go module under `src/` using its `.golangci.yaml` configuration.
Fix any reported issues before submitting the pull request.

## Recommended Make Commands

Harbor provides a Makefile-driven developer workflow. Use these commands during development and testing.

### Testing & Validation
```sh
make go_check      # Generate APIs/mocks; check mocks, spelling, comment formatting, and Go lint
>>>>>>> 9923b3914 (docs: use the current Go lint workflow in the contribution guide (#24428))
```

### 2. Commit Messages (Conventional Commits)

Every commit must follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <short description>

[optional body]

Signed-off-by: Your Name <your@email.com>
```

Common types:

| Type | When to use | Release effect |
|------|------------|----------------|
| `feat` | New user-facing feature | Minor version bump |
| `fix` | Bug fix | Patch version bump |
| `upstream` | Cherry-picked upstream Harbor change | Patch version bump |
| `feat!` / `fix!` | Breaking change | Major version bump |
| `chart` | Helm chart change outside `deploy/chart` (release plumbing, chart workflows) | Chart release line only; hidden from app release notes. Never use `chart!:` or a `BREAKING CHANGE:` footer — breaking commits always render in app release notes (the pr-title check rejects `chart!:`) |
| `refactor` | Code change, no behaviour change | No release |
| `docs` | Documentation only | No release |
| `ci` | CI/CD pipeline changes | No release |
| `chore` | Maintenance, dependencies | No release |
| `test` | Tests only | No release |
| `build` | Build system changes | No release |

DCO sign-off is required on every commit. Use `git commit -s` to add it automatically.

### 3. PR Title

The PR title becomes the squash commit message on main, so it must also follow Conventional Commits. The `pr-title` CI check enforces this and will block merging if the format is wrong.

The type prefix must be lowercase, and the subject must start with a capital letter:

Good:
```
feat(portal): Add Repository-Level Pull Command to Artifact List Tab
fix: Allow Negative Serial Numbers in X509 Certificates
ci: Split Image Builds into Parallel Matrix Jobs
```

Bad:
```
Updated the portal
Fix bug
feat: add new feature
Merge pull request #5
```

### 4. Scopes (Optional but Recommended)

Use a scope in parentheses to indicate the component:

```
feat(portal): ...
fix(core): ...
upstream(proxy): ...
ci(release): ...
```

### 5. PR Description

Use the following template for your PR description:

```markdown
## Summary
<!-- Brief description of what this PR does -->

## Related Issues
<!-- Fixes #123 -->

## Type of Change
- [ ] Bug fix (`fix:`)
- [ ] New feature (`feat:`)
- [ ] Breaking change (`feat!:` / `fix!:`)
- [ ] Documentation (`docs:`)
- [ ] Refactoring (`refactor:`)
- [ ] CI/CD or build changes (`ci:` / `build:`)
- [ ] Upstream Harbor cherry-pick (`upstream:`)
- [ ] Dependencies update (`chore:`)
- [ ] Tests (`test:`)

## Testing
- [ ] Unit tests added/updated
- [ ] Manual testing performed

## Checklist
- [ ] PR title follows [Conventional Commits](https://www.conventionalcommits.org/) format
- [ ] Commits are signed off (`git commit -s`)
- [ ] No new warnings introduced

## Release Notes
<!--
Required for feat: and fix: PRs: notes when users are affected, otherwise N/A.
Keep this the last section. See "Adding Release Notes to Your PR".
-->
```

### 6. Breaking Changes

For breaking changes, use `!` after the type and add a `BREAKING CHANGE:` footer in the **squash commit body** (the GitHub merge dialog body field, not the PR description body):

```
feat!: remove legacy v1 API endpoints

BREAKING CHANGE: The /api/v1 endpoints have been removed. Migrate to /api/v2.
```

---

## Merging a Pull Request

### Always Use Squash and Merge

When merging any PR, **always choose "Squash and merge"** on GitHub. Never use "Create a merge commit" or "Rebase and merge".

Why this matters: non-squash merges create `Merge pull request #N` commits on main. These commits do not follow Conventional Commits format and break release-please, which reads commit messages to decide when and how to bump the version.

**How to squash merge:**

1. Click the dropdown arrow next to the merge button
2. Select "Squash and merge"
3. Edit the commit title to match the PR title (GitHub usually pre-fills this)
4. Add any relevant body text or `BREAKING CHANGE:` footer
5. Ensure the `Signed-off-by:` line is present in the body
6. Click "Confirm squash and merge"

### What Lands on Release Branches

After squash merging, exactly one commit lands on `main` or a `release-X.Y` maintenance branch with the message from the PR title. This is the commit release-please reads.

---

## How Releases Work

Releases are fully automated via [release-please](https://github.com/googleapis/release-please).
Maintainers should use [RELEASE.md](RELEASE.md) as the release and backport runbook.

### The Flow

1. A `feat:`, `fix:`, or `upstream:` PR is squash-merged to `main`
2. Release-please scans commits since the last release
3. It opens a `chore: release X.Y.0` PR that updates `.release-please-manifest.json` and `CHANGELOG.md`
4. The release workflow advances `VERSION` on that PR branch to the following minor development target
5. Maintainer reviews and merges the release PR (squash merge)
6. GitHub Release is created automatically from the manifest version
7. Docker images are built, signed, and pushed with the release-please output version
8. A `release-X.Y` maintenance branch is created automatically and its `VERSION` is reset to `X.Y.0`

On `main`, `VERSION` is the next development target, not the last published release. For example, after publishing `v2.16.0`, `main` immediately moves to `VERSION` `2.17.0`. `.release-please-manifest.json` remains the authoritative release-please record of published versions.

### Maintenance Branches

Patch releases are cut from `release-X.Y` branches, for example `release-2.15` produces `v2.15.1`, `v2.15.2`, and later patch releases.

Maintenance branches use release-please with patch-only versioning. Even if a backported commit is titled `feat:`, the maintenance branch still produces a patch release.

For eligible merged PRs on `main`, a maintainer can comment `/backport vX.Y` on the merged PR to cherry-pick the merge commit and open a backport PR against `release-X.Y`.

### Version Bump Rules

| Commit type | `main` bump | `release-X.Y` bump | Example |
|-------------|-------------|--------------------|---------|
| `fix:` | Minor | Patch | `main`: `2.16.0` -> `2.17.0`; `release-2.16`: `2.16.0` -> `2.16.1` |
| `upstream:` | Minor | Patch | `main`: `2.16.0` -> `2.17.0`; `release-2.16`: `2.16.0` -> `2.16.1` |
| `perf:` | Minor | Patch | `main`: `2.16.0` -> `2.17.0`; `release-2.16`: `2.16.0` -> `2.16.1` |
| `feat:` | Minor | Patch | `main`: `2.16.0` -> `2.17.0`; `release-2.16`: `2.16.0` -> `2.16.1` |
| `feat!:` / `BREAKING CHANGE:` | Minor | Patch | `main`: `2.16.0` -> `2.17.0`; `release-2.16`: `2.16.0` -> `2.16.1` |
| `ci:` / `chore:` / `docs:` / `test:` / `build:` | No release | No release | - |

### What Triggers a Release PR

Release-please only counts commits that touch files outside of these excluded paths:

- `.github/`
- `docs/`
- `tests/`

A `feat:` PR that only changes `.github/` files (e.g. a CI workflow improvement) will NOT trigger a version bump. Use `ci:` for such changes.

### CHANGELOG.md

The changelog is generated automatically from squash commit messages. `ci:`, `chore:`, `test:`, and `build:` commits are hidden from the changelog. Only `feat:`, `fix:`, `upstream:`, `perf:`, `revert:`, `refactor:`, and `docs:` appear.

### Upstream Cherry-Picks

Use `upstream:` for cherry-picked changes from `goharbor/harbor` so release-please puts them in the `Upstream` release notes section.

Add the upstream PR and author to the commit body so the release notes can show the original attribution instead of the sync bot:

```text
upstream(proxy): Preserve URL path prefix during registry auth discovery

Upstream-PR: goharbor/harbor#12345
Upstream-Author: @original-author
Signed-off-by: Your Name <your@email.com>
```

The GitHub release note will render that entry as `by @original-author in goharbor/harbor#12345`.

### Commercial Patch Commits

Commercial patches can use a simple subject instead of a conventional commit. The patch `Subject:` becomes the release-note title, and the patch body before `---` becomes the description:

```text
Subject: [PATCH] Branding customization

Allows operators to configure product branding for the portal without rebuilding
the 8gcr image.

Supports custom names, logos, and landing page copy from deployment
configuration.
---
```

This renders in the release notes as:

```markdown
- **Branding customization**

  Allows operators to configure product branding for the portal without rebuilding
  the 8gcr image.

  Supports custom names, logos, and landing page copy from deployment
  configuration.
```

---

## Adding Release Notes to Your PR

`feat:` and `fix:` PRs end their description with a `## Release Notes` section. The release pipeline puts its text under the PR's entry in the GitHub Release changelog, so readers see the note in Features, Fixes or Upstream, next to the PR it belongs to. It does not affect `CHANGELOG.md`.

```markdown
## Release Notes

Adds federated OIDC support. Configure it with the new `federated_oidc` key in `harbor.yml`;
see the [OIDC documentation](https://docs.example.com/oidc).
```

**Write notes when, without them, someone running Harbor would act differently after upgrading or be surprised by what changed.** For `feat:` that is almost always the case. A `fix:` qualifies when at least one of these holds:

- **Action needed**: users change config, migrate, clean up or re-check something
- **Behaviour change**: something works differently or stops working, or a default or permission changes
- **New decision**: the fix adds a setting users may want to set
- **Security fix** with an advisory (GHSA or CVE)
- **Visible failure gone**: an outage, data loss or regression users noticed and may have worked around

Otherwise write `N/A`: internal fixes without a visible symptom, refactors, schema plumbing, dependency bumps without a CVE, and bugs that never shipped in a release.

**Rules** (the `release-notes` PR check enforces them):

- `feat:` and `fix:` PRs need the section; its content is the notes or `N/A`. Breaking changes (any type with `!`, such as `feat!:`) need notes
- At most 550 characters as rendered; link targets, images and Markdown markers do not count. Put details in the docs and link to them
- Last section of the description, with no headings inside. Any heading ends the section, so `### Tests` or `### Backport` placed below it are not published
- No alert boxes such as `> [!NOTE]`; they do not render inside the changelog list. Use plain text or **bold**
- Write for users: what changed and what they need to do. HTML comments are stripped

---

## Local Development Setup

Install [lefthook](https://github.com/evilmartians/lefthook) to enforce these rules locally before pushing:

```bash
lefthook install
```

Hooks enforce:
- Conventional commit message format on every commit
- DCO sign-off presence
- Spell check on staged `.md` and `.yml` files

### Common Task Commands

```bash
task dev:up           # Start dev environment with hot reload
task build            # Build all Go binaries
task test:quick       # API lint + unit tests (fast)
task test:unit        # Go unit tests with race detection
task test:lint        # golangci-lint
task images           # Build and push Docker images
task info             # Print version and build info
```

<<<<<<< HEAD
See [README.md](README.md) for full prerequisites and setup instructions.
=======
The commit message should follow the convention on [How to Write a Git Commit Message](http://chris.beams.io/posts/git-commit/). Be sure to include any related GitHub issue references in the commit message. See [GFM syntax](https://guides.github.com/features/mastering-markdown/#GitHub-flavored-markdown) for referencing issues and commits.

To help write conformant commit messages, it is recommended to set up the [git-good-commit](https://github.com/tommarshall/git-good-commit) commit hook. Run this command in the Harbor repo's root directory:

```sh
curl https://cdn.jsdelivr.net/gh/tommarshall/git-good-commit@v0.6.1/hook.sh > .git/hooks/commit-msg && chmod +x .git/hooks/commit-msg
```

### Automated Testing

Check the CI results for your pull request and investigate any failures caused by your changes.

1. For Go changes, the `UTTEST` job in the [GitHub Actions CI workflow](.github/workflows/CI.yml) runs
   `make go_check`, including `golangci-lint`, then runs the Go unit tests with race detection and coverage.
   Review the coverage report and add tests for uncovered code.
2. The `APITEST_*` jobs run end-to-end API tests. The `OFFLINE` job builds the online and offline installers.

### Push and Create PR
When ready for review, push your branch to your fork repository on `github.com`:
```sh
git push --force-with-lease $user my_feature

```

Then visit your fork at https://github.com/$user/harbor and click the `Compare & Pull Request` button next to your `my_feature` branch to create a new pull request (PR). Description of a pull request should refer to all the issues that it addresses. Remember to put a reference to issues (such as `Closes #XXX` and `Fixes #XXX`) in commits so that the issues can be closed when the PR is merged.

Once your pull request has been opened it will be assigned to one or more reviewers. Those reviewers will do a thorough code review, looking for correctness, bugs, opportunities for improvement, documentation and comments, and style.

Commit changes made in response to review comments to the same branch on your fork.

## Reporting issues

It is a great way to contribute to Harbor by reporting an issue. Well-written and complete bug reports are always welcome! Please open an issue on GitHub and follow the template to fill in required information.

Before opening any issue, please look up the existing [issues](https://github.com/goharbor/harbor/issues) to avoid submitting a duplicate.
If you find a match, you can "subscribe" to it to get notified on updates. If you have additional helpful information about the issue, please leave a comment.

When reporting issues, always include:

* Version of docker engine and docker-compose
* Configuration files of Harbor
* Log files in /var/log/harbor/

Because the issues are open to the public, when submitting the log and configuration files, be sure to remove any sensitive information, e.g. user name, password, IP address, and company name. You can
replace those parts with "REDACTED" or other strings like "****".

Be sure to include the steps to reproduce the problem if applicable. It can help us understand and fix your issue faster.

## Documenting

Update the documentation if you are creating or changing features. Good documentation is as important as the code itself.

The main location for the documentation is the [website repository](https://github.com/goharbor/website). The images referred to in documents can be placed in `docs/img` in that repo.

Documents are written with Markdown. See [Writing on GitHub](https://help.github.com/categories/writing-on-github/) for more details.

## Develop and propose new features.
### The following simple process can be used to submit new features or changes to the existing code.

- See if your feature is already being worked on. Check both the [Issues](https://github.com/goharbor/harbor/issues) and the [PRs](https://github.com/goharbor/harbor/pulls) in the main Harbor repository as well as the [Community repository](https://github.com/goharbor/community).
- Submit(open PR) the new proposal at [community/proposals/new](https://github.com/goharbor/community/tree/main/proposals/new) using the already existing [template](https://github.com/goharbor/community/blob/main/proposals/TEMPLATE.md)
- The proposal must be labeled as "kind/proposal" - check examples [here](https://github.com/goharbor/community/pulls?q=is%3Apr+is%3Aopen+sort%3Aupdated-desc+label%3Akind%2Fproposal)
- The proposal can be modified and adapted to meet the requirements from the community, other maintainers and contributors. The overall architecture needs to be consistent to avoid duplicate work in the [Roadmap](https://github.com/goharbor/harbor/wiki#roadmap).
- Proposal should be discussed at Community meeting [Community Meeting agenda](https://github.com/goharbor/community/wiki/Harbor-Community-Meetings) to be presented to maintainers and contributors.
- When reviewed and approved it can be implemented either by the original submitter or anyone else from the community which we highly encourage, as the project is community driven. Open PRs in the respective repositories with all the necessary code and test changes as described in the current document.
- Once implemented or during the implementation, the PRs are reviewed by maintainers and contributors, following the best practices and methods.
- After merging the new PRs, the proposal must be moved to [community/proposals](https://github.com/goharbor/community/tree/main/proposals) and marked as done!
- You have made Harbor even better, congratulations. Thank you!

[community-meetings]: https://github.com/goharbor/community/blob/main/MEETING_SCHEDULE.md
[past-meetings]: https://www.youtube.com/playlist?list=PLgInP-D86bCwTC0DYAa1pgupsQIAWPomv
[users-slack]: https://cloud-native.slack.com/archives/CC1E09J6S
[dev-slack]: https://cloud-native.slack.com/archives/CC1E0J0MC
[cncf-slack]: https://slack.cncf.io
[users-dl]: https://lists.cncf.io/g/harbor-users
[dev-dl]: https://lists.cncf.io/g/harbor-dev
[twitter]: http://twitter.com/project_harbor
>>>>>>> 9923b3914 (docs: use the current Go lint workflow in the contribution guide (#24428))
