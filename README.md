# drop-tracker
A self-hosted tracker that pings me when the artists and producers I follow drop something new, including the guest verses and producer credits Spotify or the artist hide.

## Local setup

After cloning, run:

```
make hooks
```

This installs a pre-commit hook that scans staged changes for secrets with
[gitleaks](https://github.com/gitleaks/gitleaks) before a commit can land. The pinned
version lives in `.pre-commit-config.yaml`.

## Load tests

[`test/load/smoke.js`](test/load/smoke.js) is a [k6](https://k6.io) script that runs
against a live instance. `PROFILE` picks the profile:

| Profile | Load | When |
|---------|------|------|
| `smoke` (default) | 3 constant VUs for 30s | CI, on every push and pull request |
| `load` | ramps 0 -> 10 -> 25 -> 0 VUs over about 2 minutes | manual |

A run fails if any threshold is breached: read p95 latency under 200 ms, failed requests
under 1%, and 100% of checks passing.

It covers `GET /health`, `/ready`, `/watchlist`, `/events` and `/status`, plus a
`POST` -> `PATCH` -> `DELETE` watchlist flow. The flow deletes what it creates, and setup
and teardown sweep any leftover entry whose `mbid` starts with `k6-`. The search endpoint
is excluded because it calls MusicBrainz and Deezer live.

The passphrase gate must be off (`INSTANCE_PASSPHRASE` unset): the script does no session
or CSRF handling, and setup aborts on a 401. The run writes and deletes watchlist rows, and
leaves placeholder `k6-` rows in the `artists` table, so only point it at a local or
disposable instance, never production.

### Running locally

You need [k6](https://grafana.com/docs/k6/latest/set-up/install-k6/)
(`winget install GrafanaLabs.k6` or `brew install k6`) or Docker.

```
make db-up
DATABASE_URL='postgres://drop_tracker:drop_tracker@localhost:5432/drop_tracker?sslmode=disable' go run ./cmd/server
```

Then, in a second terminal:

```
make load-test
make load-test PROFILE=load
```

`BASE_URL` defaults to `http://localhost:8080`. To run k6 from Docker instead:

```
make load-test K6="docker run --rm -i grafana/k6:2.4.0" BASE_URL=http://host.docker.internal:8080
```

On Linux, use `K6="docker run --rm -i --network host grafana/k6:2.4.0"` and keep the
default `BASE_URL`.

### In CI

The `load-test` job runs the smoke profile and uploads the `k6-smoke-summary` artifact
(`k6-summary.json` and the server log).

<!-- CI verification: exercising the Full Pipeline workflow gates and release job (phase 07). -->
