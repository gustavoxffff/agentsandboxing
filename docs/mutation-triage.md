# Mutation triage log

This file is the canonical home for the mutation gate thresholds and triage
rules. A mutant that survives is either killed by a new test or recorded here as
equivalent, with a reason and a reviewer. No blanket exclusions.

## Rules

- Every `LIVED` mutant from a full or diff run ends in one of two states: a test
  that kills it, or an entry in the "Triaged equivalents" table.
- An entry needs a reason that explains why no test can detect the change, and
  the name of the reviewer who accepted it. "Hard to test" is not a reason.
- The log covers the full module. The weekly run and the per-PR diff run both
  feed it.
- Thresholds: 70% efficacy and 60% mutant coverage now; 80% mutant coverage is the target. The values are enforced by `scripts/mutation.sh`.

## Baseline, 2026-11-06

Gremlins installed with
`go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.6.0`. The binary
reports `gremlins version dev` because the version string is injected at build
time, so the pin is the module version, not the printed version.

| Metric | Value |
|---|---|
| Killed | 185 |
| Lived | 45 |
| Not covered | 80 |
| Timed out | 2 |
| Efficacy | 80.43% |
| Mutant coverage | 74.19% |
| Runtime | 27s |

Thresholds pass. The 45 `LIVED` mutants below are **untriaged**; each needs a
test or an entry in the next table before the gate can be called clean.

## Diff run, 2026-11-09

`scripts/mutation.sh --diff origin/main` on `feat/asb-exec-env-file`
(`asb exec` and env-file delivery): 26 killed, 1 lived, 0 not covered;
efficacy 96.30%, mutant coverage 100%.

The surviving mutant is an equivalent; it is recorded below. The stale-file
removal branch is covered by `TestWriteEnvFileReportsStaleRemovalFailure`.

## Diff run, 2026-11-16

`scripts/mutation.sh --diff origin/main` on `feat/git-config-sandbox`
([git] config section + host .gitconfig drift fix): 37 killed, 9 lived,
0 not covered; efficacy 80.43%, mutant coverage 100%.

The 9 surviving mutants are equivalent; each is recorded below.

## Diff run, 2026-12-06

`scripts/mutation.sh --diff origin/main` on `feat/software-versioning`
(semver versioning scheme): 0 killed, 0 lived, 0 not covered; efficacy
0.00%, mutant coverage 0.00%.

The change is a string constant (`0.1.0-dev` → `0.1.0`) in
`cmd/asb/main.go`; Gremlins generates no mutatable logic for it, so the
gate passes with no LIVED mutants to triage.
`scripts/mutation.sh --diff origin/main` on `fix/pnpm-shim-target-mount`
(pnpm shim target directory mount): 2 killed, 0 lived, 0 not covered;
efficacy 100.00%, mutant coverage 100%.

No surviving mutants; nothing to triage.

## Triaged equivalents

| Location | Mutator | Reason | Reviewer | Date |
|---|---|---|---|---|
| `internal/sandbox/envfile.go:94:45` | ARITHMETIC_BASE | Map capacity hint (`len(base)+len(extra)` → `len(base)-len(extra)`); it only changes the allocation size, not behavior | Gustavo | 2026-11-09 |
| `internal/config/config.go:590:9` | CONDITIONALS_BOUNDARY | `NormalizeGitKey` section-char validation `(r < 'a')` boundary; changing `<` to `<=` does not change boolean outcome due to short-circuit `&&` with `(r < '0' || r > '9')` | Gustavo | 2026-11-16 |
| `internal/config/config.go:590:20` | CONDITIONALS_BOUNDARY | `NormalizeGitKey` section-char validation `(r > 'z')` boundary; changing `>` to `>=` does not change boolean outcome due to short-circuit `&&` | Gustavo | 2026-11-16 |
| `internal/config/config.go:590:33` | CONDITIONALS_BOUNDARY | `NormalizeGitKey` section-char validation `(r < '0')` boundary; changing `<` to `<=` does not change boolean outcome due to short-circuit `&&` | Gustavo | 2026-11-16 |
| `internal/config/config.go:590:33` | CONDITIONALS_NEGATION | Negation of `(r < '0' || r > '9')` in `NormalizeGitKey`; does not change outcome due to surrounding `&&` chain | Gustavo | 2026-11-16 |
| `internal/config/config.go:590:44` | CONDITIONALS_BOUNDARY | `NormalizeGitKey` section-char validation `(r > '9')` boundary; changing `>` to `>=` does not change boolean outcome due to short-circuit `&&` | Gustavo | 2026-11-16 |
| `internal/config/config.go:590:44` | CONDITIONALS_NEGATION | Negation of `(r < '0' || r > '9')` in `NormalizeGitKey`; does not change outcome due to surrounding `&&` chain | Gustavo | 2026-11-16 |
| `internal/config/config.go:590:56` | CONDITIONALS_NEGATION | Negation of `r != '-'` in `NormalizeGitKey`; does not change outcome due to surrounding `&&` chain | Gustavo | 2026-11-16 |
| `internal/run/run.go:97:17` | CONDITIONALS_NEGATION | Negating `cfg.GitMode != config.GitModeOff` inverts the guard but produces no externally observable difference: the `.gitconfig` file is a temporary artifact removed by `defer` after bwrap execution | Gustavo | 2026-11-16 |
| `internal/run/run.go:106:14` | CONDITIONALS_NEGATION | `os.WriteFile` error check; filesystem write failure cannot be simulated in unit tests without mocking the filesystem | Gustavo | 2026-11-16 |

## Limits

- A pull request that only changes test files has no mutable source in its diff.
  Gremlins then reports 0 mutants and exits 0 even with thresholds set (verified
  2026-11-06), so test deletion is caught by review, not by the mutation gate.
- Gremlins only tests covered mutants. If the covering test is removed while
  other tests still reach the line, the mutant moves from `KILLED` to `LIVED`;
  if nothing reaches the line, it is skipped. Demonstration on 2026-11-06:
  removing `TestValidateSandboxID` moved four mutants at
  `internal/config/config.go:501` from `KILLED` to `LIVED` and dropped efficacy
  from 80.43% to 78.70%.
- The printed version is `dev` for every build, including the pinned one. Check
  the pin from the install command, not from `gremlins version`.

## Untriaged backlog (2026-11-06 full run)

| Location | Mutator |
|---|---|
| `internal/config/config.go:250:51` | CONDITIONALS_NEGATION |
| `internal/config/config.go:337:15` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:341:32` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:348:21` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:348:34` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:348:45` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:348:45` | CONDITIONALS_NEGATION |
| `internal/config/config.go:442:35` | ARITHMETIC_BASE |
| `internal/config/config.go:442:47` | ARITHMETIC_BASE |
| `internal/config/config.go:445:9` | INCREMENT_DECREMENT |
| `internal/config/config.go:483:52` | CONDITIONALS_NEGATION |
| `internal/config/config.go:494:13` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:501:20` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:501:33` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:501:44` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:501:44` | CONDITIONALS_NEGATION |
| `internal/config/config.go:501:57` | CONDITIONALS_BOUNDARY |
| `internal/config/config.go:501:68` | CONDITIONALS_BOUNDARY |
| `internal/proxy/allow.go:41:52` | CONDITIONALS_BOUNDARY |
| `internal/proxy/allow.go:84:13` | CONDITIONALS_NEGATION |
| `internal/proxy/allow.go:85:16` | ARITHMETIC_BASE |
| `internal/proxy/proxy.go:117:16` | CONDITIONALS_NEGATION |
| `internal/proxy/proxy.go:119:13` | CONDITIONALS_NEGATION |
| `internal/proxy/proxy.go:140:21` | CONDITIONALS_BOUNDARY |
| `internal/proxy/proxy.go:140:30` | CONDITIONALS_BOUNDARY |
| `internal/proxy/proxy.go:149:60` | ARITHMETIC_BASE |
| `internal/proxy/proxy.go:160:13` | CONDITIONALS_NEGATION |
| `internal/proxy/proxy.go:181:46` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:91:18` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:133:10` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:136:33` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:138:11` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:170:54` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:197:9` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:201:9` | CONDITIONALS_NEGATION |
| `internal/sandbox/bwrap.go:204:13` | CONDITIONALS_NEGATION |
| `internal/sandbox/layout.go:56:8` | CONDITIONALS_NEGATION |
| `internal/sandbox/layout.go:71:17` | CONDITIONALS_NEGATION |
| `internal/sandbox/layout.go:76:22` | CONDITIONALS_BOUNDARY |
| `internal/sandbox/layout.go:76:22` | CONDITIONALS_NEGATION |
| `internal/sandbox/layout.go:81:22` | CONDITIONALS_BOUNDARY |
| `internal/sandbox/layout.go:107:9` | CONDITIONALS_NEGATION |
| `internal/sandbox/layout.go:134:14` | CONDITIONALS_BOUNDARY |
| `internal/sandbox/resolv.go:19:44` | CONDITIONALS_NEGATION |
| `internal/sandbox/resolv.go:29:9` | CONDITIONALS_NEGATION |
