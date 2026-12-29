# Graph Report - drop-tracker  (2026-12-28)

## Corpus Check
- 264 files · ~310,172 words
- Verdict: corpus is large enough that graph structure adds value.

## Summary
- 1945 nodes · 3972 edges · 164 communities (105 shown, 17 thin omitted)
- Extraction: 95% EXTRACTED · 5% INFERRED · 0% AMBIGUOUS · INFERRED: 212 edges (avg confidence: 0.83)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `7d9024ae`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- net/http.Request
- Phase 26 Bulk Edit and Remove Research
- time.Time
- Watchlist
- coverage-report/main.go
- parse.go
- github.com/danielrpof/drop-tracker/internal/db/sqlc.Event
- Phase 24: Artist Tags & Notes
- BulkActionBar.tsx
- Do
- format.ts
- Phase 25 Research
- In-process poll-run ring buffer (pollruns.Store)
- useBulkSelection.ts
- context.Context
- cn
- time.Duration
- Phase 27 — UI Design Contract
- match.go
- Service
- ArtistNote.tsx
- history.tsx
- system.tsx
- useTagVocabulary.tsx
- Phase 25 UI Design Contract
- SearchResultsColumns.tsx
- api.ts
- Poller
- Testing Patterns
- EventCard.tsx
- ManageTagsDialog
- Entry
- Phase 24 Artist Tags & Notes
- TagChips.tsx
- artist_tags
- build-scan job (image build, provenance check, tz boot check, Trivy image scan)
- CONCERNS.md (codebase concerns)
- ManageTagsDialog.tsx
- alert-dialog.tsx
- Server
- Outbox
- detector.go
- migration-check/main.go
- httpserver/search.go
- internal/ package layout
- v1.0 Milestone Audit (Phases 1-5 scope)
- ROADMAP.md
- .DetectMusicBrainz
- REQUIREMENTS.md (v1.6 Watchlist Organization)
- Phase 27: Paste-a-List Bulk Add - Context
- INTEGRATIONS.md (external integrations)
- watchlistView.ts
- RecordingRelease
- Accumulated decision log
- Go 1.26 backend
- run
- watchlist/bulk.go
- tags.go
- Recording
- NewWithWriter
- Release
- Tag link
- httpserver/bulk.go
- Long-lived Terraform environment seed
- Backfill
- SourceHistoryTable.tsx
- Alerter
- Digest slot
- RowQuerier
- serverConfig
- toSettingsResponse
- ReleaseGroup
- RefSet
- pnpm-workspace.yaml
- Upcoming release
- Comment Discipline Rule
- Query Knowledge Graph First Convention
- GitHub Issues tracker conventions (gh CLI)
- healthResponse
- 000008_notification_settings.up.sql
- RawStatement
- MILESTONES.md (shipped milestone log)
- Option A: Multi-channel Notification Sinks
- docker-compose.yml (postgres:16 + app)
- github.com/danielrpof/drop-tracker
- Feature/Module Ideas Post-v1.3 (Options A-E)
- Option C: Operator Status Panel + /ready
- Option E: Watchlist Organization
- Phase 25 External API Coverage Declaration
- In-process poll-run ring buffer (ADR-0001)
- Design Grilling Before Planning
- Don't Roadmap Phases Gated on Uncontrolled Infra
- events/service.go
- WatchlistToolbar.tsx
- smoke.js
- Parse
- watchlist.tsx
- RunMigrations
- parseWatchlistParams
- lex.go
- Terraform bootstrap
- utils.ts
- musicbrainz/client.go
- WatchlistToolbarProps
- 001-paste-confidence-tiers/main.go
- ADR 0001: In-process ring buffer for poll-run history
- Sketch 001: Review Screen
- Spike 001: Paste confidence tiers (G-27-3)
- cancelReadCloser
- NewPool
- SEED-261118-1bb: Paste-a-list bulk add (deferred Phase 27)
- analyze.py
- SearchBox.tsx
- Split event-ack from digest completion
- A joint release is one event linked to every watched artist
- N-1 rollback invariant
- Sketch 002: Dialog Flow
- tags.ts
- Notifier.notifying shared CAS sender lock
- Sketch Manifest
- Spike Manifest
- DigestSettings

## God Nodes (most connected - your core abstractions)
1. `cn()` - 115 edges
2. `run()` - 45 edges
3. `Watchlist()` - 36 edges
4. `Phase 26 Bulk Edit and Remove Research` - 30 edges
5. `Phase 26 UI Design Contract` - 28 edges
6. `WatchlistEntry` - 26 edges
7. `Phase 25 UI Design Contract` - 26 edges
8. `writeError()` - 24 edges
9. `Phase 24: Artist Tags & Notes` - 24 edges
10. `Testing Patterns` - 21 edges

## Surprising Connections (you probably didn't know these)
- `Comment Discipline Rule` --semantically_similar_to--> `Coding Conventions`  [INFERRED] [semantically similar]
  .claude/CLAUDE.md → .planning/codebase/CONVENTIONS.md
- `pre-commit config (gitleaks, golangci-lint --fix, prettier --write)` --semantically_similar_to--> `gitleaks job`  [EXTRACTED] [semantically similar]
  .pre-commit-config.yaml → .github/workflows/full-pipeline.yml
- `Row` --references--> `Artist`  [EXTRACTED]
  .planning/spikes/001-paste-confidence-tiers/main.go → internal/musicbrainz/search.go
- `main()` --calls--> `NewClient()`  [EXTRACTED]
  .planning/spikes/001-paste-confidence-tiers/main.go → internal/musicbrainz/client.go
- `scanFile()` --calls--> `Parse()`  [EXTRACTED]
  cmd/migration-check/main.go → internal/sqlscan/parse.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Bulk tag add cap-safety mechanism** — docs_adr_0004_per_artist_tag_cap_trigger_cap_trigger, docs_adr_0004_per_artist_tag_cap_trigger_bulk_prelock, planning_phases_26_bulk_edit_remove_26_context_apply_where_fits [EXTRACTED 0.95]
- **Digest scheduling vocabulary** — context_digest_slot, context_slot_record, context_grace_window, context_digest_window, context_watermark [EXTRACTED 0.95]
- **Tag data model** — context_tag, context_tag_vocabulary, context_tag_link, context_carrier, context_merge [EXTRACTED 0.95]
- **Bulk selection and action UI** — planning_phases_26_bulk_edit_remove_26_ui_spec_derived_selection_effective_selection, planning_phases_26_bulk_edit_remove_26_ui_spec_select_all_visible_tri_state, planning_phases_26_bulk_edit_remove_26_ui_spec_sticky_bulk_action_bar, planning_phases_26_bulk_edit_remove_26_ui_spec_success_focus_order_and_fallback_chain [EXTRACTED 1.00]
- **Bulk tag add safe-insert flow** — planning_phases_26_bulk_edit_remove_26_research_bulk_tag_add_apply_where_it_fits_d_01, planning_phases_26_bulk_edit_remove_26_research_ordered_pre_lock_then_guarded_insert, planning_phases_26_bulk_edit_remove_26_research_adr_0004_tag_cap_trigger, planning_phases_26_bulk_edit_remove_26_research_tag_orphan_on_all_capped_create [EXTRACTED 1.00]
- **Release-path gate jobs feeding build-scan then release** — github_workflows_full_pipeline_lint, github_workflows_full_pipeline_test, github_workflows_full_pipeline_gitleaks, github_workflows_full_pipeline_trivy_fs, github_workflows_full_pipeline_frontend_test, github_workflows_full_pipeline_migration_check, github_workflows_full_pipeline_n1_boot, github_workflows_full_pipeline_build_scan, github_workflows_full_pipeline_release [EXTRACTED 1.00]
- **Phase 28 safety work: inert seam, escaping, fixture preconditions** — planning_roadmap_tagsreader, planning_roadmap_escapemd, planning_roadmap_chunkfixture, planning_roadmap_phase28 [EXTRACTED 1.00]
- **N-1 rollback safety enforcement** — internal_db_migrations_readme_n1_invariant, internal_db_migrations_readme_n1_boot_job, internal_db_migrations_readme_ahead_of_source_test, internal_db_migrations_readme_migration_check, internal_db_migrations_readme_expand_backfill_contract [EXTRACTED 1.00]
- **Single-instance in-process coordination decisions** — docs_adr_0001_in_process_ring_buffer_for_poll_run_history_ring_buffer, docs_adr_0002_one_outbox_one_sender_lock_notifier_notifying_lock, docs_adr_0001_in_process_ring_buffer_for_poll_run_history_single_instance_constraint, docs_adr_0002_one_outbox_one_sender_lock_postgres_advisory_lock [EXTRACTED 1.00]
- **v1.6 tags-first dependency chain (Phases 24-26)** — planning_roadmap_phase24, planning_roadmap_phase25, planning_roadmap_phase26, planning_roadmap_phase27, planning_roadmap_phase28 [EXTRACTED 1.00]
- **Watchlist filter toolbar composition** — planning_phases_25_find_filter_watchlist_and_history_25_ui_spec_name_filter, planning_phases_25_find_filter_watchlist_and_history_25_ui_spec_sort_select_six_options, planning_phases_25_find_filter_watchlist_and_history_25_ui_spec_tag_filter_any_of_combobox, planning_phases_25_find_filter_watchlist_and_history_25_ui_spec_preference_toggles_filter, planning_phases_25_find_filter_watchlist_and_history_25_ui_spec_clear_filters [EXTRACTED 1.00]
- **Local hooks mirroring CI gates** — pre_commit_config, golangci, claude_claude_definition_of_done, github_workflows_full_pipeline [INFERRED 0.85]
- **Watchlist find/filter composition (search, sort, tags, toggles)** — planning_phases_25_find_filter_watchlist_and_history_25_research_pattern_selectvisible [INFERRED 0.85]
- **Manage tags rename/merge/delete UI flow** — planning_phases_24_artist_tags_notes_24_ui_spec_managetagsdialog, planning_phases_24_artist_tags_notes_24_ui_spec_confirmdialog, planning_phases_24_artist_tags_notes_24_context_d_09_rename_merge_confirm, planning_phases_24_artist_tags_notes_24_context_d_16_reusable_alert_dialog, planning_phases_24_artist_tags_notes_24_context_d_22_vocabulary_api, planning_phases_24_artist_tags_notes_24_ui_spec_focus_management_r5 [INFERRED 0.85]
- **Per-artist 10-tag cap enforcement** — planning_phases_24_artist_tags_notes_24_context_d_18_cap_trigger, planning_phases_24_artist_tags_notes_24_context_d_19_merge_never_inserts, planning_phases_24_artist_tags_notes_24_context_adr_0004_cap_trigger, planning_phases_24_artist_tags_notes_24_research_before_insert_trigger_before_on_conflict, planning_phases_24_artist_tags_notes_24_research_for_no_key_update_lock [INFERRED 0.85]
- **Poll-run history to /status to SPA flow** — docs_adr_0001_in_process_ring_buffer_for_poll_run_history_runrecorder_seam, docs_adr_0001_in_process_ring_buffer_for_poll_run_history_ring_buffer, docs_api_status_contract_pollruns_snapshot, docs_api_status_contract_handlestatus, docs_api_status_contract_spa_api_client [INFERRED 0.85]
- **Tag integrity: normalization, unique index, cap trigger** — planning_roadmap_tagidentity, planning_roadmap_migration10, planning_roadmap_captrigger, planning_roadmap_migration1112 [INFERRED 0.85]

## Communities (164 total, 17 thin omitted)

### Community 0 - "net/http.Request"
Cohesion: 0.07
Nodes (44): Token, net/http.Request, net/http.ResponseWriter, sync.Once, time.Ticker, addWatchlistRequest, domainError, errorResponse (+36 more)

### Community 1 - "Phase 26 Bulk Edit and Remove Research"
Cohesion: 0.06
Nodes (66): ADR 0004 tag cap trigger, Bulk remove-tag by tag id (D-22), Bulk tag add apply-where-it-fits (D-01), ConfirmDialog close-order pitfall, Deadlock-free lock ordering, Derived selection (D-11), Grill amendments Q1-Q10, Id count and body bounds (+58 more)

### Community 2 - "time.Time"
Cohesion: 0.07
Nodes (39): globalCounter, ipLimiter, loginRequest, loginThrottle, Cadence, github.com/danielrpof/drop-tracker/internal/db/sqlc.NotificationSetting, sync.Mutex, time.Location (+31 more)

### Community 3 - "Watchlist"
Cohesion: 0.16
Nodes (19): addWatchlist(), removeWatchlist(), formatArtistCount(), Watchlist(), addTag(), announce(), clearFilters(), clearSticky() (+11 more)

### Community 4 - "coverage-report/main.go"
Cohesion: 0.14
Nodes (29): appendFile(), backendTotalPct(), formatDelta(), frontendLinesPct(), main(), parseBlockLine(), readBackend(), readFrontend() (+21 more)

### Community 5 - "parse.go"
Cohesion: 0.09
Nodes (14): classifyAction(), Action, AlterTable, SchemaColumns(), AddCheck, AddColumn, AlterColumnType, CreateTable (+6 more)

### Community 6 - "github.com/danielrpof/drop-tracker/internal/db/sqlc.Event"
Cohesion: 0.10
Nodes (45): allowedMentions, retry429Body, webhookPayload, github.com/danielrpof/drop-tracker/internal/db/sqlc.Event, golang.org/x/text/collate.Collator, Client, Embed, EmbedField (+37 more)

### Community 7 - "Phase 24: Artist Tags & Notes"
Cohesion: 0.06
Nodes (48): Phase 24 Context: Artist Tags & Notes, ADR 0004: Per-artist tag cap trigger, D-03: Optimistic chip add/remove with rollback, D-05: Note clamped to 2 lines with more expander, D-06: Note edited in place with Save/Cancel and counter, D-07: Manage tags dialog from Watchlist header, D-09: Inline rename; collision opens merge confirmation, D-10: Notes on watchlist row, tags on artists.id (+40 more)

### Community 8 - "BulkActionBar.tsx"
Cohesion: 0.12
Nodes (22): ComboboxChip(), ComboboxChips(), ComboboxChipsInput(), ComboboxClear(), ComboboxContent(), ComboboxEmpty(), ComboboxGroup(), ComboboxInput() (+14 more)

### Community 9 - "Do"
Cohesion: 0.29
Nodes (14): golang.org/x/time/rate.Limiter, net/http.Client, net/http.Response, Client, NewClient(), attempt(), DefaultPolicy(), Do() (+6 more)

### Community 10 - "format.ts"
Cohesion: 0.21
Nodes (17): SourceHistoryTable(), findCleanRun(), SourcePanel(), SourcePanelProps, StatusSource, clockFormatter, formatAbsoluteTime(), formatDuration() (+9 more)

### Community 11 - "Phase 25 Research"
Cohesion: 0.06
Nodes (38): Bulk outcome, Bulk selection, Effective selection, Filter, Search, ADR 0004: per-artist tag cap trigger, Ordered pre-lock for bulk attach, Locking skip-existing tag cap trigger (artist_tags) (+30 more)

### Community 12 - "In-process poll-run ring buffer (pollruns.Store)"
Cohesion: 0.22
Nodes (10): In-process poll-run ring buffer (pollruns.Store), poller.RunRecorder seam, httpserver.StatusStore seam, handleStatus (internal/httpserver/status.go), gate.Authenticate passphrase gate (X-Instance-Gated), pollruns.Snapshot(), /status run object, SPA API client (web/app/lib/api.ts) (+2 more)

### Community 13 - "useBulkSelection.ts"
Cohesion: 0.05
Nodes (76): Popover(), PopoverContent(), PopoverDescription(), PopoverHeader(), PopoverTitle(), PopoverTrigger(), ArtistNoteProps, BulkActionBarProps (+68 more)

### Community 14 - "context.Context"
Cohesion: 0.14
Nodes (23): context.Context, github.com/danielrpof/drop-tracker/internal/db/sqlc.Querier, log/slog.Logger, ackDigestBatch(), ackEventsOnly(), Notifier, Notifier, listUnnotified() (+15 more)

### Community 15 - "cn"
Cohesion: 0.10
Nodes (33): AboutInstanceProps, Cadence, CADENCE_LABELS, SaveStatus, Avatar(), AvatarBadge(), AvatarFallback(), AvatarGroup() (+25 more)

### Community 16 - "time.Duration"
Cohesion: 0.22
Nodes (17): retryConfig, RetryOption, github.com/golang-migrate/migrate/v4/source.Driver, time.Duration, backoffDelay(), ExpectedSchemaVersion(), maxSourceVersion(), newRetryConfig() (+9 more)

### Community 17 - "Phase 27 — UI Design Contract"
Cohesion: 0.05
Nodes (42): Badge map (D-14: icon + text, never color alone), Checker Sign-Off, Closing and discard (D-12), Color, Component Inventory, Contrast pairs to verify, Copy failed names, Copywriting Contract (+34 more)

### Community 18 - "match.go"
Cohesion: 0.07
Nodes (36): Artist, AlbumLister, ArtistDetailLookup, ArtistFetcher, ArtistSearcher, Matcher, Option, ReleaseGroupLister (+28 more)

### Community 19 - "Service"
Cohesion: 0.11
Nodes (17): github.com/danielrpof/drop-tracker/internal/db/sqlc.DBTX, github.com/danielrpof/drop-tracker/internal/db/sqlc.Queries, tagCollisionResponse, BulkSkip, Service, goneIDs(), NormalizeName(), Service (+9 more)

### Community 20 - "ArtistNote.tsx"
Cohesion: 0.13
Nodes (20): Textarea(), ArtistNote(), handleChange(), handleSave(), openEditor(), FocusRequest, saveErrorMessage(), itemLabel() (+12 more)

### Community 21 - "history.tsx"
Cohesion: 0.13
Nodes (23): EventCardProps, Combobox(), commitSelection(), handleTriggerKeyDown(), openAt(), ComboboxOption, ComboboxProps, EVENT_TYPE_OPTIONS (+15 more)

### Community 22 - "system.tsx"
Cohesion: 0.14
Nodes (18): EmptyState(), EmptyStateProps, AboutInstance(), DigestSettingsProps, Alert(), AlertAction(), AlertDescription(), AlertTitle() (+10 more)

### Community 23 - "useTagVocabulary.tsx"
Cohesion: 0.29
Nodes (11): apiFetch(), deleteTag(), listTags(), mergeTag(), renameTag(), applyChange(), sortTags(), TagChange (+3 more)

### Community 24 - "Phase 25 UI Design Contract"
Cohesion: 0.15
Nodes (26): 24px dense target exception, Accent and case folding match, Clear filters, Click-to-filter tag chips, Client-side filtering over single payload, Combobox hardening max-h-72, ComboboxChip vendored edit, Dark-only design system base-maia (+18 more)

### Community 25 - "SearchResultsColumns.tsx"
Cohesion: 0.17
Nodes (15): DEEZER_ADD_HINT, SearchResultRow(), SearchResultRowProps, SearchResultsColumns(), SearchResultsColumnsProps, SOURCE_LABELS, SourceColumn(), SourceColumnProps (+7 more)

### Community 26 - "api.ts"
Cohesion: 0.10
Nodes (14): PassphraseScreen(), handleSubmit(), Toaster(), ApiError, BulkSkip, createSession(), deleteSession(), EventsPage (+6 more)

### Community 27 - "Poller"
Cohesion: 0.18
Nodes (16): cron.Cron, sync/atomic.Bool, New(), runOneArtist(), WithDeezerWorkers(), WithMusicBrainzWorkers(), WithRunRecorder(), AlbumSource (+8 more)

### Community 28 - "Testing Patterns"
Cohesion: 0.14
Nodes (22): Co-located _test package convention, Concurrent testing with WaitGroup, Error sanitization test, Frontend test framework absent, Func-field stubs, Go stdlib testing runner, httptest.Server API mocking, Inline string-constant fixtures (+14 more)

### Community 29 - "EventCard.tsx"
Cohesion: 0.24
Nodes (7): EVENT_BADGE, EventCard(), GuestFeatureBody(), guestFeatureHref(), UNKNOWN_EVENT_BADGE, watchlistNote(), formatDetectedDate()

### Community 30 - "ManageTagsDialog"
Cohesion: 0.13
Nodes (14): BulkActionBar(), commitAddTag(), commitRemoveTag(), exitInline(), openAddTag(), ManageTagsDialog(), handleConfirmDelete(), handleConfirmMerge() (+6 more)

### Community 31 - "Entry"
Cohesion: 0.21
Nodes (14): github.com/danielrpof/drop-tracker/internal/db/sqlc.ListWatchlistRow, entryFromRow(), Entry, Service, NewService(), NormalizeNote(), normalizeSet(), WithArtistArt() (+6 more)

### Community 32 - "Phase 24 Artist Tags & Notes"
Cohesion: 0.14
Nodes (20): Notes requirement NOTE-01, Bulk endpoints (delete, tags add/remove, preferences), Per-artist 10-tag cap trigger, Chunk fixture precondition todo, Deviation from research: vertical Phase 24 slice, latest_release_date lateral join, Migrations 000011/000012 tag cap trigger fixes, Confirm-step timeout trap (matchTimeout 8s) (+12 more)

### Community 33 - "TagChips.tsx"
Cohesion: 0.15
Nodes (17): Badge(), badgeVariants, CollisionTarget, FocusRequest, nextPendingId(), PendingTag, TagActions, TagChips() (+9 more)

### Community 34 - "artist_tags"
Cohesion: 0.11
Nodes (14): artists, watchlist, events, artist_tags, artist_tags_cap_trigger, check_artist_tags_max_per_artist(), check_artist_tags_max_per_artist, tags (+6 more)

### Community 35 - "build-scan job (image build, provenance check, tz boot check, Trivy image scan)"
Cohesion: 0.15
Nodes (17): Definition of Done (local CI gates), No AI Attribution in Commits/PRs, Recommended Tech Stack (chi, sqlc, pgx, golang-migrate, robfig/cron, caarlos0/env, slog, httplog), Full Pipeline GitHub Actions Workflow, build-scan job (image build, provenance check, tz boot check, Trivy image scan), coverage-comment job (report-only sticky PR comment), frontend-test job (prettier --check + Vitest), gitleaks job (+9 more)

### Community 36 - "CONCERNS.md (codebase concerns)"
Cohesion: 0.13
Nodes (18): docker-compose vs .env.example port drift, CONCERNS.md (codebase concerns), DSN password redaction, decodeJSONBody helper fragility, Migration ordering and idempotency, Non-root container user UID 10001, Notifier DB timeout bounds (fixed in 479c781), Poll cycle hangs without upstream timeouts (+10 more)

### Community 37 - "ManageTagsDialog.tsx"
Cohesion: 0.15
Nodes (13): Button(), buttonVariants, Dialog(), DialogContent(), DialogDescription(), DialogFooter(), DialogHeader(), DialogOverlay() (+5 more)

### Community 38 - "alert-dialog.tsx"
Cohesion: 0.18
Nodes (12): ConfirmDialog(), ConfirmDialogProps, AlertDialog(), AlertDialogAction(), AlertDialogCancel(), AlertDialogContent(), AlertDialogDescription(), AlertDialogFooter() (+4 more)

### Community 39 - "Server"
Cohesion: 0.23
Nodes (12): chi.Router, net/http.Handler, Pinger, SearchSource, Store, echoRequestID(), Server, New() (+4 more)

### Community 40 - "Outbox"
Cohesion: 0.13
Nodes (15): Digest, Digest mode, Digest window, Flush, Outbox, Pending event, Detection engine (internal/detection), Idempotent event recording (ON CONFLICT DO NOTHING) (+7 more)

### Community 41 - "detector.go"
Cohesion: 0.21
Nodes (10): notifyGate, Option, RecordingSource, ReleaseDetailSource, github.com/danielrpof/drop-tracker/internal/db/sqlc.InsertEventParams, github.com/jackc/pgx/v5/pgtype.Timestamptz, Detector, New() (+2 more)

### Community 42 - "migration-check/main.go"
Cohesion: 0.17
Nodes (23): appendGithubOutput(), buildPrevReleaseRefs(), buildReport(), crossReferenceFinding(), diffRange(), filterMigrationUpFiles(), main(), newFinding() (+15 more)

### Community 43 - "httpserver/search.go"
Cohesion: 0.22
Nodes (10): deezerSource, musicBrainzSource, SearchArtist, searchResponse, sourceResult, ArtistSearcher, NewDeezerSource(), NewMusicBrainzSource() (+2 more)

### Community 44 - "internal/ package layout"
Cohesion: 0.16
Nodes (15): Poller CAS guard release fragility, Where to add new code guide, cmd/server entry point, STRUCTURE.md (directory layout), internal/ package layout, internal/db/migrations (immutable once committed), Naming conventions, Narrow interface pattern (+7 more)

### Community 45 - "v1.0 Milestone Audit (Phases 1-5 scope)"
Cohesion: 0.20
Nodes (15): Discord embed formatting constraints, internal/notifier and discord packages, Markdown escaping for real-time embeds (NTFY-07), Phase 1 debt: SIGTERM and race human verification, Phase 2 debt: review warnings WR-01..05, Phase 3 debt: Lucene injection, Deezer pagination, MusicBrainz unreachable, Phase 4 debt: unmute backlog flood, blank external id guard, Phase 5 debt: live Discord rendering and embed budget checks (+7 more)

### Community 46 - "ROADMAP.md"
Cohesion: 0.14
Nodes (14): Project overview: built outward from the data layer, Phase 17 Automated VPS Deploy (deferred), Backlog Phase 999.1 Terraform + Azure ephemeral deploy, Milestone v1.0 MVP (Phases 1-7), Milestone v1.1 Hardening & Scale Readiness (Phases 8-11.1), Milestone v1.2 Cleanup & Display Fixes (Phases 12-13), Milestone v1.3 Continuous Deployment (Phases 14-17, partial), Milestone v1.4 Operator Observability (Phases 18, 18.1, 19) (+6 more)

### Community 47 - ".DetectMusicBrainz"
Cohesion: 0.19
Nodes (15): Detector, newNotifyGate(), nullableString(), deluxeDetectionEnabled(), eventTypeMuted(), releaseTypeAllowed(), coverArtURLForReleaseGroup(), displayArtistName() (+7 more)

### Community 48 - "REQUIREMENTS.md (v1.6 Watchlist Organization)"
Cohesion: 0.23
Nodes (14): Bulk Edit requirements BULK-01..05, Client-side sort/filter decision, REQUIREMENTS.md (v1.6 Watchlist Organization), Future Requirements (deferred), History tag filter HIST-02, Bulk Add requirements IMPT-01..05, Notification requirements NTFY-05..07, Out of Scope decisions (+6 more)

### Community 49 - "Phase 27: Paste-a-List Bulk Add - Context"
Cohesion: 0.10
Nodes (19): Accepted risks (grilling), Art & Deezer link at confirm, Canonical References, Claude's Discretion, Confidence rules, Deferred Ideas, Established Patterns, Existing Code Insights (+11 more)

### Community 50 - "INTEGRATIONS.md (external integrations)"
Cohesion: 0.17
Nodes (13): MusicBrainz TLS handshake failure (environmental), GitHub Actions CI/CD pipeline, INTEGRATIONS.md (external integrations), Deezer API integration, Three-stage Dockerfile image, MusicBrainz API integration, No user authentication, Logging and observability (+5 more)

### Community 51 - "watchlistView.ts"
Cohesion: 0.17
Nodes (17): byId(), Comparator, compareForSort(), DEFAULT_RELEASE_TYPES, DEFAULT_SORT, EMPTY_IDS, FOLD, foldName() (+9 more)

### Community 52 - "RecordingRelease"
Cohesion: 0.47
Nodes (4): Client, RecordingRelease, recordingLookupResponse, RecordingReleaseGroup

### Community 53 - "Accumulated decision log"
Cohesion: 0.21
Nodes (12): Event history disk growth, -race testing broken on Windows dev machine, Frontend XSS via untrusted data, Phase 15 coverage-report tool and PR comment, Accumulated decision log, v1.5 digest notifications design, Grilling sessions override earlier decisions, Phase 18.1 poll-cycle instrumentation (+4 more)

### Community 54 - "Go 1.26 backend"
Cohesion: 0.21
Nodes (12): Environment configuration variables, go-chi/chi v5 router, caarlos0/env v11 config, STACK.md (technology stack), React 19 + React Router 7 + Vite + Tailwind 4 SPA, Go 1.26 backend, golang-migrate v4, pgx/v5 and sqlc codegen (+4 more)

### Community 55 - "run"
Cohesion: 0.32
Nodes (5): logInstanceGateStatus(), main(), run(), IsWeakPassphrase(), Short()

### Community 56 - "watchlist/bulk.go"
Cohesion: 0.33
Nodes (8): axesOverlap(), Service, missingIDs(), normalizeAxis(), AxisDelta, BulkRemoveResult, BulkUpdateResult, PreferencesDelta

### Community 57 - "tags.go"
Cohesion: 0.29
Nodes (7): attachTagRequest, deleteTagResponse, mergeTagRequest, renameTagRequest, TagStore, Option, WithTags()

### Community 58 - "Recording"
Cohesion: 0.48
Nodes (4): Client, Recording, ArtistCreditEntry, recordingEnvelope

### Community 59 - "NewWithWriter"
Cohesion: 0.39
Nodes (6): log/slog.Level, Config, Load(), New(), NewWithWriter(), parseLevel()

### Community 60 - "Release"
Cohesion: 0.39
Nodes (4): Client, Medium, Release, releaseEnvelope

### Community 61 - "Tag link"
Cohesion: 0.29
Nodes (7): Carrier, Merge (tags), Note, Tag, Tag link, Tag vocabulary, Watched artist

### Community 62 - "httpserver/bulk.go"
Cohesion: 0.16
Nodes (16): bulkAddTagRequest, bulkAddTagResponse, bulkAxisDelta, bulkDeleteRequest, bulkDeleteResponse, bulkOutcomeResponse, bulkPreferencesRequest, bulkRemoveTagRequest (+8 more)

### Community 63 - "Long-lived Terraform environment seed"
Cohesion: 0.52
Nodes (7): Always-on B1ms Flexible Server cost, Drift detection via scheduled plan, Long-lived Terraform environment seed, Provider and version upgrades, Seed: Promote Ephemeral Terraform Env, Separate prod-like workspace, State-recovery drill

### Community 64 - "Backfill"
Cohesion: 0.26
Nodes (7): Stats, Store, sync/atomic.Int32, ActivityGate, NewActivityGate(), Backfill(), waitForActivityGate()

### Community 65 - "SourceHistoryTable.tsx"
Cohesion: 0.21
Nodes (14): classifyOutcome(), OutcomeBadge(), OutcomeTier, titleCase(), captionText(), SourceHistoryTableProps, Table(), TableBody() (+6 more)

### Community 66 - "Alerter"
Cohesion: 0.32
Nodes (5): discordAlerter, noopAlerter, Alerter, NoOpAlerter(), SelectAlerter()

### Community 67 - "Digest slot"
Cohesion: 0.33
Nodes (6): Cadence, Digest slot, Grace window, Slot record, Watermark, Calendar-based slot math over duration math

### Community 68 - "RowQuerier"
Cohesion: 0.60
Nodes (4): RowQuerier, SchemaVersionReader, NewSchemaVersionReader(), SchemaVersion()

### Community 69 - "serverConfig"
Cohesion: 0.22
Nodes (10): Option, readyResponse, SchemaVersioner, serverConfig, StatusDeps, StatusStore, WatchlistCounter, WithAuthGate() (+2 more)

### Community 70 - "toSettingsResponse"
Cohesion: 0.40
Nodes (5): settingsResponse, SettingsStore, updateSettingsRequest, WithSettings(), toSettingsResponse()

### Community 71 - "ReleaseGroup"
Cohesion: 0.53
Nodes (3): Client, ReleaseGroup, releaseGroupEnvelope

### Community 72 - "RefSet"
Cohesion: 0.28
Nodes (12): classifyBareColumn(), expandStar(), extractBlockReferences(), extractParams(), findFromJoinTables(), RefSet, nextToken(), QueryColumnRefs() (+4 more)

### Community 73 - "pnpm-workspace.yaml"
Cohesion: 0.70
Nodes (4): allowBuilds esbuild and msw, pnpm workspace config, Transitive CVE overrides, Trivy fs HIGH CVE findings

### Community 74 - "Upcoming release"
Cohesion: 0.67
Nodes (4): Latest release, Upcoming release, Option D: Upcoming Releases Calendar, latest_release_date ignores retention (G1)

### Community 128 - "events/service.go"
Cohesion: 0.23
Nodes (12): Cursor, cursorWireForm, ListParams, Page, Service, github.com/danielrpof/drop-tracker/internal/db/sqlc.ListEventsRow, eventsResponse, DecodeCursor() (+4 more)

### Community 129 - "WatchlistToolbar.tsx"
Cohesion: 0.22
Nodes (10): InputGroup(), InputGroupAddon(), inputGroupAddonVariants, InputGroupButton(), inputGroupButtonVariants, InputGroupInput(), InputGroupText(), InputGroupTextarea() (+2 more)

### Community 130 - "smoke.js"
Cohesion: 0.32
Nodes (12): get(), JSON_HEADERS, options, params(), parsed(), profiles, reads(), remove() (+4 more)

### Community 131 - "Parse"
Cohesion: 0.35
Nodes (8): NormalizeIdent(), StripIdent(), StripSchemaQualifier(), SplitTopLevelCommas(), createTableColumns(), Parse(), parseAlterAction(), Ref

### Community 132 - "watchlist.tsx"
Cohesion: 0.23
Nodes (10): HistoryFilters(), listWatchlist(), sortTagsByName(), anchorCandidates(), useScrollAnchor(), CLEAR_FILTER_KEYS, reconcileSticky(), SORT_OPTIONS (+2 more)

### Community 133 - "RunMigrations"
Cohesion: 0.33
Nodes (9): main(), run(), github.com/jackc/pgx/v5/pgxpool.Pool, testing.T, RunMigrations(), NewIsolatedTestPool(), NewTestPool(), RequirePostgresDSN() (+1 more)

### Community 134 - "parseWatchlistParams"
Cohesion: 0.20
Nodes (11): rewriteTags(), canonicalWatchlistParams(), carrySticky(), isSortKey(), parseTagIds(), parseWatchlistParams(), filterKeyOf(), applyTagChange() (+3 more)

### Community 135 - "lex.go"
Cohesion: 0.38
Nodes (9): strings.Builder, copyDollarQuoted(), copySingleQuoted(), dollarTagAt(), RawStatement, isBlank(), isValidDollarTag(), SplitStatements() (+1 more)

### Community 136 - "Terraform bootstrap"
Cohesion: 0.22
Nodes (9): Apply, Notes, Terraform bootstrap, migration-check:allow-destructive annotation, Rule 1: backward-incompatible changes break rollback, cmd/migration-check CI guard, Migrations rollback-safety rules, Rule 2: unsafe-forward changes break or lock the deploy (+1 more)

### Community 137 - "utils.ts"
Cohesion: 0.31
Nodes (6): CoverArt(), CoverArtProps, Checkbox(), MODIFIER_KEYS, WatchlistRow(), formatReleaseDate()

### Community 138 - "musicbrainz/client.go"
Cohesion: 0.28
Nodes (6): clampLimit(), escapeLucene(), Artist, Client, artistSearchResponse, ReleaseGroupLister

### Community 139 - "WatchlistToolbarProps"
Cohesion: 0.28
Nodes (3): WatchlistToolbar(), WatchlistToolbarProps, SortKey

### Community 140 - "001-paste-confidence-tiers/main.go"
Cohesion: 0.43
Nodes (7): Exact, Row, base(), esc(), main(), must(), normalize()

### Community 141 - "ADR 0001: In-process ring buffer for poll-run history"
Cohesion: 0.25
Nodes (8): ADR 0001: In-process ring buffer for poll-run history, poll_runs table (rejected option), ADR 0002: One outbox, one sender lock, Postgres advisory lock (rejected option), ADR 0003: Digest ack splits event-ack from completion, CONTEXT.md glossary vocabulary, Domain Docs agent guide, Flag ADR conflicts rule

### Community 142 - "Sketch 001: Review Screen"
Cohesion: 0.25
Nodes (7): Design Question, Deviation from CONTEXT D-16 (confirmed: selected row wins, D-16 amended), How to View, Implementation notes, Sketch 001: Review Screen, Variants, What to Look For

### Community 143 - "Spike 001: Paste confidence tiers (G-27-3)"
Cohesion: 0.25
Nodes (7): Decisions taken (2026-11-18), How to Run, Investigation Trail, Results, Spike 001: Paste confidence tiers (G-27-3), Surprise: 503s at the production rate, What This Validates

### Community 144 - "cancelReadCloser"
Cohesion: 0.24
Nodes (4): context.CancelFunc, io.ReadCloser, cancelReadCloser, waitError

### Community 145 - "NewPool"
Cohesion: 0.52
Nodes (6): github.com/jackc/pgx/v5/pgxpool.Config, dsnSetsMaxConns(), NewPool(), PoolConfig(), poolMaxConnsForWorkers(), redactedTarget()

### Community 146 - "SEED-261118-1bb: Paste-a-list bulk add (deferred Phase 27)"
Cohesion: 0.29
Nodes (6): Breadcrumbs, Notes, Scope Estimate, SEED-261118-1bb: Paste-a-list bulk add (deferred Phase 27), When to Surface, Why This Matters

### Community 147 - "analyze.py"
Cohesion: 0.43
Nodes (6): base(), exacts(), high_pick(), Merge the three runs (first non-error result per line) and score tier rules.…, The exact match a High row would pre-select under each rule., unique_at()

### Community 148 - "SearchBox.tsx"
Cohesion: 0.43
Nodes (6): SearchBox(), handleChange(), runSearch(), SearchBoxProps, searchArtists(), SearchResponse

### Community 149 - "Split event-ack from digest completion"
Cohesion: 0.40
Nodes (6): AckDigestBatch query, AckEventsOnly query, digest_last_slot_at / digest_last_sent_at, AND notified_at IS NULL idempotence predicate, Split event-ack from digest completion, context.WithoutCancel ack bounded by dbOpTimeout

### Community 150 - "A joint release is one event linked to every watched artist"
Cohesion: 0.33
Nodes (5): A joint release is one event linked to every watched artist, Consequences, Considered options, Context, Decision

### Community 151 - "N-1 rollback invariant"
Cohesion: 0.33
Nodes (6): schema_applied / schema_expected version seam, internal/db ahead-of-source no-op test, Expand / backfill / contract pattern (000006, 000007), n1-boot CI job, N-1 rollback invariant, RunMigrations (boot-time embedded migrations)

### Community 152 - "Sketch 002: Dialog Flow"
Cohesion: 0.33
Nodes (5): Design Question, How to View, Sketch 002: Dialog Flow, Variants, What to Look For

### Community 153 - "tags.ts"
Cohesion: 0.40
Nodes (5): buildTagSuggestions(), normalizeTagKey(), SuggestionState, tagCollator, TagSuggestion

### Community 154 - "Notifier.notifying shared CAS sender lock"
Cohesion: 0.40
Nodes (5): Single-instance constraint (no leader election in robfig/cron), CAS-skip on held lock, Digest mode (v1.5), Notification outbox (pending events), Notifier.notifying shared CAS sender lock

### Community 155 - "Sketch Manifest"
Cohesion: 0.40
Nodes (4): Design Direction, Reference Points, Sketch Manifest, Sketches

### Community 156 - "Spike Manifest"
Cohesion: 0.40
Nodes (4): Ideas, paste-a-list-bulk-add, Spike Manifest, Spikes

### Community 157 - "DigestSettings"
Cohesion: 0.60
Nodes (5): DigestSettings(), handleCadenceChange(), handleDigestModeChange(), save(), updateDigestSettings()

## Knowledge Gaps
- **257 isolated node(s):** `vitestSummary`, `github.com/danielrpof/drop-tracker`, `loginRequest`, `notification_settings`, `Client` (+252 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 437 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **17 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NewWithWriter()` connect `NewWithWriter` to `coverage-report/main.go`, `context.Context`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Why does `run()` connect `run` to `events/service.go`, `time.Time`, `RunMigrations`, `Do`, `context.Context`, `time.Duration`, `NewPool`, `match.go`, `Service`, `Poller`, `Entry`, `Server`, `detector.go`, `httpserver/search.go`, `tags.go`, `NewWithWriter`, `httpserver/bulk.go`, `Backfill`, `Alerter`, `RowQuerier`, `serverConfig`, `toSettingsResponse`?**
  _High betweenness centrality (0.029) - this node is a cross-community bridge._
- **Why does `runScan()` connect `migration-check/main.go` to `coverage-report/main.go`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Are the 6 inferred relationships involving `Watchlist()` (e.g. with `addTag()` and `announce()`) actually correct?**
  _`Watchlist()` has 6 INFERRED edges - model-reasoned connections that need verification._
- **What connects `vitestSummary`, `github.com/danielrpof/drop-tracker`, `loginRequest` to the rest of the system?**
  _257 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `net/http.Request` be split into smaller, more focused modules?**
  _Cohesion score 0.07313738892686261 - nodes in this community are weakly interconnected._
- **Should `Phase 26 Bulk Edit and Remove Research` be split into smaller, more focused modules?**
  _Cohesion score 0.05608322026232474 - nodes in this community are weakly interconnected._