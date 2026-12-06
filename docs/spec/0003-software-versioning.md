# SPEC-0003: Software versioning scheme and bump procedure for asb

- Status: Accepted
- Date: 2026-12-06
- Owner: gustavoxffff
- Issue: https://github.com/gustavoxffff/agentsandboxing/issues/16
- Supersedes: N/A
- Feedback deadline: 2026-12-13

## Problem

The `asb` binary has no proper software versioning system. The version is a
single hardcoded constant `version = "0.1.0-dev"` in
`cmd/asb/main.go:25`, printed by `asb version`. There are no git tags, no
semantic versioning (semver) scheme, and no documented procedure for incrementing
the version.

This makes it impossible to:
- Track releases or know which `asb` build a user is running.
- Reproduce a specific build or correlate a binary with a config schema version
  (`asb.toml version = 1`, which is unrelated to the software version).
- Communicate breaking changes, features, and fixes in a standard way.

Cost of doing nothing: every release is indistinguishable from `0.1.0-dev`,
users cannot pin a version, and contributors have no convention for when to
bump.

## TODO

- [x] Choose a versioning scheme (semver) and a single source of truth for the
      `asb` version. (decision: Option B)
- [x] Wire `asb version` to print the scheme version. (implementation task)
- [x] Document the bump procedure (major/minor/patch semantics and how to
      increment). (in Decision/Consequences)
- [x] Add a test asserting `asb version` output format.
      (`TestVersionCmdPrintsSemver` in `cmd/asb/main_test.go`)
- [x] Update docs/links referencing the version.
      (No doc references a hardcoded version string; `docs/asb.md:151`
      lists the `asb version` command only. The spec documents the scheme
      and bump procedure.)
- [x] Run the mutation gate if Go logic changes.
      (0 mutants; gate passes, no LIVED to triage; recorded in
      docs/mutation-triage.md)

## NOT TODO

- Automated release tooling (GitHub Releases, changelog generation, CI
  publishing). Out of scope for v1.
- Tying the `asb.toml` config schema `version = 1` to the software version;
  they remain separate concerns.
- Version inference from git at build time unless the chosen option requires it.

## Expected outcome

`asb version` prints a semver version (e.g. `asb 0.1.0`) from a single source
of truth. A documented bump procedure tells contributors when to increment
major/minor/patch. A test locks the output format.

## Options considered

### Option A: Do nothing (status quo)

Keep `version = "0.1.0-dev"` hardcoded in `cmd/asb/main.go`.

Pros: zero change; no risk of breaking anything.
Cons: no release tracking, no reproducibility, no bump convention; `asb
version` always reports `0.1.0-dev` regardless of the actual release state.

### Option B: Single semver source of truth (accepted)

Define the `asb` version as semver `MAJOR.MINOR.PATCH` in one place
(e.g. a version constant in `cmd/asb/main.go`). `asb version` prints it. The
bump procedure is documented: major for breaking changes, minor for features,
patch for fixes. Optionally create a git tag at each release.

Pros: clear release tracking; reproducible builds; standard semver semantics;
simple to implement and document.
Cons: requires contributors to remember to bump and tag; version drift possible
if a change is made without a bump.

### Option C: Build-time version injection from git describe

Derive the version at build time via `git describe --tags` and inject with
`-ldflags`. Fall back to `0.1.0-dev` when no tag exists.

Pros: version always matches the git state; no manual drift.
Cons: version depends on tags being present; `0.1.0-dev` in untagged dev builds
is ambiguous; harder to test deterministically; couples release engineering to
git tag hygiene. This repo has no tags today, so C would report `0.1.0-dev`
for every dev build.

## Decision

Option B — single semver source of truth for the `asb` version. The version is
`MAJOR.MINOR.PATCH` following semantic versioning and lives in one place.
`asb version` prints it. Bump semantics: major for breaking changes, minor for
features, patch for fixes.

Reasons tied to the acceptance criteria:
- Simple, deterministic, and testable; version does not depend on git tag hygiene.
- Gives release tracking and reproducibility (a binary can be pinned to a version).
- Keeps the software version separate from the `asb.toml` config schema version
  (`version = 1`), which remains its own concern.

## Consequences

Positive effects:
- `asb version` reports a real semver version instead of `0.1.0-dev`.
- Contributors have a clear convention for when to increment major/minor/patch.
- A test locks the output format, preventing silent version drift.

Costs and risks:
- Contributors must remember to bump the version and create a git tag at each
  release; without discipline the source of truth can drift from reality.
- No automated release tooling (GitHub Releases, changelog generation) in v1;
  that is deferred to the backlog.

## Acceptance

The spec can be accepted when all of these are true:

- [x] A single source of truth for the `asb` version exists and follows semver.
- [x] `asb version` prints the scheme version (not `0.1.0-dev`).
- [x] The bump procedure is documented (major/minor/patch semantics).
- [x] A test locks the `asb version` output format.
      (`TestVersionCmdPrintsSemver` in `cmd/asb/main_test.go`)
- [x] `go test ./...`, `go vet ./...`, `gofmt -l`, `scripts/check-docs.sh` pass.
- [x] No blocking question remains; every `TODO` is done or moved to `Backlog`.

## Gates

- [x] Option chosen among A/B/C — owner: gustavoxffff — due: 2026-12-06 —
      blocks acceptance: yes → resolved: Option B.
- [x] Source-of-truth location decided — owner: gustavoxffff — due: 2026-12-06 —
      blocks acceptance: yes → resolved: constant in `cmd/asb/main.go` (single
      source of truth; see Options considered below).
- [x] Bump procedure documented — owner: gustavoxffff — due: 2026-12-06 —
      blocks acceptance: yes → resolved: in Decision/Consequences.

## Tests

- Unit/integration test asserting `asb version` prints the semver version from
  the source of truth.
- Mutation gate if Go logic changes (scripts/mutation.sh --diff origin/main).

## Backlog

The canonical backlog is the pinned GitHub backlog issue
[#12](https://github.com/gustavoxffff/agentsandboxing/issues/12). This table
lists only the items deferred from this spec. Each row needs an owner, an issue
or reason, and a due date.

| Item | Owner | Issue | Due | Status |

## References

- Code: `cmd/asb/main.go` (`version` constant, `version` command)
- Config schema version (unrelated): `internal/config/config.go` (`Version int`)
- Issue: https://github.com/gustavoxffff/agentsandboxing/issues/16

## Revisions

| Date | Change | Reason |
|------|--------|--------|
| 2026-12-06 | Status: Draft → In review | Options written; feedback deadline announced in issue #16 |
| 2026-12-06 | Status: In review → Accepted | Option B accepted (single semver source of truth); grill recorded in issue #16 |