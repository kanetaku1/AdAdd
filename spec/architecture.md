# System Architecture

## Purpose

This document defines the overall system architecture of AdAdd.

It describes how the Frontend, Backend, Database, and External Services
work together to support the Sponsorship business.

This document does not describe business rules.
Business rules are defined in `spec/business.md` and `spec/domain.md`.

Related decisions: `spec/decisions/0001-backend-language-framework.md`, `spec/decisions/0002-deployment.md`, `spec/decisions/0008-hosting-cloudflare-tunnel.md`

---

# Overview

```text
                 ┌───────────────────┐
                 │      Browser       │
                 └─────────┬─────────┘
                           │
                           ▼
                 ┌───────────────────┐
                 │   apps/web         │
                 │   Next.js          │
                 │   TypeScript       │
                 └─────────┬─────────┘
                           │ HTTP (REST)
                           ▼
                 ┌───────────────────┐
                 │   apps/api         │
                 │   Go / Echo        │
                 └─────────┬─────────┘
                           │ GORM
                           ▼
                 ┌───────────────────┐
                 │   MySQL            │
                 └───────────────────┘

apps/api also integrates with:

  Google Drive    (Advertisement file storage — metadata only)
  Google Forms    (Contract input method — not source of truth)
  Google Groups   (Email distribution — content not stored)
  Slack           (Assignee notification — outbound only, content not stored)
```

MySQL is always the Single Source of Truth.
Google Workspace services support existing operational workflows and never replace MySQL.

---

# Backend Architecture

## Tech Stack

* Language: Go
* Web Framework: Echo
* ORM: GORM
* Database: MySQL
* Local Development: Docker Compose

See `spec/backend.md` for layering and directory conventions.

## Responsibilities

* Owns all business logic.
* Exposes REST APIs as defined in `spec/api.md`.
* Persists domain state to MySQL via GORM.
* Stores only metadata/references for Google Drive files, not the files themselves.

Business logic must never live in the Frontend.

---

# Frontend Architecture

## Tech Stack

* Next.js
* TypeScript
* Tailwind CSS
* shadcn/ui
* @react-pdf/renderer — client-side generation of Invoice/Receipt PDFs (FR-015, UC-17, UC-10). No server-side PDF service exists; documents are rendered in the browser from data already fetched from `apps/api` and downloaded locally. The Japanese font (Noto Sans JP, OFL-licensed) is bundled locally under `apps/web/public/fonts/` rather than fetched from a remote URL at render time — this proved more reliable than depending on an external font host.

## Responsibilities

* Presents business state retrieved from `apps/api`.
* Contains no business logic (see `spec/development.md` Frontend Development Rules).
* Renders Invoice/Receipt PDFs from existing Contract/Payment/Company/Year data for on-demand download (FR-015). The issuer information and bank transfer account come from the Year, not from constants in the frontend source (Issue #170). The receipt's seal image stays a static file under `apps/web/public/images/` (Issue #176, the user's decision). This is presentation, not business logic — no new business rules are computed, only existing fields formatted into a document.

## Session-scoped reference lists

The frontend does not use a data-fetching library (React Query, SWR). Lists that several screens read — Users (`GET /users`), and per-Year Advisor Assignments, Sponsorship Menus, and across-year SponsorshipContent — live in React Context for the tab session (`UsersProvider`, `YearCatalogProvider`), same pattern as the active Year (`ActiveYearProvider`). Each list is fetched lazily on first use, not on app mount.

`GET /users` is Administrator-only. A 403 is treated as an empty list so non-admin screens still load. Mutations write through the shared state; ConfirmedSponsorship create/edit on Company Detail invalidates the across-year SponsorshipContent cache because that list's DTO is not the same shape as the sponsorship-scoped rows.

Per-company records (the Company itself, its CompanyMaster, ConfirmedSponsorship, sponsorship-scoped SponsorshipContent, Payment, and Activity Log) stay on the screen that owns them and are refetched when that company's sponsorship data changes.

---

# Database

* MySQL is the Single Source of Truth.
* Schema is derived from `spec/database.md` (ER design) and `spec/model.md`.
* Schema changes are managed through migrations (see `spec/development.md` Database Development Rules).
* Google Sheets are only used for import/export and legacy workflow support, never as primary storage.

---

# Time Zone

AdAdd is used in Japan. Every date and timestamp is in **Japan Standard Time (JST, Asia/Tokyo)**, whatever the time zone of the server, the MySQL server, or the browser (Issue #160).

| Kind | Examples | Rule |
| ---- | -------- | ---- |
| Business date | Contract date, invoice issued date and payment deadline, receipt issued date and payment date | The calendar day in JST. "Today" is today in JST. |
| Timestamp | `created_at`, `updated_at`, `confirmed_at`, `assigned_at`, `submitted_at`, Activity Log `createdAt` | Stored as the JST wall clock and shown in JST. |

* A business date is a `DATE` column and a `YYYY-MM-DD` string in the API.
* A timestamp is a `DATETIME` column holding the JST wall clock, so a value read directly from MySQL (or exported) is already Japan time. The API connects to MySQL with `loc=Asia/Tokyo` and the session `time_zone` `+09:00`, so the values Go writes and the `CURRENT_TIMESTAMP` defaults MySQL writes are both JST. The API returns timestamps as ISO-8601 with the `+09:00` offset.
* When a business date is derived from a timestamp, it is the JST day of that timestamp. The receipt's payment date is the JST day of the Payment's `confirmedAt`.
* The API computes a default business date (the contract date when none is sent) as today in JST. The web app computes business dates (form defaults, invoice and receipt dates, the payment deadline = invoice issued date + 14 days) with one shared JST function, never with `Date.toISOString()`, which is UTC.
* Timestamps written before this rule (Issue #160) may be UTC. They are not converted.

---

# Infrastructure

## Local Development

Docker Compose (`docker-compose.yml`) runs the services required for local development:

* `mysql` — MySQL 8.4
* `api` — apps/api (Go/Echo)

The frontend (`apps/web`) runs outside Docker with `npm run dev` during development.

## Production

Decided in `spec/decisions/0008-hosting-cloudflare-tunnel.md`. Supersedes ADR-0002's "not decided" hosting.

All three services run in one Docker Compose project (`compose.production.yml`, project name `adadd-prod`):

```text
Internet
  │
  ▼
Cloudflare Tunnel (adadd.nutfes)
  │
  ▼  http://localhost:3000
┌──────────────────────────────────────────┐
│  Docker Compose (adadd-prod)              │
│                                           │
│  ┌────────────┐      ┌────────────┐      │
│  │ web (:3000) │─────▶│ api (:8080) │      │
│  │ Next.js     │      │ Go/Echo    │      │
│  │ standalone  │      └─────┬──────┘      │
│  └────────────┘            │              │
│                       ┌────▼─────┐        │
│                       │  mysql   │        │
│                       │ (:3306)  │        │
│                       └──────────┘        │
└──────────────────────────────────────────┘
```

* `cloudflared` runs on the host (not in Docker) and tunnels `adadd.nutfes` to `http://localhost:3000`.
* The browser never calls the Go API directly. All API requests go through the Next.js BFF proxy (`/api/proxy`), which attaches the session JWT server-side.
* MySQL has no published port. The API listens on `127.0.0.1:8080`. The web app listens on `127.0.0.1:3000`.
* Cloudflare terminates TLS. The session cookie is `Secure`, which requires HTTPS from the browser's perspective.

The production MySQL is dumped daily and uploaded, encrypted with rclone `crypt`, to a restricted folder in the festival's Google Shared Drive. See `spec/decisions/0005-production-database-backup.md` and `spec/operations.md#Backup`.

## Configuration

Environment-specific configuration (database connection, server port, etc.)
is provided through `.env` files and read by `apps/api` at startup.

Secrets are never committed to the repository.

---

# External Services

| Service        | Purpose                                   | System Responsibility            |
|----------------|--------------------------------------------|-----------------------------------|
| Google Drive   | Advertisement file storage                 | Upload and trash through the dedicated account; store metadata and Drive reference only (`PATCH /sponsorship-contents/{id}/production`, `POST /sponsorship-contents/{id}/drive-upload`) |
| Google Forms   | Contract input method                      | None — members transcribe into AdAdd; MySQL is the source of truth. Automatic import is a Future Extension |
| Google Groups  | Email distribution for sponsorship contacts | None — email content is not stored |
| Slack          | Assignee notification when sponsorship progress becomes Confirmed (UC-16, FR-014) | Send notifications only — Slack is never read from, and message content is not stored |

The system does not send email or create advertisements — these remain manual or external processes. It does generate Invoice/Receipt PDFs on demand (FR-015), but does not send them.

---

# Out of Scope

The following are explicitly not part of this architecture:

* Email delivery infrastructure
* Advertisement creation tooling
* AI assistant integration
* Accounting / banking integration
