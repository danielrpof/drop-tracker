---
status: accepted
---

# A joint release is one event linked to every watched artist

## Context

`events` dedupes on `(event_type, source, external_id)`. When two watched
artists shared a release, the first one polled got the row and the second
insert was dropped, so the second artist's latest release date never moved.

## Decision

Keep one event per release. `event_artists` links it to the other watched
artists, written when a `new_release` insert conflicts with a row owned by
someone else. The Watchlist's latest and upcoming dates read both.

## Considered options

Adding `artist_id` to the unique key was rejected. The N-1 binary's
`ON CONFLICT` names the current key, so replacing it would make every event
insert fail after a rollback. It would also produce one Discord alert and one
History row per artist, needing a second dedup step.

## Consequences

- One alert per joint release, naming the artist polled first.
- No backfill: existing joint releases are linked on the next poll, because the
  seen-set is per artist and the insert is retried.
- History still lists and filters a joint release under its first artist only.
- `ListExternalIDs`, seed mode, and deluxe detection ignore links.
