# ChatRoom API

An API-only AdonisJS v7 backend for a workspace chat application. The SvelteKit frontend lives in
`frontend/` and is developed and deployed independently.

## What is implemented

- AdonisJS v7 API starter kit (token authentication, CORS, SQLite, Lucid ORM).
- Lucid models and migrations for:
  - `users`, `auth_access_tokens`
  - `workspaces`, `workspace_members`
  - `channels`, `channel_members`
  - `topics`
  - `messages`
- Application-side nanoid IDs for every application table, including membership tables and access
  tokens.
- `nickname` on users instead of `full_name`; when a nickname is omitted during signup, the model
  generates a nanoid default.
- Model relationships, hooks, indexes, and foreign keys for the Workspace → Channel → Topic →
  Message hierarchy.
- A small model test covering ID generation and the entity relationships.

## Not implemented (by design)

- No business controllers, services, or routes for workspaces, channels, topics, or messages.
- No SSE/Transmit implementation.
- No AdonisJS Plus packages, Flow, or feature packs.
- No frontend API integration, forms, or auth flow; the frontend is still a static SvelteKit shell.

The stock API starter routes remain under `/api/v1/auth` and `/api/v1/account`.

## IDs and user naming

All application tables use `string(21)` primary keys generated with nano ID. Models set
`selfAssignPrimaryKey = true` and fill missing IDs in a `beforeCreate` hook. The default login
token table has its own nanoid id as well; `NanoidDbAccessTokensProvider` supplies that id because
the Adonis access-token provider normally relies on the database to generate it.

`users.full_name` was replaced with `users.nickname` (max 64 characters). Signup accepts an
optional nickname; when it is absent or null, `User` fills it with a 21-character nanoid. The user
id is also generated the same way.

Framework-managed tables such as the Adonis migration bookkeeping tables keep their framework
defaults.

## Requirements

- Node.js 24 or newer (AdonisJS v7 requirement)
- pnpm

## Setup

```bash
pnpm install
cp .env.example .env
node ace generate:key
node ace migration:run
pnpm dev
```

The API listens on <http://localhost:3333> by default. The frontend has its own package and lockfile:

```bash
cd frontend
pnpm install
pnpm dev
```

Vite proxies `/api` to the API on port 3333.

CORS uses the starter defaults: any origin is allowed in development, while production starts
with an empty allowlist. Configure the production origins in `config/cors.ts` before deploying the
separate frontend.

Useful commands:

```bash
pnpm typecheck
pnpm lint
pnpm test
node ace migration:status
node ace schema:generate
```

## Schema notes

- Channel names are unique per workspace; topic titles are unique per channel.
- `workspace_members` and `channel_members` use unique `(parent_id, user_id)` constraints instead
  of composite primary keys, because each row has its own nanoid id.
- `channel_members` is only needed for private channels. Public channels rely on workspace
  membership.
- Deleting a user, channel, or topic is restricted while rows owned by that user/channel/topic
  still exist. Deleting a workspace or channel cascades to the rows it owns.
- Messages have an optional `topic_id`. A service creating a topic message must verify that the
  topic belongs to the same channel; the foreign key alone cannot express that rule.
- The database schema is generated from migrations into `database/schema.ts`; do not edit that file
  by hand. Run `node ace migration:run` or `node ace schema:generate` after schema changes.

## Frontend license

The landing page and shell in `frontend/` are a modified derivative of
[Pdnode/shorturl](https://git.pdnode.com/Pdnode/shorturl). That frontend remains licensed under
AGPL-3.0; see `frontend/LICENSE` and `frontend/NOTICE.md`.
