# OpsQuest iteration 19

Date: 2026-11-30

Version: unreleased

## Summary

A player can finish an asynchronously converging mission by typing `status`
after the final lab action. In mission 45, scaling the worker can return
while Pods are starting. Once the rollout is ready, a status check completes
the mission and saves the earned reward.

## Delivered

- Teaching commands and terminal status checks use the same completion decision.
  Each check evaluates the last lab output and current environment state.
- An incomplete status check shows outstanding objectives. A successful one
  closes the lab, saves progress, reports completion to the active interface,
  and returns control to the selected play route.
- Regression tests cover delayed readiness, hint-adjusted rewards, command
  practice, replay, continuous progression, and a failed cleanup.
- The player guides and browser companion controls describe the new behavior.

## Compatibility and safety

Existing missions and saved profiles work without migration. The game awards
practice credit only when a teaching command runs. A replay keeps its original
reward and completion record. The terminal owns execution and completion
decisions, and the browser receives the resulting snapshot.

## Validation

| Command | Observed result |
| --- | --- |
| `go test ./internal/game ./internal/cli` | Passed. Mission 45 stayed open through an early status check, finished with 90 XP after one hint, and advanced to mission 46 on web-assisted replay with zero additional XP. Cleanup failure left completion unsaved. |
| `go build -o bin/opsquest ./cmd/opsquest` and `./bin/opsquest play --once 45` | Passed on a disposable local kind cluster with a temporary profile. Scaling returned at 1/2 checks. Subsequent input consisted of status checks until completion. The CLI exited with 100 XP and one recorded use of kubectl. |
| `make check-all` | Passed repository checks, mission validation, tests, vet, build, CLI smoke tests, and the race suite. |
| `make docs-check ZENSICAL=/private/tmp/opsquest-k8s-docs-env/bin/zensical` | Passed the strict build for 18 public pages. |
| `git diff --check` | Passed. |

## Remaining work

The live acceptance run covered mission 45. The session-level tests exercise
the shared completion path used across tracks.

## Final repository state

The implementation, tests, player guidance, and report are uncommitted on
`main`. The working tree was clean at the start of this iteration.
