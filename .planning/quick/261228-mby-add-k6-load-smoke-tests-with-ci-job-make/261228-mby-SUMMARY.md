---
phase: quick-261228-mby
plan: 01
subsystem: testing, ci
tags: [k6, load-test, smoke-test, github-actions]
status: complete
completed: 2026-12-28
duration: ~17 min
requires: []
provides:
  - "k6 smoke/load script with `make load-test`"
  - "`load-test` CI job on every push and PR"
affects: [.github/workflows/full-pipeline.yml, Makefile, README.md]
tech-stack:
  added: ["k6 2.4.0", "grafana/setup-k6-action v1.3.0", "grafana/run-k6-action v1.6.0"]
  patterns: ["CI invariant: fail if server.log shows poll or art-match activity"]
key-files:
  created: [test/load/smoke.js]
  modified: [Makefile, .github/workflows/full-pipeline.yml, README.md]
key-decisions:
  - "load-test is not in build-scan's needs, so runner noise cannot block a release"
requirements-completed: [QUICK-261228-mby]
commits: 3
plan_head_before: dce43947cea00b2aadd5c5343924cb61e5ec7f34
plan_head_after: 95895a797983684ebd3edd7e15c6bbb0f869a93f
actuals:
  tokens: 2808
  tasks: 3
  commits: 3
---

# Quick Task 261228-mby: k6 load and smoke tests Summary

One k6 script with `smoke` and `load` profiles, a `make load-test` target, a `load-test` CI job
and a README section. Both profiles passed every threshold locally against the real binary and
a real Postgres.

## Commits

| Task | Commit | Message |
|------|--------|---------|
| 1 | 692331a | test(load): add k6 smoke/load script and make load-test target |
| 2 | d89c9a7 | ci(load-test): run k6 smoke profile on every push and PR |
| 3 | 95895a7 | docs(readme): document k6 load tests |

## Local k6 results

k6 ran from `grafana/k6:2.4.0` in Docker against `host.docker.internal:8080`.

| Run | read p95 (< 200ms) | http_req_failed (< 1%) | checks (== 100%) | Exit |
|-----|--------------------|------------------------|------------------|------|
| smoke via `make load-test` | 9.18ms | 0.00% (0 of 698) | 100% (1044 of 1044) | 0 |
| load via `make load-test PROFILE=load` | 4.71ms | 0.00% (0 of 11987) | 100% (17976 of 17976) | 0 |
| smoke, CI action command shape | 7.2ms | 0.00% | 100% | 0 |

- The watchlist was `[]` after the runs. A seeded leftover `k6-vu-1` entry was swept before the load run.
- The load run left 25 placeholder rows in `artists` (one per VU). This is bounded and documented in the README.
- The server log had zero poll or art-match markers.
- Against a gated instance, setup aborted with "the passphrase gate is on" and make exited non-zero.
- Unknown `PROFILE=bogus` aborted at init and listed the valid profiles.
- The CI replay used the action's `run --address=` flags and file path, and wrote `k6-summary.json`.

## Other verification

- `actionlint` clean; workflow diff against dce4394 is additions only; `build-scan` needs unchanged.
- Both grafana action SHAs re-confirmed with `gh api`; both tags are still the latest releases.
- `go vet ./...` and `golangci-lint run` clean; `make sqlc-check` clean.
- `make test` failed to build here (`-race` needs cgo, which is broken on this machine). Without
  `-race`, the parallel `go test ./...` run had `context deadline exceeded` failures in `internal/db`,
  `httpserver`, `notifier`, `tags` and `watchlist`. All five passed when rerun with `-p 1`.
  No Go code changed.
- `make coverage-gate` passed at 90.82%, measured from the parallel run that had those failures.

## Deviations from Plan

1. **[Rule 2] Scratch database.** The app and the Go tests used `drop_tracker_k6`, not the dev
   database, so no k6 or test rows touched dev data. The scratch database was dropped afterwards.
2. **[CLAUDE.md] Full Definition-of-Done gates.** The plan asked only for `go vet`.
3. **Compiled binary instead of `go run`**, so the server process could be stopped cleanly.
4. **`docker compose stop postgres` instead of `make db-down`.** The container existed, stopped,
   before this task, and was left that way.

## Not verified

The `load-test` job has not run on GitHub yet (nothing was pushed). Its Postgres, wait-for-ready,
log-assertion and artifact steps are checked by actionlint only.

## Notes

This clone has no git hooks installed, so `gitleaks protect --staged` was run by hand before each
commit (no leaks). `make hooks` installs them.

## Known Stubs

None.

## Self-Check: PASSED

`test/load/smoke.js` exists, and commits 692331a, d89c9a7 and 95895a7 are on `ci/k6-load-test`.
