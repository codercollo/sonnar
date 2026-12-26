# Sonnar: Technical Specification

Dec 25, 2026 · @isotope

This spec defines the first release of Sonnar: a multi-tenant Go JSON API and Nuxt app that lets Kenyan billboard owners sell only faces that are free. It follows the [product description](https://claude.ai/artifact/KDAZ2rZUfNdPFSJmK3kHhZ).

## Scope

| In the first release | Out of scope |
| --- | --- |
| Organizations, users and roles | Public marketplace |
| Sites and faces | Digital playout and screen scheduling |
| Spreadsheet import of sites and faces | Audience measurement |
| Availability, holds and bookings | Accounting and tax invoice integration |
| Shared proposal links | Card payments and automatic debits |
| Proof of posting, offline capable | Third-party public API keys |
| Subscription billing through PayHero |  |
| Billing developer tools |  |

Digital faces can be listed and booked by slot count, but Sonnar does not control what they play.

## Architecture

One repository holds a Go backend and a Nuxt 4 frontend. The Go binary runs as two processes: the API and a worker (email, reminders, billing jobs). The frontend is built as a static app and served by Caddy, which also forwards `/api` to Go, so both share an origin. Both processes use one PostgreSQL database with PostGIS. Photos go to S3-compatible storage through short-lived signed URLs.

```text
backend/cmd/           sonnar (api, worker, migrate, seed) and billing tools
backend/internal/
  handler/             parse, authorise, validate, call a service
  service/             business rules (availability, booking, billing)
  store/               SQL only, always given a transaction
  integration/         payhero, email, storage
  worker/              job runner and schedules
  devtools/            billing test routes, dev build tag only
backend/migrations/    numbered up and down SQL
api/openapi.yaml       API contract; frontend types are generated from it
frontend/app/          Nuxt screens
deploy/                Compose files, Caddyfile, scripts
.github/               CI and deploy workflows
```

Dependencies such as the database, clock, mailer and payment gateway are passed into services, so tests can replace them. Configuration comes from environment variables, is validated at startup, and stops the process if invalid.

## API conventions

- All routes live under `/api/v1`. A breaking change needs `/api/v2`.
- Responses are wrapped in a named key, such as `{"site": {...}}` or `{"sites": [...], "metadata": {...}}`.
- Errors have one shape: `{"error": {"code": "face_unavailable", "message": "...", "fields": {}}}`.
- Request bodies are limited to 1 MB and must be a single JSON object. Unknown fields are rejected.
- Every input is validated by the Go handler before a service runs.
- `PATCH` changes only the fields sent. It requires the record’s `version`, and a stale version returns 409.
- Lists take `page`, `page_size` (default 20, maximum 100) and `sort` from an allowed list, with `id` as tie-breaker. Metadata returns current page, page size, last page and total.
- Money is an integer number of shillings. Timestamps are UTC. Booking dates are calendar dates in Africa/Nairobi.

| Status | Meaning |
| --- | --- |
| 400 | Malformed request |
| 401 / 403 | Not signed in / not allowed |
| 404 | Not found, including another tenant’s record |
| 409 | Stale version, booking clash or payment already pending |
| 422 | Validation failed |
| 429 | Rate limited |
| 500 | Unexpected error, with no internal detail |

## Endpoints

| Method and path | Purpose | Permission |
| --- | --- | --- |
| `GET /healthcheck` | Status and version | Public |
| `POST /users` | Accept an invitation and register | Invitation token |
| `PUT /users/activated` | Activate account | Activation token |
| `PUT /users/password` | Reset password | Reset token |
| `POST /sessions`, `DELETE /sessions/current` | Sign in and out | Public, signed in |
| `POST /tokens/password-reset` | Email a reset token | Public |
| `POST /invitations` | Invite a user | `users:manage` |
| `GET, POST /sites`; `GET, PATCH, DELETE /sites/:id` | Site inventory, with bounding box and radius filters | `sites:read`, `sites:write` |
| `POST /sites/:id/faces`; `PATCH /faces/:id` | Faces | `sites:write` |
| POST /imports/sites | Import sites and faces from a spreadsheet, with an error preview | sites:write |
| `GET /availability` | Faces for a date range shown as free or unavailable; `format=csv` or `json` exports them | `bookings:read` |
| `GET /dashboard` | Face state counts, expiring holds, proof queue and billing status | Each block needs its own permission |
| `GET, POST /bookings`; `PATCH /bookings/:id` | List, hold, confirm, cancel | `bookings:read`, `bookings:write` |
| `GET, POST /proposals`; `DELETE /proposals/:id`; `GET /shared/:slug` | List, create, revoke and share | `proposals:write`, unguessable link |
| `POST /uploads` | Signed upload URL | `proofs:write` |
| `GET, POST /proofs`; `PATCH /proofs/:id` | Submit, review and approve photos | `proofs:write`, `proofs:approve` |
| `GET /invoices`; `GET /invoices/:id` | Billing history; `format=csv` or `json` on one invoice exports its lines | `billing:read` |
| `POST /invoices/:id/payments` | Send STK push | `billing:pay` |
| `GET /payments/:id` | Poll an attempt | `billing:read` |
| `POST /webhooks/payhero/:secret` | PayHero callback | Secret path |
| `GET /internal/metrics` | Metrics | Private network only |

## Data and concurrency

| Area | Tables |
| --- | --- |
| Identity | `organizations`, `users`, `invitations`, `tokens`, `sessions`, `permissions` |
| Inventory | `sites`, `faces` |
| Sales | `clients`, `bookings`, `proposals`, `proofs` |
| Billing | `subscriptions`, `invoices`, `invoice_lines`, `payment_attempts`, `payment_events` |
| Operations | `jobs`, `audit_log` |

- Schema changes happen only through versioned migrations, run once before new code starts.
- Each request that touches tenant data runs in a transaction that sets the organization with `SET LOCAL`. Row-level security is forced, and the app role cannot bypass it.
- The connection pool has a fixed maximum, and queries time out after 3 seconds.
- A database exclusion constraint stops overlapping holds and bookings on static faces. Digital bookings lock the face row, then count used slots.
- Holds expire after 48 hours by default. The booking transaction clears expired holds before inserting.

## Availability

A face’s availability for a date range is computed, never stored.

| Face | Available when |
| --- | --- |
| Static | No unexpired hold or confirmed booking overlaps the range |
| Digital | At least one slot is unused for the whole range |

The same service runs for search, hold and confirm, so a face taken after a search is still caught.

## Accounts and access

People join by invitation. Activation and reset tokens are random, stored only as hashes, single use and short lived. Passwords are hashed with Argon2id. The browser holds an HttpOnly, Secure, SameSite cookie backed by a server session, so access can be revoked at once. State-changing requests also check the Origin header. The app and API share an origin, so CORS stays off.

| Role | Permissions |
| --- | --- |
| Director | All, including billing |
| Sales | Read sites, write bookings and proposals |
| Operations | Write sites, approve proofs |
| Field crew | Read all sites in their organization, submit proofs |

## Billing

The monthly fee is `faces × rate`, with a floor, and a cap for smaller tiers, set by the number of billable faces. These prices are still untested.

| Tier | Billable faces | Rate (KES) | Floor | Cap |
| --- | --- | --- | --- | --- |
| Small | 1 to 30 | 200 | 5,000 | 35,000 |
| Mid-size | 31 to 175 | 200 | 7,500 | 35,000 |
| Large | 176 or more | 200 | 7,500 | None |

No billable faces means no invoice. The rate, floors, caps and trial length come from configuration (`TRIAL_DAYS`, `BILLING_RATE_KES`, a floor for each tier and an optional cap). Startup fails if any floor exceeds its cap.

Sonnar bills only the media owner. It never collects or tracks what the owner’s clients pay. A billable face is one physical side or screen, counted once however many digital slots it sells.

Invoices are raised monthly in arrears. A face counts if it was active for at least 7 days in the month, or had a booking or proof in it, so archiving it just before invoicing does not remove the charge. Each invoice saves its tier, rate, floor and cap, and its lines list the faces counted, so the owner can check and dispute it.

### Free trial

- A new organization starts in `trial`, with `trial_ends_at` set 30 days ahead from the injected clock.
- No invoice is raised and no STK push can be sent during the trial.
- Reminder emails go out 7 days and 1 day before it ends. The subscription then becomes `active`.
- The first invoice counts only activity after the trial ended, so trial days are never charged. It is not prorated.
- The pilot scope (such as one branch or corridor for a large owner) is agreed with the owner and not enforced by the software.

| Object | States |
| --- | --- |
| Invoice | `open`, `paid`, `void`; overdue is derived from the due date |
| Payment attempt | `created`, `queued`, `success`, `failed`, `unknown` |
| Subscription | `trial`, `active`, `grace`, `read_only` |

### Payment flow

1. `POST /invoices/:id/payments` requires an `Idempotency-Key`. The amount comes from the invoice, never from the client.
2. Sonnar saves the attempt and commits, then calls PayHero’s [STK push endpoint](https://docs.payhero.co.ke/docs/post-initiate-mpesa-stk-push-request) with Basic authentication. The attempt id is the `external_reference`.
3. A queued reply marks the attempt `queued`. A timeout marks it `unknown`, and Sonnar does not resend.
4. The callback stores the raw event, replies quickly and queues verification.
5. The worker calls `GET /api/v2/transaction-status?reference=...`. It settles only on `SUCCESS` with a matching amount and reference.
6. One transaction marks the attempt successful, the invoice paid and the subscription active.

The database allows one unresolved attempt and one successful attempt per invoice. Repeated callbacks change nothing. A reconciliation job checks `queued` attempts every 5 minutes. `unknown` attempts without a PayHero reference go to manual review, so a slow payment is never charged twice.

PayHero [blocks further pushes after repeated failures](https://docs.payhero.co.ke/docs/post-initiate-mpesa-stk-push-request), per phone and per account. Sonnar allows 3 attempts per invoice per hour and alerts when the account failure rate rises.

I found no documented callback signature, so the callback is treated only as a hint. The status endpoint and callback details come from third-party integrations. Confirm them with a small live payment before launch.

After the due date there is a 7-day grace period, then the account becomes read-only. Sign-in, data export, proof uploads already queued and payment remain available.

## Billing developer tools

These are subcommands of `backend/cmd/billing`, run with `go run ./cmd/billing <command>` from `backend/`.

| Command | What it does | Where it may run |
| --- | --- | --- |
| `mock` | Fake PayHero server with success, failure, timeout, delay, duplicate callback and wrong amount | Local, CI |
| `seed` | Creates test organizations and invoices | Local, CI, staging |
| `invoice --dry-run` | Shows the invoices a billing run would create | All |
| `callback` | Sends a chosen callback to the app | Local, CI, staging |
| `inspect <invoice>` | Shows attempts, events and state changes, with phones masked | All |
| `replay <event>` | Re-runs verification for a stored event | All, audited |
| `reconcile` | Checks unresolved attempts against PayHero | All, audited |

For local work, `internal/devtools` adds `/dev/billing` to run payment scenarios, send callbacks and run billing jobs, and `/dev/payhero` as a fake gateway. These routes are compiled only with the `dev` build tag, so the production binary does not contain them. They settle invoices only through the normal verification flow.

No command or dev route can mark an invoice paid by hand. A manual correction needs a director of the platform team, a reason and an audit entry. The app refuses to start in production if the gateway URL points to the mock.

## Background work and reliability

Jobs are rows in `jobs`, added in the same transaction as the change that needs them. The worker claims them with `FOR UPDATE SKIP LOCKED`, retries safe jobs with backoff and parks repeated failures. STK pushes are never retried automatically.

Scheduled jobs cover hold expiry, monthly invoicing, overdue handling and reconciliation. On shutdown, both processes stop taking new work and finish current work within 30 seconds.

## Security, logging and metrics

- Rate limits apply per IP and per account, with stricter limits on sign-in, reset and payment. Limits are configurable.
- Logs are structured JSON with time, level, request id, organization, route, status and duration. Passwords, tokens, secrets and full phone numbers are never logged, including the callback path.
- One error handler catches unexpected errors, logs them and returns a plain 500.
- Metrics cover requests, latency, status codes, pool use, job backlog, payment outcomes and oldest unresolved payment.
- Caddy is the only public entry. It does not proxy `/internal`, and its logs must not record the webhook secret path. Per-IP rate limits use the client address that Caddy forwards.
- Uploads are checked for type and size. Stored files are private.

## Dashboard and exports

The dashboard shows:

- Counts of faces that are Free, Held, Booked, Awaiting proof and Live today.
- Holds expiring within 24 hours, soonest first.
- The number of proofs awaiting review (`proofs:approve`).
- Subscription state and the latest invoice (`billing:read`).

Face and hold figures need `bookings:read`. A block the user has no permission for is left out.

| Export | Contents |
| --- | --- |
| Availability | Sites and faces for a date range, each face’s state and any hold or booking dates |
| Invoice lines | Tier, rate, floor, cap, faces counted and why each counted |

Exports are read-only, run inside a tenant transaction with `SET LOCAL`, and stay available in `read_only`. CSV cells that start with `=`, `+`, `-` or `@` are escaped so a spreadsheet does not run them as formulas.

## Face states

States are computed from bookings, approved proofs and today’s date in Africa/Nairobi. They are never stored on the face. Sonnar has no sensor and does not see client payments.

| State | Rule |
| --- | --- |
| Held | An unexpired hold covers today |
| Booked | A confirmed booking starts later |
| Awaiting proof | A confirmed campaign is running with no approved photo |
| Live | A confirmed campaign is running with an approved photo |
| Free | None of the above |

Digital faces show slots used out of total. Screens refetch after each action, on focus and every 30 seconds.

An unrecorded booking leaves a sold face showing as free. Sales creates proposals and holds only in Sonnar, and is reminded before a hold expires. A proposed “Report occupied” action, not yet in the first-release scope, would let crews flag artwork on a free face. A person approves every proof because GPS and time can be faked.

## Shared proposal page

A signed-in user with `bookings:write` can turn a proposal into holds with **Convert to Hold**. It uses `POST /bookings`, checks availability again and returns 409 if a face has been taken. The public page has no such action and no e-signature.

A proposal is shared as a link to `/p/[slug]`, with no sign-in. The slug is random and unguessable, and the director or sales user can revoke it.

Each face on the page shows its value alongside its price:

| Figure | Rule |
| --- | --- |
| Campaign impressions | Monthly impressions × campaign days ÷ 30 |
| Media CPM | Media rental ÷ campaign impressions × 1,000 |
| Gross CPM | (Media rental + production + other charges) ÷ campaign impressions × 1,000 |
| Proof record | Number of past campaigns on the face with an approved photo, in the last 12 months |

- A face may store estimated monthly impressions, their source and the date of the estimate. All three are required together, and the page shows the source and date.
- Sonnar does not measure audiences. With no estimate, the page hides impressions and CPM.
- Production and other charges are entered in shillings on each proposal line. CPM is rounded to the nearest shilling.
- Figures are saved when the proposal is created, so a shared link does not change later.
- The proof record shows a count only, never another client’s name or artwork.

For example, KES 180,000 for 600,000 impressions is a CPM of KES 300.

## Inventory screens

Map pins and photo cards open a detail drawer with compact rows for coordinates, facing, dimensions and illumination. A card uses the face’s latest approved proof photo. Availability is always computed.

## Proof of posting

In version 1, proof of posting runs in the Nuxt web app, installable as a PWA, with no separate native app. The phone saves each photo and its details in an offline queue with a client-generated id, so a repeated upload creates one proof. Sonnar records capture time, upload time, GPS position and accuracy. It flags photos more than 100 m from the site for review. Device GPS can be faked, so a person approves each proof.

## Build, test and deploy

- Makefile targets cover run, migrate, seed, test and build. CI runs Go vet, tests, a vulnerability check and build, plus frontend lint, type check, audit and build.
- Dependencies are locked. The build embeds the version shown by the healthcheck.
- Tests use a real PostgreSQL with PostGIS. They cover tenant isolation, booking races, availability and every billing mock scenario.
- The app is Dockerised. One small Go image runs the API, worker or migrations. A second image holds Caddy and the built frontend.
- Production is one Linux VPS running Docker Compose: Caddy (HTTPS, frontend and reverse proxy), API, worker, a one-off migration container and PostgreSQL with PostGIS. Only Caddy publishes ports.
- The database is backed up to storage off the VPS.
- GitHub Actions runs CI on every pull request and push. A passing push to `main` publishes the images to GitHub Container Registry, then deploys over SSH.
- Deployment backs up, pulls the images, migrates, restarts, then checks health. A failed check is rolled back to the previous image when the migration allows it. A restore is tested before launch.

## Acceptance criteria

- One organization cannot read or change another’s data through any endpoint.
- Two simultaneous bookings for one static face and period produce one success and one 409.
- The production build serves no `/dev` routes.
- A trial produces no invoice and no STK push, and the first invoice after it charges no trial days.
- An export contains only the signed-in organization’s data.
- Duplicate, forged or wrong-amount callbacks never mark an invoice paid.
- A lost callback is recovered by reconciliation.
- A photo taken offline uploads once when the phone reconnects.
- Every invoice lists its billable faces, and archiving a face after 7 active days does not remove it.

## Milestones

The API is built and proven on mock data (M1 to M4) before the frontend is built on it (M5 and M6). M7 replaces the mocks with live services. A milestone is done only when its files in `project-structure.txt` are complete and its check passes.

| Milestone | Builds | Done when | Files |
| --- | --- | --- | --- |
| M1 Foundation | Docker dev setup, CI, configuration, all migrations, mock data seed | CI passes, migrations run up and down, `/api/v1/healthcheck` answers | 32 |
| M2 API: identity and inventory | Accounts, roles, sites, faces and import, on seeded mock data | Tenant isolation and auth tests pass; a spreadsheet imports with an error preview | 16 |
| M3 API: sales and proof | Availability, bookings, proposals with CPM, proof endpoints; local storage | Two simultaneous bookings give one success and one 409; a shared link returns its data | 14 |
| M4 API: billing and worker | Invoices, payments, webhook and worker jobs against the fake PayHero | Every mock scenario passes; no forged or wrong-amount callback marks an invoice paid | 10 |
| M5 Frontend: core screens | Sign-in, sites, map, availability, bookings, proposals and team screens, fed by the API | A sales user goes from search to shared link without touching the database | 42 |
| M6 Frontend: proof and billing | Proof capture and review (offline), billing screens | A photo taken offline uploads once; an invoice can be paid against the fake gateway | 12 |
| M7 Go live | VPS deployment, backups, live PayHero and email | A small live payment settles, a restore succeeds and `/dev` routes are absent | 6 |
| **Total** | | | **132** |

## Decisions still needed

- Which PayHero fees, wallet balance rules and settlement times apply to this account?
- What tax invoice (eTIMS) and data protection registration duties apply before charging?
