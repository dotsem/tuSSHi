---
status: approved
pr: []
depends: []
supersedes: []
superseded_by: []
---

# 0001: CI quality gates with dotactions

## Why

- Coverage is only written to the job summary, so a PR can lower it unnoticed.
- SAST is limited to `gosec` in golangci-lint, so cross-ruleset findings and workflow vulnerabilities are missed.
- Scans run only on pushes and PRs, so a new advisory against unchanged code goes unseen.
- CI is hand-rolled although `dotactions/go` and `dotactions/security` maintain the same jobs, so fixes are made twice.
- CI compiles for Linux only while releases ship Windows and macOS, so a broken platform surfaces at release time.
- `release.yml` publishes without running tests, so a tag on a broken commit ships.

## Scope

In:

- Lint, test, coverage and cross-compile checks in the `CI` workflow
- govulncheck, Semgrep and zizmor in a new `Security` workflow, on PRs, on `main` and weekly
- `gofmt` as a golangci-lint formatter
- Release through `dotactions/go`, with a GoReleaser config free of deprecated keys
- Removing the local `.github/actions/setup-go` action
- Minimal fixes for findings that the new checks report

Out:

- Changing what a release contains: platforms, archive types, changelog rules, signing or package managers
- Publishing a release: the maintainer pushes the tag
- Trivy: there is no container image, and govulncheck and GitHub secret scanning cover the rest
- CodeQL and branch protection: repository settings, owned by the maintainer
- Writing tests to raise coverage; refactoring Go code beyond a reported finding
- `lefthook.yml` and the `justfile`

## Design

### Call reusable workflows, pinned to release SHAs

Use `dotactions/go` v0.2.5 (`cd6a39428a3be5957848e162761248e8ec98c0c9`) and `dotactions/security` v0.4.0 (`1b234222a036c8b042ecb740085145b07475dc37`), with the version as a comment. The existing Dependabot config keeps them current. Use the golangci-lint version pinned by `dotactions/go`.

A caller must grant every permission the called workflow lists, even for features it turns off. Otherwise GitHub rejects the run.

Rejected: floating minor tags, because they are mutable.

### Coverage gate calls getsentry/coverage-action directly

`dotactions/go` `ci.yml` runs the same action but hardcodes it as informational, so it can never fail a PR. Set `coverage-report: false` there. A separate `Coverage` job downloads the `go-coverage` artifact and runs `getsentry/coverage-action` 0.6.0 (`d46dec1f0e6900bbcfac9eef730a6e4dd8f48013`) on `coverage.out`:

```yaml
target-project: auto # compare with main
threshold-project: "1"
target-patch: "70"
fail-on-error: "true"
disable-telemetry: "true" # crash reports go to Sentry otherwise
```

It also posts the PR comment, with test reporting and file search off. The write token stays in this job, which never runs repository code. Fork PRs skip it because their token is read-only.

Rejected: a fixed project percentage, because it needs manual raising. Rejected: the `dotactions/coverage-action` fork, because it has no release.

### Two govulncheck jobs: one gates, one reports

`dotactions/go` `govulncheck.yml` counts every SARIF result, including vulnerabilities in code that is never called. Gating on it would block PRs for unreachable code. Use it report-only (`fail-on-findings: false`), and keep a plain `govulncheck ./...` job, which fails only on reachable vulnerabilities, as today.

### Semgrep and zizmor block from the first merge

Both run with `fail-on-findings: true`. Semgrep uses `p/default p/golang`. Triage the existing findings in this PR: fix real ones, and suppress false positives inline with a reason. Never disable a whole ruleset.

### Weekly scans report through issues

The `Security` workflow also runs weekly and on manual dispatch. `manage-issue` is on for those two events only, so PR and push runs never open issues.

### No path filters on required checks

A workflow skipped by `paths-ignore` leaves its required check pending forever, which would block docs-only PRs once `main` is protected. Both workflows therefore run on every PR and drop the current `**.md` filter.

### Release calls dotactions/go release.yml

It runs the tests in a read-only job first, so a failing tag publishes nothing. The build cache is off, so cached content cannot reach a published binary. The calling job grants `contents: write`; the trigger stays `v*` tags, and a running release is never cancelled.

This moves GoReleaser from v2.7.0 to v2.20.5, where `archives.format` and `format_overrides.format` are deprecated. Replace them with their `formats` list equivalents, keeping `tar.gz` and `zip` for Windows.

### No local actions

`dotactions/go/setup` replaces `.github/actions/setup-go` in every job that needs Go directly. The Go version then comes from `go.mod` instead of a hardcoded default. `go.mod` gets a `toolchain` line with the current patch release, because the `go` line alone would build releases with the older 1.26.3.

## Risks

- R1: Removing the standalone `gofmt -s` step silently drops the formatting check
- R2: The coverage gate passes without a baseline: before the first `main` run, or after its artifact expires
- R3: The newer golangci-lint or the new scanners report many existing findings
- R4: Fork PRs bypass the coverage gate
- R5: The release workflow only runs on a tag, and the repository has no release yet, so a mistake shows up on the first real release

## Plan

1. `chore(lint): check gofmt through golangci-lint (.golangci.yml)`
2. `ci(actions): use dotactions for lint and test, add coverage gate and cross-compile (.github/workflows/push.yml)`
3. `ci(security): add govulncheck, semgrep and zizmor (.github/workflows/security.yml)`
4. `ci(release): use dotactions release workflow (.github/workflows/release.yml, .goreleaser.yaml)`
5. `ci(actions): remove local setup-go action (.github/actions/setup-go/action.yml)`
6. `fix(security): resolve scanner findings (files reported by the scans)`

Step 1 comes first so formatting is never unchecked. The current `vulncheck` job moves out of `push.yml` in step 3, not step 2. Step 5 follows only once no workflow uses the local action.

After merge, the maintainer enables CodeQL default setup and protects `main`, requiring the lint, test, coverage, build, govulncheck gate, Semgrep and zizmor checks. Select the names as they appear in a real run, because reusable workflows prefix them.

## Verification

- A1: Lint and tests run through `dotactions/go` — both jobs are green on the PR
- A2: A PR shows its coverage against `main` in a comment — comment present on the first PR after merge
- A3: A coverage drop over 1% or changed-line coverage under 70% fails the PR — throwaway PR with untested code fails `Coverage`
- A4: Linux, macOS and Windows builds of `./cmd/tusshi` compile with `CGO_ENABLED=0` — build job is green for all three
- A5: Semgrep and zizmor findings fail a PR — throwaway PR with an unpinned action fails zizmor; Semgrep job sets `fail-on-findings: true`
- A6: A reachable vulnerability fails CI, an unreachable one is only reported — review the inputs of both govulncheck jobs
- A7: Scheduled findings land in an issue — manual dispatch on `main` completes; an issue exists if there are findings
- A8: The workflow files are valid — `actionlint` reports nothing
- A9: A tag with failing tests publishes nothing — review that the release call leaves `run-tests` at its default
- A10: The GoReleaser config is valid without deprecations — `goreleaser check` passes on v2.20.5
- A11: No local actions remain — `.github/actions` is gone and no workflow references `./.github/actions`
- R1: `golangci-lint run` fails on a deliberately misformatted file
- R2: The first `main` run stores a baseline and the next PR shows a delta; expiry accepted, because any push to `main` renews it
- R3: All jobs are green before merge, with a reason on every suppression
- R4: accepted, lint and tests still run on forks and the maintainer reviews coverage by hand
- R5: `goreleaser release --snapshot --clean` on v2.20.5 builds all archives and checksums locally before merge

## Assumptions

- The 1% and 70% thresholds are starting values. The action's default of 80% for changed lines is strict for TUI code.
- Push triggers narrow to `main`; the `master` and `dev` branches in the current trigger do not exist on the remote.
- The cross-compile job builds amd64 only, because the platform differences are in the OS, not the architecture.
- The existing `docs/specs/session-banner.md` predates numbering and stays as it is.
- One PR covers CI, security and release at the maintainer's request.
- The maintainer allowed the implementing agent to commit on a branch, an exception to `AGENTS.md`. Pushing stays with the maintainer.
