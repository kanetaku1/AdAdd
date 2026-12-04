# ADR-0008: Hosting — Cloudflare Tunnel on a Persistent Server

## Status

Accepted — 2026-12-04

Supersedes the "not decided" hosting in ADR-0002.

---

## Context

ADR-0002 left the production deployment undecided. The infrastructure team has confirmed that the festival committee operates a 24/7 server that already hosts other committee services via Docker containers exposed through Cloudflare Tunnel with a fixed URL under the `nutfes` domain.

AdAdd can follow the same pattern: all services run as Docker containers on the shared server, and Cloudflare Tunnel publishes the web app at a fixed URL (e.g. `adadd.nutfes`).

Until now, `compose.production.yml` contained only MySQL and the Go API. The Next.js frontend had no Dockerfile and was not part of the production Compose file.

---

## Decision

### All three services run in one Docker Compose project

`compose.production.yml` contains:

| Service | Image | Exposed to |
| ------- | ----- | ---------- |
| `mysql` | `mysql:8.4` | Only `api` (Compose network) |
| `api` | Built from `apps/api/Dockerfile` | Only `web` (Compose network, `127.0.0.1:8080`) |
| `web` | Built from `apps/web/Dockerfile` (new) | `127.0.0.1:3000` for the Cloudflare Tunnel |

### Cloudflare Tunnel connects to the web container

The `cloudflared` daemon runs on the host (not inside Docker Compose) and connects to `http://localhost:3000`. This is consistent with how other committee services are hosted.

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

Browser → Cloudflare Tunnel → `web` → `/api/proxy` → `api` → `mysql`.

The browser never calls the Go API directly. All API requests go through the Next.js BFF proxy (`/api/proxy`), which attaches the session JWT server-side (spec/frontend.md#Login). The Go API listens only on `127.0.0.1:8080`.

### Next.js runs in standalone mode

The `apps/web/Dockerfile` builds Next.js with `output: "standalone"` (a self-contained Node.js server), producing a small production image without `node_modules`.

### Cloudflare Tunnel configuration

The Cloudflare Tunnel token is stored in `.env.production` (gitignored). The `cloudflared` service on the host is configured to route `adadd.nutfes` to `http://localhost:3000`.

Setup is managed by the infrastructure team using the same pattern as other committee services.

### HTTPS

Cloudflare terminates TLS. The connection between Cloudflare and the server goes through the tunnel (encrypted). Inside the server, container-to-container traffic is plaintext over the Docker network, which is acceptable for a single-host deployment.

The session cookie is `Secure`, which requires HTTPS from the browser's perspective. Cloudflare provides this.

---

## Reasons

### Consistency with existing infrastructure

The festival committee already operates services this way. Using the same pattern reduces the operational knowledge required for handover.

### Single-host simplicity

All three services on one machine, managed by one `docker compose` command. No orchestrator, no cloud provider dependency beyond Cloudflare (which the committee already uses).

### Security

- MySQL has no published port — only the API reaches it over the Compose network.
- The Go API listens on `127.0.0.1:8080` — only the web container and local tools reach it.
- The web app listens on `127.0.0.1:3000` — only the Cloudflare Tunnel reaches it.
- No service is exposed to the network directly.

### Handover

A new administrator needs only: (1) Docker Compose, (2) `.env.production`, (3) the Cloudflare Tunnel token. The rest is `docker compose up -d --build`.

---

## Consequences

- `apps/web/Dockerfile` is created with a multi-stage build (dependencies → build → standalone runner).
- `apps/web/next.config.ts` gains `output: "standalone"`.
- `compose.production.yml` gains the `web` service.
- `.env.production.example` gains `NEXT_PUBLIC_API_BASE_URL` (points to `http://api:8080` inside the Compose network), `GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET` for the web app, and `APP_ORIGIN`.
- `spec/architecture.md` Infrastructure section is updated to reflect the decided hosting.
- `spec/operations.md` gains deployment, restart, log inspection, and troubleshooting procedures.
- ADR-0002 remains as historical context; this ADR supersedes its "not decided" hosting section.
