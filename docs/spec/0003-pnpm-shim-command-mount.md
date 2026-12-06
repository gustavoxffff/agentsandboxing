# SPEC-0003: Mount pnpm shim target directory for sandboxed commands

- Status: Draft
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

- [ ] Detect pnpm shims via the `# cmd-shim-target=` comment in
      `extraCommandMount` and re-mount both the shim script and the directory
      holding the real binary read-only inside the sandbox.
- [ ] Add regression tests covering `findCmdShimTarget`, `extraCommandMount` for
      shim and plain commands, and a `BuildArgs` integration test verifying both
      `--ro-bind` entries appear.
- [ ] Red run against pre-fix code, SHA-256 of test file, then green run.
- [ ] `go test ./...`, `go vet ./...`, `gofmt -l`, `scripts/check-docs.sh` pass.
- [ ] Mutation gate for the changed Go code.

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

_Pending acceptance._

## Consequences

_Pending acceptance._

## Acceptance

The spec can be accepted when all of these are true:

- [ ] `asb run opencode --version` exits 0 inside the sandbox.
- [ ] Regression tests pass; red run against pre-fix code captured.
- [ ] No blocking question remains.
- [ ] `go test ./...`, `go vet ./...`, `gofmt -l`, `scripts/check-docs.sh` pass.
- [ ] Mutation gate thresholds met or surviving mutants triaged.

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
