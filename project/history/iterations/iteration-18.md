# OpsQuest iteration 18

Date: 2026-11-30

Version: unreleased

## Summary

OpsQuest now admits one writer per local profile. Two sessions that finish the
first two Linux missions in succession retain both completions and 85 XP.
Other terminals can inspect the latest saved progress throughout play.

## Delivered

- Play acquires the writer lock before loading player state or starting a
  companion or lab. It holds the lock across mission transitions and releases
  it after cleanup. Rename and reset use the same lock.
- The guide can still be read during play. Recording first-time onboarding
  requires ownership and a fresh profile load.
- Profile inspection reads a snapshot. A writer persists missing achievements
  derived from older profile data. On Windows, readers share delete access
  so the writer can replace the snapshot while a reader finishes.
- The Linux CI quality gate runs the process regression. Additional macOS
  and Windows jobs run the focused profile tests.

## Compatibility and safety

The JSON format, mission IDs, and reward rules remain compatible. The stable
sidecar lives beside the profile and survives reset. Its kernel lock releases
when the owner closes it or exits. An older executable can still bypass the
lock, so close older instances before sharing a profile. Separate profile
directories have independent locks. The implementation uses the project's
existing version of `golang.org/x/sys` as a direct dependency.

## Validation

| Command or check | Observed result |
| --- | --- |
| `go test -count=1 ./cmd/opsquest ./internal/cli ./internal/profile` | Passed on macOS ARM64, including concurrent writers, readers, an independent profile, legacy achievement reconciliation, cancellation, forced exit, and retry. |
| `make check-all` | Passed repository checks, catalog tests, vet, build, CLI smoke tests, and the full race suite on macOS. |
| `make docs-check ZENSICAL=/private/tmp/opsquest-k8s-docs-env/bin/zensical` | Strict build passed for 18 public pages. |
| `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go test -c -o <temp-dir>/ ./cmd/opsquest ./internal/cli ./internal/profile` | Built all three Linux test executables. |
| `/tests/opsquest.test -test.run Profile -test.v`, `/tests/cli.test -test.run Profile -test.v`, and `/tests/profile.test -test.v` | All passed inside a disposable offline Linux ARM64 container using the locally cached pinned BusyBox image. |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c -o <temp-dir>/ ./cmd/opsquest ./internal/cli ./internal/profile` | Built all three Windows test executables, including the test for replacing and resetting a profile with an open snapshot. |
| `./bin/opsquest play --once 1` | Sent SIGINT after the mission opened on macOS. An immediate retry in the same temporary profile earned 40 XP. |
| `git diff --check` | Passed. |

## Remaining work

A native Windows runner is needed to observe the Windows runtime results.
The local macOS host provided cross-compilation and a Linux container.

## Final repository state

The implementation, regression tests, CI changes, guides, and this report are
uncommitted on `main`. The working tree was clean when this iteration began.
