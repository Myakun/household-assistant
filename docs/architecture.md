# System architecture

How the services of Household Assistant fit together. The internals of a service are described 
in its own `docs/architecture.md`.

## Overview

```
            Browser: web/ (React SPA)
                      │
              Reverse proxy
      ┌───────────────┼───────────────┐
      ▼               ▼               ▼
  identity          tutor          recipes
  /api/auth       /api/tutor     /api/recipes
      │               │               │
      ▼               ▼               ▼
 identity DB       tutor DB       recipes DB
```

Each service covers one domain, owns its database, and may use its own language. The services share only the user's identity.

## Services

| Service | Language | Owns | Prefix | Status |
|---|---|---|---|---|
| `identity` | Go | users, households, login | `/api/auth` | in progress |
| `tutor` | Go | texts, attempts, errors, vocabulary | `/api/tutor` | planned |
| `recipes` | ? | recipes | `/api/recipes` | planned |

## Identity

- `identity` is the only service that knows passwords and issues tokens.
- It signs short-lived JWTs with a private key and publishes the public keys at `/api/auth/.well-known/jwks.json`.
- Claims: `sub` (user id), `household_id`, `role`, `exp`.
- Other services verify the signature locally and trust the claims. They do not call `identity` on each request.
- Other services store user and household IDs only, never user data.

## Communication

| From → To | How |
|---|---|
| Browser → service | REST + JSON through the proxy |
| Service → service | Events. Synchronous calls are avoided |
| Service → its helper | Direct API call with a timeout |

A helper is a service that does one computation for a domain service and holds no domain data.
It is never reachable from the browser.

## Service contract

Every service provides:

- `openapi.yaml`, the source of truth for its API
- `GET /healthz` (process alive) and `GET /readyz` (dependencies reachable)
- A Dockerfile and an entry in `docker-compose.yml`
- Configuration from environment variables
- JSON logs to stdout
- Its own `AGENTS.md` and `docs/architecture.md`

## Data

- One database per service. A service has credentials for its own only.
- IDs are UUIDv7 and are the only data shared between services.
- Timestamps are stored in UTC.

## Decisions

Each gets an ADR in `docs/decisions/`.

| # | Decision | Reason |
|---|---|---|
| 1 | One service per domain, any language | Domains barely overlap; polyglot portfolio |
| 2 | Separate `identity`, JWT verified locally | One login, no per-request dependency |
| 3 | No shared database | Services stay replaceable |
| 4 | Monorepo | One checkout, one compose file |
| 5 | React SPA behind a plain reverse proxy | Routing by path prefix is enough |
