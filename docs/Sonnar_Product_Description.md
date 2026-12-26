# Sonnar: Product Description

*Draft · 25 December 2026*

## Overview

Sonnar is a web system for outdoor advertising owners in Kenya. It keeps every site **booked and provably live**. It replaces the spreadsheets, chat threads and photo folders used to track billboards with one map-based record of each site.

Sonnar targets mid-size and large media owners, from about 50 faces with no upper limit. Each owner’s rates and availability stay private unless they share them.

## Purpose

Help Kenyan billboard and wall wrap owners sell every free face once, and prove that it ran.

## Problem

These are assumptions to test in interviews. I found no Kenya-specific public evidence of how much any of them costs.

- **Double or missed bookings:** availability lives in spreadsheets and chats.
- **Slow proposals:** sales gathers faces, prices and photos by hand.
- **Disputed proof:** photos sit in phones and chat threads, with no clear time or place.

## Solution

| Problem | What Sonnar does |
| --- | --- |
| Double or missed bookings | One live record; the database blocks overlapping bookings |
| Slow proposals | A shared link with price, CPM and proof record |
| Disputed proof | Photos with time and GPS, approved by a person |

## Users

| User | What they do in Sonnar |
| --- | --- |
| Owner or director | Sees occupancy and booked revenue |
| Sales executive | Searches availability and sends proposals |
| Operations manager | Manages sites and field jobs |
| Field crew | Captures proof-of-posting photos on a phone |
| Agency or client | Opens a shared proposal or campaign report, with no account |

## Core features

**Site inventory.** Each site has a map location, its faces, dimensions, format (static or digital), lighting, photos and rate card.

**Availability and bookings.** Availability is calculated from bookings, so nobody updates a status by hand. Sales can place a time-limited hold while a client decides.

**Proposals.** Select sites on the map or by corridor, set dates and prices, then export a PDF or share a link. The link shows each face’s price, estimated impressions, CPM (cost per 1,000 impressions) and proof record, so a buyer can compare faces.

**Proof of posting.** In version 1, crews capture proof in the Nuxt web app, installable as a PWA and usable offline, with no separate native app. Each photo carries time and GPS position, and Sonnar flags those taken far from the site. Approved photos build the client report.

**Dashboard and exports.** Counts of faces by state, expiring holds, proofs to review and billing status. Availability and invoice lines export to CSV or JSON.

## Solution design: sell only what is free

Sonnar gives each face one live **Site Passport**: its bookings and photos. Every screen reads from it, so staff enter a fact once.

1. **Availability.** Sales searches dates and area. Each face shows as free or unavailable, and a held or booked static face cannot be sold again.
2. **Shared proposal link.** Each proposal opens as a web page from its link.
3. **Proof that inspects.** The same field photo proves the campaign ran and records damage, failed lighting or blocked views.
## How Sonnar knows a face’s state

Sonnar knows only what the team records, plus today’s date. It has no sensor on the billboard and does not see the client’s payment. For a campaign from 1 to 31 March:

| Date | What happens | State |
| --- | --- | --- |
| 10 February | Sales places a hold | Held |
| 12 February | The client agrees and sales taps Confirm | Booked |
| 1 March | The campaign starts with no approved photo | Awaiting proof |
| 2 March | The crew uploads a photo and a manager approves it | Live |
| 1 April | The dates have passed | Free |

The main risk is an unrecorded booking, which leaves a sold face showing as free. To reduce it:

- Sales creates proposals and holds only in Sonnar.
- Sonnar reminds the salesperson before a hold expires.
- Crews can report artwork on a face shown as free (proposed “Report occupied” button).

Photo time and GPS can be faked, so a person approves every proof.

## Architecture

| Layer | Choice |
| --- | --- |
| Web app | Nuxt 4 (static build) |
| API and worker | Go |
| Database | PostgreSQL with PostGIS |
| Field app | The same Nuxt app as a PWA, with an offline upload queue |
| Files | S3-compatible object storage for photos and documents |
| Scheduled jobs | Hold expiry, monthly invoicing |
| Billing | PayHero (M-Pesa STK push) |
| Hosting | Docker Compose on a VPS, with Caddy as reverse proxy |
| CI and deployment | GitHub Actions |

Each media owner is a separate tenant. Every tenant-owned row carries an `org_id`, enforced with PostgreSQL row-level security.

## Data model

Main tables: `organizations`, `users`, `sites`, `faces`, `clients`, `bookings`, `proposals`, `proofs`, `invoices`, `payments`.

Site locations use `geography(Point, 4326)` with a GiST index, so distance checks are in metres. For static faces, the database itself blocks double bookings:

```sql
CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE bookings ADD CONSTRAINT no_double_booking
  EXCLUDE USING gist (face_id WITH =, period WITH &&)
  WHERE (status IN ('held', 'confirmed') AND is_static);
```

Here `period` is a `daterange`. Digital faces sell several slots at once, so they need a separate capacity check.

## Billing with PayHero

An STK push needs the customer to approve it on their phone, so Sonnar treats a subscription as a monthly invoice rather than an automatic debit. Sonnar bills only the media owner. It never collects or tracks what the owner’s clients pay.

1. A scheduled job creates the invoice and notifies the customer.
2. The customer clicks **Pay** and confirms the phone number.
3. The server calls `POST https://backend.payhero.co.ke/api/v2/payments` with `amount`, `phone_number`, `channel_id`, `provider: "m-pesa"`, `external_reference` and `callback_url`, using Basic authentication.
4. PayHero replies that the request is queued. The invoice stays unpaid.
5. On callback, the server confirms the result with PayHero’s transaction status API before marking the invoice paid.
6. Unpaid invoices get reminders and a grace period, then the account becomes read-only. No data is deleted.

Payments must be idempotent: one invoice can have several attempts but only one successful settlement. Avoid automatic retries, because [PayHero restricts repeated failed requests](https://docs.payhero.co.ke/docs/post-initiate-mpesa-stk-push-request). API credentials stay on the server.

## Pricing (proposed, untested)

Every owner starts with a 30-day free trial, with no M-Pesa prompt. After it, each billable face costs KES 200 per month, with a floor, and a cap for smaller owners:

| Billable faces | Floor | Cap |
| --- | --- | --- |
| 1 to 30 | KES 5,000 | KES 35,000 |
| 31 to 175 | KES 7,500 | KES 35,000 |
| 176 or more | KES 7,500 | None |

An owner with 100 faces would pay KES 20,000, and one with 300 faces KES 60,000. Users are unlimited, so field crews are never left out.

A billable face is one physical side or screen. Owners import their sites and faces from a spreadsheet, and field photos confirm them. A face is charged if it was active for at least 7 days in the month, or had a booking or proof in it.

## First release

**In:** inventory and map, spreadsheet import of sites and faces, availability, bookings, shared proposal links, proof of posting, PayHero billing.

**Later:** digital screen scheduling, audience estimates, a public marketplace, accounting and tax invoice integration, other East African countries.

## Market size

Tracked out-of-home advertising spend in Kenya was [KSh 6.37 billion in 2025, up from KSh 5.55 billion](https://reelanalytics.net/media-resources/kenya-s-media-landscape-2025-22-decline-in-advertising-spends-the-rise-of-out-of-home-advertising-channel-performance-and-future-outlook). That is what advertisers spend on media, not what owners would pay for software.

I found no reliable count of billboard and wall wrap faces. At KES 200 a face a month, before floors and caps:

| Paying faces (assumed) | Revenue a year |
| --- | --- |
| 1,000 | KES 2.4 million |
| 5,000 | KES 12 million |
| 10,000 | KES 24 million |

Kenya alone is likely a small software market. An acquisition case needs other East African countries or more revenue per face.

## Competition

| Competitor | What it offers, by its own account | Sonnar's intended difference |
| --- | --- | --- |
| Spreadsheets and chats | What owners use today | One record that blocks double bookings |
| [OOHna](https://www.startuplist.africa/startups/oohna) (Kenya, Uganda) | Booking and tracking platform for brands, agencies and owners | A private back office, not a marketplace |
| [BillonBoard](https://billonboard-web.vercel.app/) (Kenya) | Billboard booking with photo proof | Same |
| [Groohve](https://advad.vercel.app/home) | Owner software; top listed plan USD 250 a month | M-Pesa billing and offline proof |
| [Ad Manager Connect](https://admanagerconnect.com/solutions/ooh-media-owners) | Broad owner software, including leases and DOOH | Narrower and simpler |

None of these has been tried hands-on. The local platforms are the closest threat.

## Product development

| Stage | Outcome |
| --- | --- |
| Interviews, before building | Confirm the problem and price with 10 owners |
| M1 to M4 | API working on mock data |
| M5 and M6 | Frontend, offline proof and billing screens |
| M7 | Live on the VPS with real payments |
| 60-day pilot | Three paying owners |

## Sales and distribution

- **Direct, founder-led:** list Nairobi owners, ask for introductions and visit them.
- **Start small:** import one branch or corridor during the free trial.
- **Convert:** show the owner their own inventory and a proposal link.
- **Spread:** agencies see Sonnar through proposal links. Referrals come from pilot owners.

## Team

| Person | Role |
| --- | --- |
| Collins Kimani | Founder and developer (Go, Nuxt); runs Timeframe Solutions; civil engineering student |

**Gap:** someone with relationships among media owners and agencies, as a hire, partner or adviser.

## Metrics

**60-day pilot**

- Three owners pay.
- Each loads at least 80% of its faces.
- Sales can produce a proposal in under 10 minutes.

**Ongoing**

| Area | Measure |
| --- | --- |
| Revenue | Monthly recurring revenue, billable faces |
| Retention | Owners lost each month, trial-to-paid rate |
| Risk | Largest owner's share of revenue |
| Value | Proposals turned into holds, campaigns with approved proof |

## Exit path: acquisition

The goal is a company that a larger firm would want to buy and could take over without its founder. What to build towards:

| A buyer will look for | What Sonnar does about it |
| --- | --- |
| Recurring revenue | Monthly billing, with revenue, churn and billable faces tracked from the first customer |
| Customers who stay | Inventory, bookings and proof history kept in one place, with data export always available |
| No heavy dependence on one customer | Watch each owner’s share of revenue, especially large ones |
| Clear ownership | The company, not a person, owns the code, domain, name and service accounts; every contributor assigns their work to it |
| Transferable contracts | Customer terms allow assignment if the company is sold |
| Clean data handling | Tenant isolation, audit log and data protection registration |
| Easy handover | Tests, documentation, Docker deployment and no knowledge held by one person |
| Room to grow | Other East African countries, after Kenya is proven |

Large owners may also ask for single sign-on, branch-level permissions, an API and accounting integration. Build these when a paying customer needs them.

## Open questions

- In the first 10 interviews, what did each owner last lose money on, and how much?
- Is the name Sonnar clear to use? It is also a long-standing Zeiss lens name, so run a trademark search.
