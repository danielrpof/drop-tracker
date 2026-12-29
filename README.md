# drop-tracker

[![Full Pipeline](https://github.com/danielrpof/drop-tracker/actions/workflows/full-pipeline.yml/badge.svg?branch=main)](https://github.com/danielrpof/drop-tracker/actions/workflows/full-pipeline.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

A self-hosted tracker that pings me on Discord when the artists I follow drop something
new, including the guest verses that are easy to miss.

I built it for hip-hop, reggaeton and R&B, and as a place to practice real CI/CD: every
merged feature or fix is tested, scanned, versioned, published and deployed to Azure
without a manual step.

![Watchlist page listing artists with their release-type and alert settings](docs/images/watchlist.png)

**Contents:** [Features](#features) · [How it works](#how-it-works) ·
[Quick start](#quick-start) · [Configuration](#configuration) ·
[Development](#development) · [Testing](#testing) · [CI/CD](#cicd) ·
[Deployment](#deployment) · [Roadmap](#roadmap)

## Features

**Detection**
- **New releases** from MusicBrainz and Deezer, filtered per artist by release type.
- **Guest features**, where a watched artist appears on someone else's track.
- **Deluxe changes**, when a release you already know about gains tracks.
- A new artist's back catalog is recorded silently, so adding someone doesn't flood you.

**Notifications**
- Discord messages in real time, or batched into a daily or weekly digest. You switch
  between them in the UI, with no restart.
- Each artist can have individual event types muted.

**Web UI**
- **Watchlist:** search and add artists, tag them, keep notes, filter, sort, and edit or
  remove in bulk.
- **History:** past events, filterable by artist, type and tag.
- **System:** instance health, digest settings, and recent poll runs per source with any
  errors.
- An optional passphrase protects the whole instance.

![System page showing instance details and digest settings](docs/images/system.png)

## How it works

```mermaid
flowchart LR
    MB[MusicBrainz] --> P[Poller]
    DZ[Deezer] --> P
    subgraph app [Single Go binary]
        P --> D[Detection]
        N[Notifier]
        API[HTTP API and embedded UI]
    end
    D --> DB[(Postgres)]
    DB --> N
    N --> DC[Discord webhook]
    API <--> DB
    U[Browser] <--> API
```

A scheduler polls both sources for every watched artist, with a bounded worker pool,
per-source rate limits and retries. Detection compares the results with what Postgres has
already seen and stores anything new as an event. The notifier then delivers pending
events, so a failed Discord call is retried instead of lost.

| Layer | Tools |
|---|---|
| Backend | Go, chi, robfig/cron, `log/slog` |
| Data | PostgreSQL 16, pgx, sqlc, golang-migrate |
| Frontend | React 19, React Router, TypeScript, Vite, Tailwind CSS |
| Testing | Go `testing`, Vitest, React Testing Library, k6 |
| Delivery | Docker, GitHub Actions, Trivy, gitleaks, Terraform, Azure |

[`CONTEXT.md`](CONTEXT.md) defines the project's vocabulary, and
[`docs/adr/`](docs/adr) records the main design decisions.

## Quick start

You need Docker with Compose.

```
git clone https://github.com/danielrpof/drop-tracker.git
cd drop-tracker
cp .env.example .env
docker compose up --build
```

Open <http://localhost:8080> and add an artist. To get notifications, set
`DISCORD_WEBHOOK_URL` in `.env` and start it again. Migrations run at startup.

Released images are public at `ghcr.io/danielrpof/drop-tracker`, tagged `vX.Y.Z`.

## Configuration

All configuration comes from environment variables. [`.env.example`](.env.example) has
longer notes on some of them.

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | required | Postgres connection string |
| `DISCORD_WEBHOOK_URL` | empty | Where alerts go; empty turns notifications off |
| `INSTANCE_PASSPHRASE` | empty | Turns on the passphrase gate; use 24+ random characters |
| `TRUST_PROXY_HEADERS` | `false` | Set `true` only when the app is reachable solely through a trusted proxy |
| `POLL_INTERVAL` | `15m` | Time between poll cycles |
| `NOTIFY_MAX_RELEASE_AGE_DAYS` | `7` | Older releases are recorded but not announced |
| `EVENT_RETENTION_DAYS` | `90` | Days of history shown in the UI |
| `MUSICBRAINZ_USER_AGENT` | project default | MusicBrainz requires a descriptive value |
| `MUSICBRAINZ_RATE_LIMIT_PER_SEC` | `1` | Request ceiling for MusicBrainz |
| `DEEZER_RATE_LIMIT_PER_5S` | `50` | Request ceiling for Deezer |
| `MUSICBRAINZ_POLL_WORKERS` | `3` | Artists polled at once on MusicBrainz |
| `DEEZER_POLL_WORKERS` | `5` | Artists polled at once on Deezer |
| `HTTP_PORT` | `8080` | Port the server listens on |
| `LOG_LEVEL` / `LOG_FORMAT` | `info` / `json` | Use `text` for readable local logs |

**Set `INSTANCE_PASSPHRASE` before exposing an instance to the internet.** Without it,
anyone who can reach the app can read and change everything.

## Development

You need Go 1.26, Docker and make. Changing the UI also needs Node and pnpm.

```
make hooks    # pre-commit: gitleaks, golangci-lint, prettier (needs Python)
make db-up    # Postgres on localhost:5432
DATABASE_URL='postgres://drop_tracker:drop_tracker@localhost:5432/drop_tracker?sslmode=disable' make run
```

`go run` doesn't read `.env`, so pass variables in the shell as above. The built UI is
committed, so the server runs without Node; `make web` rebuilds it after a UI change.

```
cmd/server/           # entry point
internal/
├── musicbrainz/      # API clients, sharing httpclient/ for limits and retries
├── deezer/
├── poller/           # scheduled poll cycles
├── detection/        # decides what counts as new
├── notifier/         # real-time and digest delivery
├── discord/          # webhook client
├── httpserver/       # API routes
├── authgate/         # passphrase gate
└── db/               # migrations, queries and generated code
web/                  # React UI, embedded into the binary
infra/                # Terraform for Azure
test/load/            # k6 script
```

Read [`internal/db/migrations/README.md`](internal/db/migrations/README.md) before adding
a migration.

## Testing

| Command | What it runs |
|---|---|
| `make test` | Go tests with the race detector, against real Postgres |
| `make coverage-gate` | Checks Go coverage against the 80% floor |
| `corepack pnpm --dir web test` | UI tests; CI enforces a 70% coverage floor |
| `make load-test` | k6 against an app you already have running |

MusicBrainz and Deezer are mocked, so the tests make no external API calls.

### Load tests

[`test/load/smoke.js`](test/load/smoke.js) reads the main endpoints and adds, edits and
removes a watchlist entry. It skips search, which calls external APIs. A run fails if the
95th percentile for reads reaches 200 ms, 1% of requests fail, or any check fails.

| Profile | Load | When |
|---|---|---|
| `smoke` (default) | 3 users for 30 seconds | Every push and pull request |
| `load` | Ramps to 25 users over 2 minutes | By hand |

Start the app with `INSTANCE_PASSPHRASE` unset, then:

```
make load-test
make load-test PROFILE=load
```

**Only point it at a local or disposable instance.** It writes to the database and leaves
placeholder `k6-` rows in the `artists` table.

Without [k6](https://grafana.com/docs/k6/latest/set-up/install-k6/) installed, run it from
Docker:

```
make load-test K6="docker run --rm -i grafana/k6:2.4.0" BASE_URL=http://host.docker.internal:8080
```

On Linux, use `K6="docker run --rm -i --network host grafana/k6:2.4.0"` and keep the
default `BASE_URL`.

## CI/CD

One workflow, [`full-pipeline.yml`](.github/workflows/full-pipeline.yml), runs on every
push and pull request. The last two stages run only on `main`.

```mermaid
flowchart LR
    C["Checks:<br/>lint, vet, tests, coverage,<br/>secret and dependency scans,<br/>migration safety"] --> B["Build and scan image"]
    B --> R["Release:<br/>version, publish, SBOM"]
    R --> D["Deploy to Azure"]
    L["k6 load test"]
```

- **Security:** gitleaks scans for secrets. Trivy scans dependencies and the built image,
  and blocks on high or critical findings.
- **Migration safety:** when migrations change, CI boots the previous release against the
  new schema, to prove a rollback would still work.
- **Release:** `svu` works out the next version from commit messages. `feat` and `fix`
  release; types like `docs` and `test` don't. The image that was scanned is the one
  published to GitHub Container Registry, and an SBOM is generated for it.
- **Load test:** reports on every run, but doesn't block a release.

## Deployment

Production runs on Azure Container Apps with Azure Database for PostgreSQL, defined in
Terraform:

- [`infra/bootstrap`](infra/bootstrap) is applied once by hand. It holds the remote state
  and the identity GitHub Actions uses. See its [README](infra/bootstrap/README.md).
- [`infra/root`](infra/root) holds the app, database, logging and budget alert.

After each release, the `deploy` job signs in to Azure through OIDC, with no stored Azure
password. It applies the new image tag, and refuses if Terraform plans to change anything
except the app. Then it waits for the new revision to be healthy and checks `/ready` on the
public URL.

| Endpoint | Use |
|---|---|
| `/health` | Is the process up, and can it reach the database? |
| `/ready` | Is it ready to serve, with the schema up to date? |

## Roadmap

- **Next:** show artist tags in Discord messages.
- **Deferred:** add many artists at once by pasting a list.

## License

[MIT](LICENSE)
