# Open AIQ Backend

The API behind Open AIQ: it stores your monitors' readings and logs, and runs
firmware updates. It's built with Go, Gin, and Ent on PostgreSQL.

> **Documentation:** The [Open AIQ docs](https://docs.air-iq.net) cover the system architecture, device guides, shared contracts, and the generated API reference. This README is the source of truth for backend setup and commands.

## Prerequisites

- Go 1.21 or newer. `go.mod` pins the exact release, and Go downloads it by itself.
- [Podman](https://podman.io) for the local PostgreSQL container. Docker works too: add `ENGINE=docker` to the `make` command.
- Run `make init` once. It checks Go, downloads the modules and installs the pinned tools
  (`air`, `swag`, `atlas`, `hl`) into `.tools/`. If something's missing, it tells you how to
  install it.

## Commands

This project uses a [`Makefile`](Makefile) as its command runner and single source
of truth for all operations.

```
make help
```

## Configuration

Configuration is read from environment variables, loaded from a `.env` file at the
project root if present. Real environment variables take precedence over `.env`.
Every variable is **required** — there are no defaults — so the app fails fast on
startup (listing what's missing) if any is unset.

Get started by copying the template:

```
cp .env.example .env
```

See [`.env.example`](.env.example) for the full list of variables, with example
values and descriptions. It's the single source of truth for configuration.

One to know about before you deploy: the client IP in the request logs and the
per-IP rate limits comes from Cloudflare's `CF-Connecting-IP` header, which
Cloudflare sets to the visitor's address on every request. Production runs on
Render behind Cloudflare, so `TRUSTED_PROXIES` stays empty there. If you run the
API behind some other proxy, list that proxy's addresses in `TRUSTED_PROXIES` so
the API believes its `X-Forwarded-For` header; otherwise every visitor looks like the
proxy.

> The `.env` file is git-ignored. Never commit real credentials — keep `.env.example` as the shared template.

## Database

PostgreSQL runs in a container whose user, password, database, and port are
derived from `DATABASE_URL` in your `.env`, so there's nothing to configure twice.
Start it and manage it with the `db:*` targets in `make help`.

Create a PostgreSQL custom-format backup with `make db:backup`. Backups use
readable UTC filenames such as
`backups/openaiq-backup-2026-09-07_04-30-00_UTC.dump`. To remove all Open AIQ
backups, run `make db:backups:clean`; it lists the files and asks for confirmation
before deleting anything.

The schema is defined with [Ent](https://entgo.io) and changed through versioned
[Atlas](https://atlasgo.io) migrations in `internal/platform/migration/migrations/`.
The server never changes the schema itself. After editing a schema in
`internal/platform/ent/schema/`:

1. Run `make orm:gen` to regenerate the Ent client (`make build` runs it too).
2. Run `make migration:gen name=<description>` to write the migration. Atlas
   starts a scratch PostgreSQL container for this, so Podman (or Docker) must be
   running.
3. Run `make migration:apply` to apply it to your local database.

In production, the container's entrypoint (`scripts/docker-entrypoint.sh`)
applies pending migrations before the server starts.

### Existing device ownership backfill

The initial Clerk ownership migration leaves `devices.owner_id` nullable so no
legacy device is assigned implicitly. Backfill each device with an explicit Clerk
user ID, for example:

```sql
UPDATE devices SET owner_id = 'user_...' WHERE device_id = 'dev_...';
SELECT device_id, name FROM devices WHERE owner_id IS NULL;
```

Only after the second query returns no rows should a separate migration make
`owner_id` non-null. Unowned devices are hidden from private APIs; public legacy
devices remain available through `/api/v1/public/devices`.

## Architecture

The backend follows a hybrid domain-driven + hexagonal design.

- **Domains** live in `internal/<domain>/` (e.g. `internal/airquality/`,
  `internal/device/`) and are self-contained. Each is split into:
  - `model.go` — domain types and request/response DTOs
  - `repository.go` — the `Repository` interface (hexagonal port) and its implementation
  - `service.go` — business logic
  - `handler.go` — Gin HTTP handlers with Swagger annotations
  - `routes.go` — route registration
- **Shared infrastructure** lives in `internal/platform/` — config, database,
  and the Ent client/schema.
- **Request flow:** `routes → handler → service → repository (interface) → DB`.
  Handlers never touch the DB directly; services depend on the repository
  *interface*. Every domain is Ent-backed; tests swap in small stubs.
- **Entrypoint:** `cmd/server/main.go` wires each domain's repository → service
  → handler and registers its routes.

## Releases

`main` only takes PRs, and nothing on it ships by itself. A release is a
branch: `make release` cuts `release/vX.Y.Z`, and merging its PR into `deploy`
ships it.

```sh
make release version=patch info="Rate limits"
make release version=0.4.7 info="Rate limits" commit=abc1234   # an older commit on main
```

Everything is built on your Mac:

1. **Checks.** You're on `main`, the commit is on `origin/main` and holds
   everything already on `deploy`, the version is new and higher, and its
   major.minor is in the docs
   [version registry](https://docs.air-iq.net/versions.json). A new major or
   minor has to be registered there first. `info` is the 1-3 word label on the
   releases page.
2. **A release branch.** A temporary worktree at that commit, on
   `release/vX.Y.Z`, with `deploy` merged in so the PR merges cleanly. Your
   checkout and its uncommitted work aren't touched.
3. **Build.** `VERSION` gets the new version (the Dockerfile reads it, so the server reports its release), then `make ci`, then version-stamped binaries for `linux/amd64`, `linux/arm64` and `darwin/arm64`, a deploy bundle and the OpenAPI spec.
4. **Tag and draft.** One commit, `Release vX.Y.Z: <info>`, and an annotated
   tag. Branch and tag are pushed together, and a draft GitHub release gets
   the files plus `SHA256SUMS`.

Actions then opens the PR into `deploy`, and its `release-guard` check makes
sure it's a clean release. Merge it with **Create a merge commit**: that
publishes the release, Render deploys it (it watches the `deploy` branch, so a merge is all it needs; roll back with Render's Rollback), and tells the docs site, which lists the release
with its label. To drop a release, close the PR instead; the tag stays, so the
next release takes a higher version.

Every stage runs through make, so Actions and your Mac run the same
thing. `make ci` is what every PR into `main` has to pass
(`make ci:<step>` runs one step), and `make release` runs it too. After
the tag, Actions runs the `make cd:*` targets from
[`scripts/cd.mk`](scripts/cd.mk); `make help` lists them.

Once a release ships, Actions merges `deploy` back into `main`
(`make cd:backmerge`), so `main` has the release commit and the next
release merges cleanly. Its message carries `[skip ci]`, so CI doesn't run
again on code it already checked.

`DRY_RUN=1 make release ...` runs every step up to the tag, then throws it
away. [`scripts/release.sh`](scripts/release.sh) is the same in every Open AIQ
repository; this one's settings and build steps are in
[`scripts/release.config.sh`](scripts/release.config.sh). It needs an
authenticated [`gh`](https://cli.github.com) CLI.

## API Documentation

Swagger UI: http://localhost:8080/swagger/index.html

API failures use [RFC 9457 Problem Details](https://www.rfc-editor.org/rfc/rfc9457)
with the `application/problem+json` media type. The canonical error catalog is
generated from `internal/platform/problem` by `make swagger:gen` and published at
[docs.air-iq.net/reference/errors](https://docs.air-iq.net/reference/errors/).

## Public map and location privacy

`GET /api/v1/public/map/devices` returns one latest complete reading per map-visible
device for clustering and marker rendering. A device is included only when its
owner enables both `is_public` and `is_location_public`. Location sharing exposes
the exact coordinates from the latest telemetry sample; making a device private
automatically revokes that consent. Existing and newly migrated devices default
to private location.

For a map-ready local dataset, choose an existing device ID from the dashboard
and run `make db:seed device=dev_<id>`. This inserts chart history plus a current
Karachi location and enables both public visibility flags. Use
`make db:seed device=dev_<id> map=false` when readings should be added without
changing that device's visibility.
