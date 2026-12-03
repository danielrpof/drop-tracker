---
phase: quick-261203-ho8
plan: 01
subsystem: notifier
tags: [discord, embeds, notifier]
requires: []
provides:
  - "guest_feature embed: Artist, Featuring, Release Date, Type, cover-art thumbnail"
  - "deluxe_change embed: Artist, Tracks, Type"
affects: [internal/notifier]
tech-stack:
  added: []
  patterns: ["empty-string-to-omit via appendField", "coverThumbnail helper shared by all three formatters"]
key-files:
  created: []
  modified:
    - internal/notifier/format.go
    - internal/notifier/format_test.go
decisions:
  - "Featuring omission is an exact, case-sensitive comparison with ArtistName (DSC-1)"
  - "Type labels are unexported consts, tests assert the literal strings (DSC-3)"
requirements: [NTFY-02, NTFY-03]
status: complete
metrics:
  tasks: 2
  commits: 2
actuals:
  tasks: 2
  commits: 2
---

# Phase quick-261203-ho8 Plan 01: Enrich guest_feature and deluxe_change embeds Summary

Real-time guest_feature embeds now show Artist, Featuring (watched artist), Release Date, Type and a cover thumbnail. deluxe_change embeds now show Artist, Tracks and Type. All values come from existing events columns.

## Commits

| Task | Commit | Description |
|------|--------|-------------|
| 1 (tracer) | 3bc2248 | guest_feature: Featuring, Release Date, Type, cover art; `featuringValue` and `coverThumbnail` helpers |
| 2 | 6b5da45 | deluxe_change: Artist first, Type last; `typeLabelDeluxeChange` |

## Changes

- `format.go`: `featuringValue` returns "" when WatchedArtistName is nil, empty, or equal to ArtistName, so `appendField` drops the field. `coverThumbnail` replaced the inline thumbnail blocks in all three formatters (new_release output unchanged). The stale D-02 comment on `formatGuestFeature` was replaced with a 3-line one.
- `format_test.go`: ordered-field assertions (`slices.Equal`) for both embeds, the three Featuring omission cases, absent optional fields (nil and empty cover), and a worst-case budget table with new_release, guest_feature and deluxe_change rows (also asserts every field value is at most 1024 runes).
- Digest files, migrations, detection and web are untouched. `git diff --name-only dd5d0d5 -- internal/ cmd/ web/` lists only the two files above.

## Deviations from Plan

None. The plan was executed as written. The tests and implementation for each task were committed together after GREEN (DSC-6).

## Gates

| Gate | Result |
|------|--------|
| `go vet ./...` | pass, both commits |
| `golangci-lint run` | see "Pre-existing lint findings" below; no findings in format.go or format_test.go |
| `make db-up` | pass (Docker Desktop had to be launched; it came up within about 12 seconds) |
| `make sqlc-check` | pass, clean diff |
| gitleaks on staged files | pass, no leaks, both commits |
| Targeted tests (`TestFormatEmbed`, `TestDigest`, `TestBuildDigest`) and `go test -short ./internal/notifier/...` | pass, both commits |
| Full suite against the real Postgres, `go test ./... -count=1` with coverprofile, WITHOUT `-race` | pass, both commits |
| `make coverage-gate`, run against the non-race profile | 90.68% after Task 1, 90.74% after Task 2 (floor 80%) |

### Gates not run locally

`make test` and the race-enabled `make coverage-gate` profile could not run. `make test` runs `go test -race`, which needs cgo, and cgo is unavailable on this machine:

```
runtime/cgo: C:\Program Files\Go\pkg\tool\windows_amd64\cgo.exe: exit status 2
FAIL  github.com/danielrpof/drop-tracker/cmd/coverage-report [build failed]
```

Every package reported `[build failed]` for that reason. This is an environment limit, not a test failure. As a stand-in I ran the same suite without `-race`, with the same `TEST_DATABASE_URL` and `-coverpkg` list taken from `make -n test-integration`. That is evidence, not the gate itself. Run `make test` and `make coverage-gate` where cgo works (CI) before pushing. Precedent: quick 261118-krs.

### Pre-existing lint findings

`golangci-lint run` (v2.12.2) reports 6 staticcheck SA5011 findings in test files this task did not touch: `internal/httpserver/tags_test.go`, `internal/notifier/notifier_test.go`, `internal/watchlist/service_test.go` and `internal/poller/poller_test.go`. Which files appear varies between runs. The plan recorded 0 issues for `./internal/notifier/...` at baseline, so the linter version or cache may differ from the one used then. I did not fix them because they are out of scope. Running `golangci-lint run ./internal/notifier/...` after Task 1 flagged only `notifier_test.go:1562`, which I did not edit. This should be checked against CI's pinned golangci-lint version.

### Git hooks

Git hooks are not installed in this checkout (`core.hooksPath` is unset), so nothing ran automatically at commit time. gitleaks was run by hand on the staged files. `make hooks` was not run.

## Known Stubs

None.

## Threat Flags

None. No new endpoints, auth paths or URLs. T-ho8-01 is mitigated: every new field goes through `appendField` (1024-rune cap, empty values dropped), and the worst-case budget test covers both embeds.

## Self-Check: PASSED

- internal/notifier/format.go and format_test.go exist and are modified.
- Commits 3bc2248 and 6b5da45 are on feat/richer-feature-deluxe-embeds, with no AI attribution trailers.
