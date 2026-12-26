# Sonnar: System Design

Scope: multi-tenant back office for Kenyan owners of billboards and wall wraps. The schema is in `db.dbml`. Digital faces are not modelled.

# Part 1: High-level design

## Goals

| Quality | Target in version 1 |
| --- | --- |
| Correctness | No double booking, no cross-tenant access, no false "paid" |
| Simplicity | One repository, one database, one VPS |
| Offline | Proof photos captured without a network upload once |
| Recovery | Off-server backups and a tested restore |

The design assumes tens of owners and at most a few thousand faces each. It is not load tested.

## Context

```mermaid
flowchart LR
  staff[Director, sales, operations] --> S[Sonnar]
  crew[Field crew phone] --> S
  buyer[Agency or client] -->|proposal link| S
  S -->|STK push, status| PH[PayHero]
  PH -->|callback| S
  S --> Mail[Email provider]
  S --> Store[S3-compatible storage]
  crew -->|signed upload| Store
```

## Containers

```mermaid
flowchart TB
  B[Browser or PWA] -->|HTTPS| C[Caddy: TLS, static Nuxt, proxy]
  C -->|/api| A[Go API]
  A --> DB[(PostgreSQL + PostGIS)]
  W[Go worker] --> DB
  A -->|STK push| PH[PayHero]
  W -->|status check| PH
  W --> M[Email]
  A -->|sign URLs| S3[Object storage]
```

| Container | Responsibility |
| --- | --- |
| Caddy | TLS, serves the built frontend, forwards `/api`, never exposes `/internal` |
| Go API | Requests, authorisation, business rules |
| Go worker | Email, hold expiry, invoicing, verification, reconciliation |
| PostgreSQL | All state, including the job queue |
| Object storage | Proof photos, private |

## Key decisions

| Decision | Why | Cost |
| --- | --- | --- |
| Monolith, n-tier | One team, shared transactions | API and worker release together |
| Job table, no message broker | A job commits with the change that needs it | Polling load on the database |
| Database enforces booking and payment rules | Holds under races and bugs | Logic in SQL migrations |
| Static Nuxt build | No Node server in production | No per-proposal link previews |
| Single VPS | Low cost | One point of failure |

# Part 2: Low-level design

## Layers

```text
handler      decode, validate, authorise, encode
service      rules; opens the transaction; takes Clock, Mailer, Gateway interfaces
store        SQL only; every method takes pgx.Tx
integration  payhero, email, storage
```

Each layer calls only the one below it. Services also call integrations, never while a database transaction is open.

## Request pipeline

`request id → rate limit → session → Origin check (writes) → permission → subscription → handler`

In `read_only`, writes return 403 except sign-in, sign-out, password reset, payment and proof upload. A proof captured before the account became read-only is accepted.

Rate limits are held in memory, which is enough for one API instance.

## Tenancy

1. Every tenant transaction starts with `SELECT set_config('app.org_id', $1, true)`.
2. Forced row-level security filters on that value. No value means no rows.
3. Some lookups happen before the organization is known. They use narrow `SECURITY DEFINER` functions owned by a role with `BYPASSRLS`, which the app role cannot assume.

| Function | Used by |
| --- | --- |
| `session_lookup(hash)`, `user_for_login(email)` | Sign-in and every request |
| `token_lookup(hash)`, `invitation_lookup(hash)` | Activation, reset, registration |
| `proposal_org(slug)` | Shared page |
| `record_payment_event(hash, payload)` | PayHero callback |
| `org_ids()` | Worker schedules |

## Constraints and RLS

These go in the migrations on top of the tables in `db.dbml`.

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- One face, one holder for any date
ALTER TABLE bookings ADD CONSTRAINT no_double_booking
  EXCLUDE USING gist (face_id WITH =, period WITH &&)
  WHERE (status IN ('held', 'confirmed'));

ALTER TABLE bookings
  ADD CONSTRAINT period_valid CHECK (NOT isempty(period)
    AND NOT lower_inf(period) AND NOT upper_inf(period)),
  ADD CONSTRAINT hold_has_expiry CHECK (status <> 'held' OR hold_expires_at IS NOT NULL);

ALTER TABLE faces ADD CONSTRAINT impressions_complete CHECK (
  num_nulls(monthly_impressions, impressions_source, impressions_date) IN (0, 3)
  AND (monthly_impressions IS NULL OR monthly_impressions > 0));

-- Payments: one open attempt and one success per invoice
CREATE UNIQUE INDEX one_unresolved_attempt ON payment_attempts (invoice_id)
  WHERE status IN ('created', 'queued', 'unknown');
CREATE UNIQUE INDEX one_successful_attempt ON payment_attempts (invoice_id)
  WHERE status = 'success';

CREATE UNIQUE INDEX one_invoice_per_month ON invoices (org_id, period_month)
  WHERE status <> 'void';

-- Repeat for every tenant table
ALTER TABLE bookings ENABLE ROW LEVEL SECURITY;
ALTER TABLE bookings FORCE ROW LEVEL SECURITY;
CREATE POLICY tenant ON bookings
  USING (org_id = nullif(current_setting('app.org_id', true), '')::uuid)
  WITH CHECK (org_id = nullif(current_setting('app.org_id', true), '')::uuid);
```

`organizations` uses `id` in its policy. `permissions` and `jobs` have no policy. Job payloads hold ids only.

## Permissions

| Permission | Director | Sales | Operations | Field crew |
| --- | --- | --- | --- | --- |
| `users:manage` | Yes | | | |
| `sites:read` | Yes | Yes | Yes | Yes |
| `sites:write` | Yes | | Yes | |
| `bookings:read`, `bookings:write` | Yes | Yes | | |
| `proposals:write` | Yes | Yes | | |
| `proofs:write` | Yes | | | Yes |
| `proofs:approve` | Yes | | Yes | |
| `billing:read`, `billing:pay` | Yes | | | |

Field crew find the campaign to photograph from the site detail, which returns each face's running booking id and dates, with no client or price.

## API

Routes, status codes and error shape follow the technical specification. Writes to versioned records use `UPDATE ... WHERE id = $1 AND version = $2`; no row means 409.

## Bookings

```mermaid
stateDiagram-v2
  [*] --> held
  held --> confirmed
  held --> cancelled
  held --> expired: hold time passes
  confirmed --> cancelled
```

```mermaid
sequenceDiagram
  participant U as Sales
  participant A as API
  participant D as Database
  U->>A: POST /bookings
  A->>D: BEGIN, set org
  A->>D: expire old holds on this face
  A->>D: INSERT booking (held, now + 48h)
  alt dates overlap
    D-->>A: error 23P01
    A-->>U: 409 face_unavailable
  else free
    A->>D: audit, COMMIT
    A-->>U: 201
  end
```

Convert to Hold runs this once per proposal face in one transaction. Any clash rolls back all of them and names the face. Confirming an expired hold returns 409.

Availability for a range `$1`:

```sql
SELECT f.id, f.code,
  NOT EXISTS (
    SELECT 1 FROM bookings b
    WHERE b.face_id = f.id AND b.period && $1::daterange
      AND (b.status = 'confirmed'
        OR (b.status = 'held' AND b.hold_expires_at > $2))
  ) AS free
FROM faces f
WHERE f.archived_at IS NULL;
```

`$2` is the current time from the injected clock.

Face state today, first match wins: Live, Awaiting proof, Held, Booked, Free.

## Proposals and CPM

At creation, each item stores a snapshot, so the public page reads no live figures.

- Campaign impressions = monthly impressions × days ÷ 30
- Media CPM = media × 1,000 ÷ campaign impressions
- Gross CPM = (media + production + other) × 1,000 ÷ campaign impressions

Use integer arithmetic and round half up once, at the end. Without impressions, omit both CPMs. A revoked or unknown slug returns 404.

## Proof of posting

```mermaid
sequenceDiagram
  participant P as Phone
  participant A as API
  participant S as Storage
  P->>P: save photo, GPS, time, client_uuid in IndexedDB
  P->>A: POST /uploads (when online)
  A-->>P: signed URL, key under the org prefix
  P->>S: PUT photo
  P->>A: POST /proofs
  A->>S: check object exists, type, size
  A->>A: insert, on conflict (org_id, client_uuid) return existing
  A-->>P: proof
  P->>P: remove from queue
```

`distance_m` is `ST_Distance` from the site. Above 100 m sets `flagged`. A person approves or rejects every proof.

## Payments

```mermaid
stateDiagram-v2
  [*] --> created
  created --> queued: PayHero accepts
  created --> unknown: timeout or crash
  created --> failed: rejected
  queued --> success: status confirms
  queued --> failed
  unknown --> success: verified
  unknown --> failed: verified or manual review
```

```mermaid
sequenceDiagram
  participant U as Director
  participant A as API
  participant D as Database
  participant P as PayHero
  participant W as Worker
  U->>A: POST /invoices/:id/payments + Idempotency-Key
  A->>D: insert attempt, COMMIT
  A->>P: STK push
  A->>D: queued (or unknown), COMMIT
  P->>A: callback
  A->>D: store event and job, COMMIT
  A-->>P: 200
  W->>P: transaction-status
  W->>D: attempt success, invoice paid, subscription active
```

- The same key returns the first attempt. A second open attempt returns 409.
- At most 3 attempts per invoice per hour.
- Settle only on `SUCCESS` with a matching amount and reference.
- A stuck `created` attempt is moved to `unknown` by reconciliation. It is never resent.

PayHero's status and callback details still need a live test.

## Billing run

Runs monthly for the previous month, once per organization.

1. Skip if still in trial.
2. Count only the part of the month after `trial_ends_at`.
3. A face is billable if it was active for 7 or more days, or had a confirmed booking or a proof.
4. With no billable faces, stop.
5. Tier by count: 1 to 30, 31 to 175, 176 or more.
6. `amount = max(floor, count × rate)`, then apply the cap if the tier has one.
7. Insert the invoice and lines in one transaction. The unique index makes a rerun harmless.

```mermaid
stateDiagram-v2
  [*] --> trial
  trial --> active: trial ends
  active --> grace: invoice past due
  grace --> read_only: 7 days
  grace --> active: all overdue paid
  read_only --> active: all overdue paid
```

## Jobs

The worker claims work with:

```sql
UPDATE jobs SET locked_at = now(), attempts = attempts + 1
WHERE id = (
  SELECT id FROM jobs
  WHERE done_at IS NULL AND failed_at IS NULL AND run_at <= now()
    AND (locked_at IS NULL OR locked_at < now() - interval '5 minutes')
  ORDER BY run_at
  FOR UPDATE SKIP LOCKED
  LIMIT 1)
RETURNING *;
```

| Job | When |
| --- | --- |
| Send email | On demand |
| Hold reminder, hold expiry | Every 15 minutes |
| Verify payment | On callback |
| Reconcile | Every 5 minutes |
| Overdue and trial reminders | Daily |
| Invoicing | Monthly |

Jobs must be safe to run twice, because a stale lock is reclaimed.

## Operations

- **Security:** Argon2id, hashed tokens and sessions, HttpOnly Secure SameSite cookie, private bucket, masked phones, no secrets in logs.
- **Observability:** structured logs with request id; metrics for latency, errors, pool use, job backlog and oldest unresolved payment.
- **Failure handling:** database down returns 500 and the worker retries; PayHero timeout becomes `unknown`; storage or network down leaves proofs queued on the phone.
- **Deployment:** back up, pull, migrate, restart, health check. Stop within 30 seconds.

## Verification

| Requirement | Test |
| --- | --- |
| Tenant isolation | Every endpoint with another organization's id returns 404 |
| No double booking | Two concurrent holds: one 201, one 409 |
| Payments | Each fake PayHero scenario, including forged and repeated callbacks |
| Offline proof | The same `client_uuid` twice creates one row |
| Trial | No invoice, no STK push, no trial days charged |

## Open items

- PayHero fees, settlement times and callback format.
- eTIMS and data protection duties before charging.
- Recovery time and data-loss targets, which set the backup frequency.
