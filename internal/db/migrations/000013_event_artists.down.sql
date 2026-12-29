-- Paired down migration for 000013 (never run by the app; see
-- internal/db/migrations/README.md -- required to exist for the pair).
DROP TABLE event_artists;
