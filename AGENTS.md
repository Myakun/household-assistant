# AGENTS.md

Root entry point for AI coding agents and new contributors. Rules for a single service live in that service's 
own `AGENTS.md`. When working inside `services/<name>/`, read that file too.

## Project

Household Assistant is a family assistant made of independent modules. Each module is its own service with its 
own database and may use its own language. One React app is the frontend for all.

## Current stage

Only `services/identity` is being built: register, login, JWT with refresh, JWKS endpoint, households with members.

## Repo layout

```
household-assistant/
├── services/
│   └── identity/         # Go: users, households, login
├── web/                  # React + Vite SPA (not started)
├── docs/
│   ├── architecture.md   # how services fit together
│   └── decisions/        # ADRs
├── docker-compose.yml
└── .env.example
```

## Services

| Service | Language | Owns | Status |
|---|---|---|---|
| `identity` | Go | users, households, login | in progress |
| `tutor` | Go | texts, attempts, errors, vocabulary | planned |
| `recipes` | ? | recipes | planned |

## Run everything

```bash
cp .env.example .env
docker compose up -d
```

Build, test, and lint commands are per service. See its `AGENTS.md`.

## Rules between services

- A service owns its data. No service reads or writes another service's database.
- Services talk only through APIs or events.
- A service imports nothing from a sibling folder.
- Only `identity` issues JWTs. Other services verify the signature.
- Every service has `openapi.yaml`, `/healthz`, `/readyz`, a Dockerfile, its own `AGENTS.md` and `docs/architecture.md`.

Changing one of these needs an ADR in `docs/decisions/` first.

## Working rules

- Plan first. Wait for approval before changes that touch more than one service or add a new one.
- One concern per PR. No direct commits to `main`.
- Ask before adding a dependency.
- No secrets in commits. Configuration comes from `.env` (gitignored).

## Where to look

- System architecture: `docs/architecture.md`
- Decisions: `docs/decisions/`
- A service: `services/<name>/AGENTS.md`

## Personal instructions

At the beginning of every conversation, before responding:
 - Check whether AGENTS.local.md exists in the project root. 
 - If it exists, read it completely. 
 - Apply its instructions throughout the conversation.

These are mandatory personal working preferences.