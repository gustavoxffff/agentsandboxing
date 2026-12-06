# SPEC-0003: Mount pnpm shim target directory for sandboxed commands

- Status: Accepted
- Date: 2026-12-06
- Owner: gustavoxffff
- Issue: https://github.com/gustavoxffff/agentsandboxing/issues/15
- Supersedes: N/A
- Feedback deadline: 2026-12-13

## Problem

Running `asb run opencode --standalone` (the default v1 command) fails inside
the sandbox because the command is resolved through a pnpm shell shim whose real
binary lives outside the mounts:

```
/home/gustavo/.local/share/pnpm/bin/opencode: line 82:
.../global/v11/<hash>/node_modules/@opencode/cli/bin/opencode.exe:
No such file or directory
```

`resolveCommand` (`internal/sandbox/bwrap.go:186`) resolves `opencode` to the
pnpm shim script at `~/.local/share/pnpm/bin/opencode`. `extraCommandMount`
(`internal/sandbox/bwrap.go:217`) only re-mounts that shim script path itself
inside the sandbox. The shim then `exec`s its real target, named by the trailing
`# cmd-shim-target=<path>` comment
(`~/.local/share/pnpm/global/v11/<hash>/.../bin/opencode.exe`). That target
directory is not mounted inside the sandbox, so the exec fails with `ENOENT`.

This affects any command installed via pnpm global/bin shims (opencode is the
default command in v1), not just opencode.

## TODO

- [x] Detect pnpm shims via the `# cmd-shim-target=` comment in
      `extraCommandMount` and re-mount both the shim script and the directory
      holding the real binary read-only inside the sandbox.
- [x] Add regression tests covering `findCmdShimTarget`, `extraCommandMount` for
      shim and plain commands, and a `BuildArgs` integration test verifying both
      `--ro-bind` entries appear.
- [x] Red run against pre-fix code, SHA-256 of test file, then green run.
      (SHA-256 at red time: `33340d32bb21b2a163cfb405a7cebe89f42c579753ac2d05bc76c68f2abcf3a8`)
- [x] `go test ./...`, `go vet ./...`, `gofmt -l`, `scripts/check-docs.sh` pass.
- [x] Mutation gate for the changed Go code (2 killed, 0 lived; efficacy 100%,
      mcover 100%).

## NOT TODO

- Mounting arbitrary non-shim command dependencies beyond the existing
  `/nix/store`, `/opt`, `/snap` handling.
- Changing the `--clearenv`/`--setenv` restricted set.

## Expected outcome

`asb run opencode --standalone` (and any pnpm-shimmed command) starts inside
the sandbox instead of failing with `No such file or directory`. The shim script
and the directory containing its real binary are both bind-mounted read-only.

## Options considered

### Option A: mount only the shim script (current, buggy)

`extraCommandMount` returns the shim script path only. The shim runs but its
`exec` of the real binary fails with `ENOENT`.

Pros: minimal change.
Cons: broken for pnpm shims; default `opencode` command unusable.

### Option B: mount the shim script and the shim target directory (preferred)

Detect pnpm shims via the trailing `# cmd-shim-target=<path>` comment and
return both the shim path and `filepath.Dir(target)` as mounts.

Pros: fixes the root cause; generic to any pnpm shim; keeps the closed
environment (`--clearenv`, tool-owned `--setenv` only).
Cons: slightly more code; must apply the same project/host-root/base-dir guards
to the target directory so nothing outside the allowed set is mounted.

### Option C: resolve shims to their real binary and mount that instead

Follow `# cmd-shim-target=` and mount the real binary path (not its directory)
as the command.

Pros: fewer mounts.
Cons: the shim script itself would no longer be mounted, breaking the shim's
`exec` of its own path; fragile if the shim references other files beside the
target.

Decision pending acceptance: Option B.

## Decision

Option B: detect pnpm shims via the trailing `# cmd-shim-target=<path>`
comment and re-mount both the shim script and `filepath.Dir(target)` (the
directory holding the real binary) read-only inside the sandbox, applying the
same project/host-root/base-dir guards to the target directory.

## Consequences

- `asb run opencode --standalone` (and any pnpm-shimmed command) starts inside
  the sandbox instead of failing with `No such file or directory`.
- The closed environment is preserved: `--clearenv` stays, and the added mounts
  are read-only bind mounts (not `--setenv`), so no secrets reach the bwrap argv.
- Slightly more code in `extraCommandMount` plus a new unexported
  `findCmdShimTarget` helper; covered by regression tests and the mutation gate.
- Non-shim commands are unaffected: only their own path is mounted as before.

## Acceptance

The spec can be accepted when all of these are true:

- [x] `asb run opencode --version` exits 0 inside the sandbox.
- [x] Regression tests pass; red run against pre-fix code captured.
- [x] No blocking question remains.
- [x] `go test ./...`, `go vet ./...`, `gofmt -l`, `scripts/check-docs.sh` pass.
- [x] Mutation gate thresholds met (2 killed, 0 lived; efficacy 100%, mcover
      100%); surviving mutants recorded in docs/mutation-triage.md.

## Gates

- Open questions resolved in `Options considered`.
- Feedback deadline reached without a blocking objection.

## Tests

- Unit tests in `internal/sandbox/sandbox_test.go`:
  - `TestFindCmdShimTarget`
  - `TestExtraCommandMountPnpmShimMountsTargetDir`
  - `TestExtraCommandMountPlainCommand`
  - `TestBuildArgsMountsPnpmShimTargetDir`
- End-to-end: `asb run opencode --version` inside the sandbox exits 0.
- Mutation gate: `scripts/mutation.sh --diff origin/main`.

## Backlog

The canonical backlog is the pinned GitHub backlog issue
[#12](https://github.com/gustavoxffff/agentsandboxing/issues/12). This table
lists only the items deferred from this spec. Each row needs an owner, an issue
or reason, and a due date.

| Item | Owner | Issue | Due | Status |

## References

- Code: `internal/sandbox/bwrap.go` (`extraCommandMount`, `findCmdShimTarget`),
  `internal/sandbox/sandbox_test.go`
- Issue: https://github.com/gustavoxffff/agentsandboxing/issues/15

## Revisions

| Date | Change | Reason |
