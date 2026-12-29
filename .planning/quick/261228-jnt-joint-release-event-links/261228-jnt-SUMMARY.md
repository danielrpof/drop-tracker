---
phase: quick-261228-jnt
plan: 01
subsystem: detection, watchlist
tags: [events, dedup, migration, watchlist]
status: complete
completed: 2026-12-28
key-files:
  created: [internal/db/migrations/000013_event_artists.up.sql, internal/detection/joint_release_test.go, docs/adr/0005-joint-releases-link-artists-to-one-event.md]
  modified: [queries/events.sql, queries/watchlist.sql, internal/detection/detector.go, CONTEXT.md]
key-decisions:
  - "event_artists link table; events_dedup_key unchanged for N-1 rollback (ADR 0005)"
requirements-completed: [QUICK-261228-jnt]
commits: 2
---

# Quick Task 261228-jnt Summary

Joint releases now set the latest and upcoming dates of every watched artist on them,
with one event and one alert. Code commit: `7d9024a`.

## Verification

- New tests failed before the change and pass after it.
- `main`'s detection and notifier tests pass against the 000013 schema (N-1 stand-in).
- vet, golangci-lint, migration-check and sqlc regeneration clean.
- Full race suite green (25 packages), coverage 90.67%.
- `TestPoller_RunDeezerCycle_RecordsNewRelease` was a pre-existing flake (Deezer ids 1 and 2
  shared with `internal/detection` tests); it now uses its own ids.

## Follow-ups

- History lists and filters a joint release under its first artist only.
- Release dates are still write-once; upstream date corrections are ignored.
