---
phase: quick-261228-jnt
plan: 01
type: execute
requirements: [QUICK-261228-jnt]
---

# Quick Task 261228-jnt: joint releases count for every watched artist

**Problem:** `events` dedupes without the artist, so a release shared by two watched
artists only moves the latest release date of whichever was polled first.

**Decision:** link table instead of a new unique key (ADR 0005); the current key must
survive for the N-1 binary's `ON CONFLICT`.

## Tasks

1. Failing tests through the real detector for Deezer, MusicBrainz and upcoming dates.
2. Migration 000013 `event_artists`, `LinkEventArtist`, detector call, watchlist queries.
3. Gates, N-1 check, graph refresh.
