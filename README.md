# Sonnar

Sonnar is a multi-tenant web system for Kenyan owners of billboards and wall wraps. It replaces spreadsheets, chat threads and photo folders with one map-based record of each site, its bookings and its proof of posting.

## Features

- **Inventory:** sites and faces on a map, with spreadsheet import
- **Availability:** calculated from bookings, never set by hand
- **Bookings:** holds expire after 48 hours; the database blocks double bookings
- **Proposals:** shared by an unguessable, revocable link, with CPM and proof record per face
- **Proof of posting:** photos with time and GPS, captured offline if needed, approved by a person
- **Dashboard and exports:** face states, expiring holds, proof queue; CSV and JSON
- **Billing:** 30-day free trial, then monthly invoices paid by M-Pesa STK push

## Stack

| Layer | Choice |
| --- | --- |
| Frontend | Nuxt 4, Vue, TypeScript, installable PWA |
| Backend | Go API under `/api/v1`, plus a worker |
| Contract | OpenAPI, with generated TypeScript types |
| Database | PostgreSQL with PostGIS |
| Files | S3-compatible storage, short-lived signed URLs |
| Auth | Server sessions, HttpOnly cookie, Argon2id |
| Payments | PayHero |
| Hosting | Docker Compose on a VPS, Caddy reverse proxy |
| CI/CD | GitHub Actions |

## Architecture

A monolith in n tiers: one repository, one database and one Go binary run as two processes.

- **api:** HTTP API
- **worker:** email, hold expiry, invoicing and payment checks

```text
frontend/app -> handler -> service -> store -> PostgreSQL
                           service -> integration (PayHero, email, storage)
```

Caddy serves the built frontend and forwards `/api` to Go. See `project-structure.txt` for every folder and file.

## Getting started

You need Docker, Go, Node.js and Make.

```bash
cp .env.example .env      # database, storage, email and PayHero settings
docker compose -f deploy/compose.dev.yml up -d
make migrate seed
make api                  # terminal 1
make worker               # terminal 2
make web                  # terminal 3
```

The app validates its configuration at startup and stops if any value is invalid.

## Billing devtools

In development, set the PayHero base URL to `/dev/payhero` on your local server, then open `/dev/billing` to create invoices, pick a payment scenario, send callbacks and run billing jobs. These routes exist only in binaries built with the `dev` tag, which `make api` uses.

## Commands

| Command | Purpose |
| --- | --- |
| `make api`, `worker`, `web` | Run locally |
| `make migrate`, `seed` | Apply migrations, load mock data (not production) |
| `make test`, `lint`, `build` | Checks and builds |

Billing tools run from `backend/` as `go run ./cmd/billing <command>`:

| Command | Purpose |
| --- | --- |
| `mock` | Fake PayHero server (local and CI) |
| `seed` | Test organizations and invoices (not production) |
| `invoice --dry-run` | Preview a billing run |
| `callback` | Send a test callback (not production) |
| `inspect <invoice>` | Attempts and events, phones masked |
| `replay <event>` | Verify a stored event again (audited) |
| `reconcile` | Check unresolved payments (audited) |

## Roles

| Role | Can |
| --- | --- |
| Director | Do everything, including billing |
| Sales | Read sites, manage bookings and proposals |
| Operations | Manage sites, approve proofs |
| Field crew | Read sites, submit proofs |

## Rules that must hold

- One organization never reads or changes another's data (row-level security).
- Money is whole shillings, timestamps are UTC, booking dates are Africa/Nairobi.
- An invoice is paid only after PayHero's status check confirms it.
- STK pushes are never retried automatically.
- Secrets and full phone numbers are never logged.

## Testing

Tests run against a real PostgreSQL with PostGIS and cover tenant isolation, booking races, availability and payment scenarios.

## Deployment

The app runs on one VPS with Docker Compose: Caddy, API, worker, migrate and PostgreSQL.

1. On the VPS, install Docker and add a production `.env`.
2. Point the domain's DNS at the VPS and open ports 80 and 443.
3. In GitHub, add secrets for the VPS host, user and SSH key.
4. Push to `main`. CI runs, publishes the images and deploys.

Each deployment backs up the database, migrates, restarts and checks `/api/v1/healthcheck`.
