---
phase: quick-261228-mby
plan: 01
type: execute
wave: 1
depends_on: []
files_modified:
  - test/load/smoke.js
  - Makefile
  - .github/workflows/full-pipeline.yml
  - README.md
autonomous: true
requirements: [QUICK-261228-mby]

estimate:
  tokens: 45000
  raw_tokens: 45000
  tasks: 3
  confidence: low

must_haves:
  truths:
    - "With the app running locally and the passphrase gate off, `make load-test` (default PROFILE=smoke, default BASE_URL http://localhost:8080) exits 0 and every threshold passes: read p95 http_req_duration < 200ms, http_req_failed < 1%, checks rate == 1.0"
    - "One script, test/load/smoke.js, exercises GET /health, /ready, /watchlist, /events and /status plus a POST /watchlist -> PATCH /watchlist/{id} -> DELETE /watchlist/{id} write flow. Reads and writes carry distinct `kind` tags, the read p95 threshold applies only to reads, and GET /search is never requested"
    - "The script cleans up after itself. Each iteration deletes the entry it created, and setup()/teardown() sweep any leftover watchlist entry whose mbid starts with `k6-`, so the watchlist holds no `k6-` entries after a run"
    - "PROFILE=load selects a ramping-vus scenario. An unset PROFILE selects smoke (constant VUs for about 30s). An unknown PROFILE aborts at init with a clear error"
    - "Every push and pull_request runs a `load-test` job. It boots Postgres and the HEAD server binary with INSTANCE_PASSPHRASE and DISCORD_WEBHOOK_URL unset, runs the smoke profile through SHA-pinned grafana/setup-k6-action and grafana/run-k6-action, fails on any threshold breach, and uploads k6-summary.json plus server.log as an artifact"
    - "The app makes no external network call during the CI run. POST bodies supply image_url, so the add-time art matcher is skipped. POLL_INTERVAL=24h keeps the `@every` cron from firing. The boot-time art backfill sweeps an empty DB, and no webhook means the notifier is a no-op. A CI step fails the job if server.log shows any poll or art-match activity"
    - "Every existing workflow job is byte-identical to base dce4394, and build-scan's needs list is unchanged, so load-test stays off the release path"
    - "README.md has a Load tests section covering the profiles, thresholds, covered endpoints, why the search route is excluded, the gate-off requirement, and how to run locally (native k6 or the grafana/k6 Docker image)"
  artifacts:
    - path: test/load/smoke.js
      provides: "k6 script with smoke + load profiles, tagged thresholds, self-cleaning write flow"
      contains: "ramping-vus"
    - path: Makefile
      provides: "load-test target with PROFILE / BASE_URL / K6 overridable"
      contains: "load-test:"
    - path: .github/workflows/full-pipeline.yml
      provides: "load-test job running the smoke profile on every push/PR"
      contains: "  load-test:"
    - path: README.md
      provides: "Load tests documentation"
      contains: "## Load tests"
  key_links:
    - from: .github/workflows/full-pipeline.yml
      to: test/load/smoke.js
      via: "grafana/run-k6-action `path: test/load/smoke.js` with `-e PROFILE=smoke -e BASE_URL=http://localhost:8080 --summary-export=k6-summary.json`"
    - from: Makefile
      to: test/load/smoke.js
      via: "load-test recipe pipes the script to `$(K6) run ... -` on stdin, so K6 can be a native binary or `docker run --rm -i grafana/k6:2.4.0`"
    - from: test/load/smoke.js
      to: internal/httpserver/watchlist.go
      via: "POST body keys mbid/name/image_url and PATCH key release_types must match addWatchlistRequest / updateWatchlistRequest exactly (decodeJSONBody uses DisallowUnknownFields)"
---

<objective>
Add k6 load and smoke tests for drop-tracker's HTTP API: one script with two profiles, a `make load-test` target for local runs, a `load-test` CI job that runs the smoke profile on every push and PR and uploads the summary, and a README section.

Purpose: a portfolio-grade performance gate. Reads must hold p95 < 200ms, there must be no failed requests, and every check must pass, all against the real binary and a real Postgres. The CI run must make no external network call.
Output: test/load/smoke.js, a Makefile `load-test` target, a `load-test` job in .github/workflows/full-pipeline.yml, and a README "Load tests" section.

Scope is locked by the user (see planning context). The gate is OFF in CI by user decision, so the script does no session or CSRF handling.
</objective>

<execution_context>
@~/.claude/gsd-core/workflows/execute-plan.md
@~/.claude/gsd-core/templates/summary.md
</execution_context>

<context>
@.planning/STATE.md
@.claude/CLAUDE.md
@internal/httpserver/server.go
@internal/httpserver/watchlist.go
@.github/workflows/full-pipeline.yml
@Makefile
@README.md

## Interface facts (verified at dce4394; do not re-derive)

- Routes, gate off: when INSTANCE_PASSPHRASE is empty, `registerDataRoutes` mounts flat on the root router with no auth and no CSRF header requirement (internal/httpserver/server.go). /health and /ready are always ungated.
- POST /watchlist: JSON body with keys `mbid` (required, at most 36 runes, a TEXT column, so any string works), `name` (required), and optional `deezer_id`, `disambiguation`, `image_url`, `release_types`, `muted_event_types`, `note`. `decodeJSONBody` uses DisallowUnknownFields, so any extra key returns 400. It returns 201 with the Entry JSON, whose numeric `id` field is the watchlist id. It returns 409 if that mbid is already on the watchlist.
- Supplying `image_url` skips the add-time artist-art matcher (internal/watchlist/service.go, `s.matcher != nil && p.ImageURL == nil`), so the add makes no Deezer or MusicBrainz call. This mirrors the n1-boot write probe (`"image_url":"https://example.invalid/x.png"`).
- PATCH /watchlist/{id}: body accepts only `release_types` and/or `muted_event_types` (string arrays). It returns 200 with the updated Entry. Allowed release_types are album, single, ep and deluxe. Order is normalized server-side, so check membership, not order.
- DELETE /watchlist/{id}: 204 with no body, 404 if the id is unknown.
- GET /watchlist: 200 with a bare JSON array of Entry, each carrying `id`, `mbid`, `name` and so on. GET /events: 200 with the object `{events: [...], next_cursor, has_older_events}`. GET /status: 200 JSON (wired by cmd/server). GET /ready: 200 once the schema is at the expected version. cmd/server runs migrations at boot, so no separate migrate step is needed.
- No external calls: the poller registers `@every <POLL_INTERVAL>` (default 15m) and has no immediate first cycle (internal/poller/poller.go). An empty DISCORD_WEBHOOK_URL means notifier.NoOp, and the digest scheduler stays inert. artistart.Backfill runs once at boot over watchlisted artists with a NULL image, which is none on an empty DB. Poll log markers: `poll cycle complete`, `poll result`. Art log markers: `artist art match failed`, `artist art backfill: match failed`.
- Build: `make build` runs `go build -o ./bin/server ./cmd/server`. The SPA is committed under internal/webassets/build/client, so no Node step is needed. `make db-up` runs `docker compose up -d --wait postgres` on host 5432 with DSN `postgres://drop_tracker:drop_tracker@localhost:5432/drop_tracker?sslmode=disable`, the Makefile's TEST_DATABASE_URL. The CI `test` job already uses this.
- k6 (verified locally with `grafana/k6:2.4.0`): `k6 run` and `k6 inspect` both accept the script on stdin as `-`. `--summary-export <file>` and `--no-usage-report` exist in 2.4.0. `k6 inspect` does NOT read system env by default, so pass `-e PROFILE=load` explicitly.
- Actions (verified with `gh api repos/<repo>/commits/<tag> --jq .sha` on 2026-12-28): `grafana/setup-k6-action@c47136d33d365efbeb9ae7266908b5dcf98cdece # v1.3.0` (input `k6-version`, e.g. '2.4.0'); `grafana/run-k6-action@54385d2a25c222a08b4a3aec6b653b8fb370a1ed # v1.6.0` (inputs `path`, `flags`, `disable-analytics`, `cloud-comment-on-pr`; node24). Both are the latest releases of the current v1 major. The repo convention pins every action by full SHA plus a version comment, so follow that.
</context>

<tasks>

<task type="tracer">
  <name>Task 1 (tracer): k6 script + make load-test, proven end-to-end against a locally running app</name>
  <files>test/load/smoke.js, Makefile</files>
  <precondition>Docker Desktop is running and host port 5432 is free (`docker ps` shows nothing else publishing 5432; the unrelated dossier-db container uses 5433).</precondition>
  <action>
Create test/load/smoke.js as a self-contained k6 script. Import only built-in k6 modules: `k6/http`, `k6` (check, group, sleep) and `k6/execution` (for test.abort). Do not use remote module imports from any CDN, because CI forbids external calls, and keep the file free of any other network dependency.

Configuration:
- BASE_URL comes from `__ENV.BASE_URL`, defaulting to `http://localhost:8080`.
- PROFILE comes from `__ENV.PROFILE`, defaulting to `smoke`.
- Define a profiles map. `smoke` uses executor `constant-vus` with 3 vus for 30s. `load` uses executor `ramping-vus` with startVUs 0, stages 30s->10, 1m->25, 30s->0, and gracefulRampDown 10s.
- An unknown PROFILE throws an Error at init that names the valid profiles.
- Export `options` with `scenarios: { [PROFILE]: profiles[PROFILE] }` and these thresholds: `'http_req_duration{kind:read}': ['p(95)<200']`, `http_req_failed: ['rate<0.01']`, `checks: ['rate==1.0']`.

Requests:
- Tag every request through params `tags`. Use `kind` = `read`, `write` or `cleanup`. Give parameterized URLs a stable `name` tag, such as `PATCH /watchlist/{id}`, so metrics do not explode per id.
- Send `Content-Type: application/json` on request bodies.

Default function:
- A `reads` group issues GET /health, /ready, /watchlist, /events and /status, all tagged kind:read.
- Check that each returns status 200. Also check that the /watchlist body parses to an array and that the /events body has an `events` array.
- A short comment says the search route is deliberately not exercised because it calls MusicBrainz and Deezer live. Describe it in words and do not write its URL path in the script.

Write flow, in a `write flow` group, all tagged kind:write:
- POST /watchlist with exactly the keys `mbid`, `name` and `image_url`. Use mbid `k6-vu-<__VU>` (per-VU and fixed, so artist master rows stay bounded at the max VU count), name `k6 load-test artist`, and image_url `https://example.invalid/k6.png`. Supplying image_url is what skips the add-time art matcher. Mirror the n1-boot curl probe.
- Check for 201 and a numeric `id`. If the POST failed, skip the rest of the flow for that iteration.
- PATCH /watchlist/{id} with body `release_types` = album and single. Check for 200 and that the returned release_types contains both values. Check membership, not order.
- DELETE /watchlist/{id} and check for 204.
- End each iteration with sleep(1).

Self-cleaning (locked scope: cleans up after itself):
- Write a helper that GETs /watchlist tagged kind:cleanup and DELETEs every entry whose mbid starts with `k6-`. Real MusicBrainz MBIDs are UUIDs, so this filter can never touch real data.
- `setup()` first does the GET. On a 401, call `exec.test.abort` with a message saying the passphrase gate is on and INSTANCE_PASSPHRASE must be unset for this test. Otherwise it runs the sweep, which clears leftovers from an aborted earlier run that would otherwise cause a 409.
- `teardown()` runs the same sweep.

Comments follow .claude/CLAUDE.md comment discipline: short why-comments only and at most one decision reference. Point to quick task 261228-mby only if a reference is needed.

Makefile:
- Append `load-test` to the existing .PHONY line.
- Add variables `K6 ?= k6`, `PROFILE ?= smoke` and `BASE_URL ?= http://localhost:8080`.
- Add a `load-test` target whose recipe is `$(K6) run --no-usage-report -e PROFILE=$(PROFILE) -e BASE_URL=$(BASE_URL) - < test/load/smoke.js`.
- Put a 1-2 line comment above it: the script is fed on stdin so K6 can be a native k6 or `docker run --rm -i grafana/k6:2.4.0`, and the target assumes the app is already running with the gate off.

Prove it end-to-end locally:
1. Run `make db-up`.
2. Start the app in the background with the Bash tool's run_in_background. Run `go run ./cmd/server` with env DATABASE_URL=postgres://drop_tracker:drop_tracker@localhost:5432/drop_tracker?sslmode=disable, HTTP_PORT=8080 and POLL_INTERVAL=24h. Make sure INSTANCE_PASSPHRASE and DISCORD_WEBHOOK_URL are not set, and redirect output to a log in the session scratchpad.
3. Poll `curl -fsS http://localhost:8080/ready` until it returns 200, for at most about 60s.
4. Run the smoke profile with `make load-test K6="docker run --rm -i grafana/k6:2.4.0" BASE_URL=http://host.docker.internal:8080`. Expect exit 0 and every threshold passing.
5. Confirm `curl -fsS http://localhost:8080/watchlist` contains no mbid starting with `k6-`.
6. Running PROFILE=load once is optional (about 2 minutes). Run it if time allows and record the result.

Fallbacks:
- If the container cannot reach host.docker.internal (for example, Windows firewall blocks the go-run binary), install k6 with `winget install --id GrafanaLabs.k6 -e` and run `make load-test` natively.
- If neither works, record why in the SUMMARY and fall back to the inspect checks in verify. Do NOT weaken thresholds to make a run pass. If read p95 genuinely misses locally, report the measured numbers.

Afterwards, stop the background server and run `make db-down`.

Commit: `test(load): add k6 smoke/load script and make load-test target`. No AI attribution trailers. Never use --no-verify.
  </action>
  <verify>
    <automated>docker run --rm -i grafana/k6:2.4.0 inspect - < test/load/smoke.js | grep -c constant-vus  # [HEAD=absent EXPECT>=1]
docker run --rm -i grafana/k6:2.4.0 inspect -e PROFILE=load - < test/load/smoke.js | grep -c ramping-vus  # [HEAD=absent EXPECT>=1]
grep -cF 'p(95)<200' test/load/smoke.js  # [HEAD=absent EXPECT>=1]
grep -cF 'rate==1.0' test/load/smoke.js  # [HEAD=absent EXPECT>=1]
grep -cF 'rate<0.01' test/load/smoke.js  # [HEAD=absent EXPECT>=1]
grep -cE "from ['\"]https?://" test/load/smoke.js  # [HEAD=absent EXPECT==0] no remote imports
grep -c '/search' test/load/smoke.js  # [HEAD=absent EXPECT==0]
grep -v '^#' Makefile | grep -c '^load-test:'  # [HEAD=0 EXPECT==1]
make load-test K6="docker run --rm -i grafana/k6:2.4.0" BASE_URL=http://host.docker.internal:8080  # exit [HEAD=absent EXPECT==0] with app running per action steps 1-3</automated>
  </verify>
  <done>test/load/smoke.js and the Makefile target are committed. A live smoke run against the locally booted app exited 0 with every threshold green (or the SUMMARY records exactly why a live run was impossible, plus the inspect checks passing). The watchlist holds no `k6-` entries afterwards.</done>
</task>

<task type="auto">
  <name>Task 2: load-test CI job running the smoke profile on every push/PR</name>
  <files>.github/workflows/full-pipeline.yml</files>
  <action>
Add a new top-level job `load-test` to .github/workflows/full-pipeline.yml. Insert it directly after the `n1-boot` job and immediately before the `build-scan:` line. Change nothing else in the file. Every existing job stays byte-identical, and in particular build-scan's `needs:` list is not touched.

Discretion: load-test stays off the release path, so shared-runner performance noise can never block a release. It still runs on every push and PR through the workflow-level triggers and shows red on a failure.

Above the job, add a 1-2 line comment: the app runs with the gate and Discord unset and POLL_INTERVAL pushed past the run, so it makes no external calls.

Job settings: `runs-on: ubuntu-latest`, `timeout-minutes: 10`, `permissions: contents: read`, and no `needs:`.

Steps, in order:
1. Checkout, using the file's existing `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`.
2. Set up Go, using the existing `actions/setup-go@b7ad1dad31e06c5925ef5d2fc7ad053ef454303e # v7.0.0` with `go-version-file: go.mod`.
3. Start Postgres with `run: make db-up`. Discretion: this is the same throwaway compose Postgres the `test` job uses, and `--wait` covers readiness, so it is simpler than a hand-rolled docker run plus pg_isready loop.
4. Build the server with `run: make build`. Discretion: go build of HEAD, not the Dockerfile, because the SPA is committed and the Node stage adds minutes for no signal here.
5. Start the server. Set step `env:` to DATABASE_URL `postgres://drop_tracker:drop_tracker@localhost:5432/drop_tracker?sslmode=disable`, HTTP_PORT "8080" and POLL_INTERVAL 24h. Do not set the passphrase variable or the webhook variable anywhere in this job. The run body is `nohup ./bin/server > server.log 2>&1 &`.
6. Wait for ready. Loop up to 60 times with 1s sleeps on `curl -fsS http://localhost:8080/ready`. On timeout, print `::error::`, cat server.log and exit 1. Mirror n1-boot's probe style with `set -e`.
7. Set up k6 with `grafana/setup-k6-action@c47136d33d365efbeb9ae7266908b5dcf98cdece # v1.3.0`, `with: k6-version: '2.4.0'`.
8. Run the k6 smoke profile with `grafana/run-k6-action@54385d2a25c222a08b4a3aec6b653b8fb370a1ed # v1.6.0`, `with:` path `test/load/smoke.js`, flags `--no-usage-report --summary-export=k6-summary.json -e PROFILE=smoke -e BASE_URL=http://localhost:8080`, disable-analytics `true` and cloud-comment-on-pr `false`. A threshold breach makes k6 exit non-zero, which fails this step and the job.
9. Assert no outbound activity. With `set -e`, fail with `::error::` naming the offending lines if `grep -E` finds any of `poll cycle complete`, `poll result`, `artist art match failed` or `artist art backfill: match failed` in server.log. Otherwise echo a short OK line. This turns the planner's code-level proof of no external calls into a CI invariant.
10. Upload artifacts. Use `if: ${{ !cancelled() }}` and the file's existing `actions/upload-artifact@043fb46d1a93c77aae656e7c1c64a875d1fc6a0a # v7.0.1`, with name `k6-smoke-summary`, a multi-line path of `k6-summary.json` and `server.log`, and `retention-days: 14`.
11. Teardown with `if: always()`: `pkill -f bin/server || true` and `make db-down || true`.

No `${{ }}` expression is interpolated into any `run:` body. This follows the file's existing convention of passing values through `env:`.

Before committing, re-confirm both grafana SHAs with `gh api repos/grafana/setup-k6-action/commits/v1.3.0 --jq .sha` and `gh api repos/grafana/run-k6-action/commits/v1.6.0 --jq .sha`. If a newer v1.x exists by then, pinning that SHA with its version comment is acceptable, and the verify greps must then be updated to match.

Validate the file with `actionlint`, which is installed locally at ~/go/bin.

Commit: `ci(load-test): run k6 smoke profile on every push and PR`. No AI attribution trailers. Never use --no-verify.
  </action>
  <verify>
    <automated>actionlint .github/workflows/full-pipeline.yml  # exit [HEAD=0 EXPECT==0 @dce4394 GUARD MUTATION: a misspelled step key or an undefined steps.* reference in the new job]
test "$(grep -c '^  load-test:$' .github/workflows/full-pipeline.yml)" -eq 1  # [HEAD=0 EXPECT==1]
grep -v '^\s*#' .github/workflows/full-pipeline.yml | grep -qF 'grafana/setup-k6-action@c47136d33d365efbeb9ae7266908b5dcf98cdece # v1.3.0'  # [HEAD=absent EXPECT==present]
grep -v '^\s*#' .github/workflows/full-pipeline.yml | grep -qF 'grafana/run-k6-action@54385d2a25c222a08b4a3aec6b653b8fb370a1ed # v1.6.0'  # [HEAD=absent EXPECT==present]
grep -v '^\s*#' .github/workflows/full-pipeline.yml | grep -qF -- '--summary-export=k6-summary.json'  # [HEAD=absent EXPECT==present]
grep -v '^\s*#' .github/workflows/full-pipeline.yml | grep -qF 'name: k6-smoke-summary'  # [HEAD=absent EXPECT==present]
grep -qF 'needs: [vet, lint, test, gitleaks, trivy-fs, frontend-test, migration-check, n1-boot]' .github/workflows/full-pipeline.yml  # [HEAD=present EXPECT==present @dce4394 GUARD MUTATION: adding load-test to build-scan needs] build-scan untouched
D="$(git diff -U0 dce4394 -- .github/workflows/full-pipeline.yml)" && test "$(printf '%s\n' "$D" | grep -c '^-[^-]')" -eq 0  # [HEAD=0 EXPECT==0 @dce4394 GUARD MUTATION: editing any existing line, e.g. build-scan needs] pure addition, existing jobs byte-identical
test "$(awk '/^  load-test:$/,/^  build-scan:$/' .github/workflows/full-pipeline.yml | grep -v '^\s*#' | grep -cE 'INSTANCE_PASSPHRASE|DISCORD_WEBHOOK_URL')" -eq 0  # [HEAD=0 EXPECT==0 @dce4394 GUARD MUTATION: setting the passphrase or webhook var in load-test step env] range empty at HEAD; paired with the presence gate above</automated>
  </verify>
  <done>The load-test job sits between n1-boot and build-scan, actionlint is clean, both grafana actions are SHA-pinned with version comments, the diff against dce4394 is additions only, and the job sets neither the passphrase nor the webhook variable.</done>
</task>

<task type="auto">
  <name>Task 3: README Load tests section + DoD sanity</name>
  <files>README.md</files>
  <action>
Add a `## Load tests` section to README.md after the existing "Local setup" section and before the trailing HTML comment line. Keep the section concise, with a short table where it helps.

The section covers:
1. What it is: test/load/smoke.js, a k6 script run against a live app.
2. The two profiles, selected by PROFILE. `smoke` is the default: 3 constant VUs for 30s, and CI runs it on every push and PR. `load` ramps 0->10->25->0 over about 2 minutes and is run manually.
3. The thresholds: read p95 < 200 ms, failed requests < 1%, and 100% of checks passing.
4. The endpoints covered: GET /health, /ready, /watchlist, /events and /status, plus a POST -> PATCH -> DELETE watchlist flow that cleans up after itself, with leftover entries prefixed `k6-` swept in setup and teardown. Say explicitly that the search endpoint is excluded because it calls MusicBrainz and Deezer live.
5. The requirement that the passphrase gate is off (INSTANCE_PASSPHRASE unset), because the script does no session or CSRF handling and setup aborts on a 401. Also warn that the run writes and deletes watchlist rows, so point it only at a local or disposable instance, never production.
6. Running locally:
   - Prerequisites: k6 (`winget install GrafanaLabs.k6`, `brew install k6`, or Docker), and Postgres via `make db-up`.
   - Start the app with DATABASE_URL set, using the Makefile's TEST_DATABASE_URL DSN, and run `go run ./cmd/server`.
   - Run `make load-test` or `make load-test PROFILE=load`.
   - The Docker variant: `make load-test K6="docker run --rm -i grafana/k6:2.4.0" BASE_URL=http://host.docker.internal:8080`.
   - BASE_URL defaults to http://localhost:8080.
7. CI: the `load-test` job uploads the `k6-smoke-summary` artifact (k6-summary.json plus the server log).

Do not alter the existing README text.

Then run the Definition-of-Done sanity: `go vet ./...` must exit 0. No Go code changed, so lint, test, coverage and sqlc are unaffected. There are no web/ changes, so the prettier step is skipped.

Commit: `docs(readme): document k6 load tests`. No AI attribution trailers. Never use --no-verify.
  </action>
  <verify>
    <automated>grep -c '^## Load tests' README.md  # [HEAD=0 EXPECT==1]
grep -cF 'make load-test' README.md  # [HEAD=0 EXPECT>=2]
grep -cF 'PROFILE=load' README.md  # [HEAD=0 EXPECT>=1]
grep -cF 'k6-smoke-summary' README.md  # [HEAD=0 EXPECT>=1]
grep -cF 'make hooks' README.md  # [HEAD=1 EXPECT==1 @dce4394 GUARD MUTATION: rewriting README wholesale and dropping Local setup] existing content preserved
go vet ./...  # exit [HEAD=0 EXPECT==0 @dce4394 GUARD MUTATION: any accidental Go edit with a vet error]</automated>
  </verify>
  <done>The README documents the profiles, thresholds, endpoints, search exclusion, gate-off requirement, local run (native and Docker) and the CI artifact. go vet is clean, and all three commits are on branch ci/k6-load-test with conventional messages and no attribution trailers.</done>
</task>

</tasks>

<threat_model>
## Trust Boundaries

| Boundary | Description |
|----------|-------------|
| CI runner to public internet | The load-test job boots the real app binary, which contains live MusicBrainz, Deezer and Discord clients |
| k6 to target instance | The script performs writes (POST/PATCH/DELETE) against whatever BASE_URL points at |
| Third-party actions to runner | grafana/setup-k6-action downloads and installs the k6 binary, and run-k6-action executes it |

## STRIDE Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation Plan |
|-----------|----------|-----------|----------|-------------|-----------------|
| T-mby-01 | Information Disclosure | app outbound calls during CI | medium | mitigate | image_url in every POST skips the art matcher. POLL_INTERVAL=24h keeps the `@every` cron from firing. The empty DB at boot makes the backfill a no-op. The webhook is unset, so the notifier is NoOp. Step 9 fails the job on any poll or art-match log line. k6 runs with `--no-usage-report` and the action with `disable-analytics: true`. |
| T-mby-02 | Tampering | load test pointed at a real instance | medium | mitigate | setup() aborts on 401 (gated instances, including production). Cleanup touches only mbids prefixed `k6-`, which can never collide with real UUID MBIDs. The README warns to use only a local or disposable instance. |
| T-mby-03 | Spoofing | auth gate disabled in CI | low | accept | User decision. It applies only to an ephemeral runner bound to localhost with throwaway credentials, and the gate path keeps its own unit and integration coverage. |
| T-mby-04 | Tampering | expression injection into `run:` | low | mitigate | No `${{ }}` value is interpolated into any run body. Static values go through step `env:`, per the file's existing convention. |
| T-mby-SC | Tampering | third-party GitHub Actions and k6 binary | high | mitigate | No npm, pip or cargo installs. Both grafana actions are official grafana-org repos, pinned by full commit SHA (verified with gh api) plus version comments, matching every other action in the file. The k6 version is pinned to 2.4.0, and the local Docker image is pinned to grafana/k6:2.4.0. |
</threat_model>

<verification>
- Task 1's live run: `make load-test` against a locally booted app exits 0 with all three thresholds green, and no `k6-` rows remain afterwards.
- `actionlint .github/workflows/full-pipeline.yml` is clean, and the workflow diff against dce4394 is additions only.
- `go vet ./...` is clean.
- The first CI run on the branch (after push, outside this plan's scope) shows a green `load-test` job with a `k6-smoke-summary` artifact.
</verification>

<success_criteria>
- test/load/smoke.js has smoke (default) and load (ramping-vus) profiles, tagged read/write requests, thresholds read p95<200ms, http_req_failed<1% and checks==100%, a self-cleaning write flow, and no search-route or remote-import usage.
- `make load-test` works with a native k6 or the Docker image, with PROFILE, BASE_URL and K6 overridable.
- The `load-test` CI job runs the smoke profile on every push and PR with no external app calls and uploads the summary artifact. Existing jobs are unchanged.
- The README documents everything above.
</success_criteria>

<output>
Create `.planning/quick/261228-mby-add-k6-load-smoke-tests-with-ci-job-make/261228-mby-SUMMARY.md` when done
</output>
