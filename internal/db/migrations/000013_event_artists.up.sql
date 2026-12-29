-- ADR 0005: other watched artists sharing an event already recorded under
-- events.artist_id. Additive: events_dedup_key must stay as-is because the
-- N-1 binary's ON CONFLICT names it.
CREATE TABLE event_artists (
    artist_id  BIGINT NOT NULL REFERENCES artists(id) ON DELETE CASCADE,
    event_id   BIGINT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    PRIMARY KEY (artist_id, event_id)
);

CREATE INDEX event_artists_event_idx ON event_artists (event_id);
