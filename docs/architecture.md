# PidanChat architecture

PidanChat is a team chat application for small and medium-sized organizations. A workspace is the tenant boundary. The first end-to-end milestone is two people joining the same workspace, exchanging messages in `general`, and seeing the same history after refreshing.

The design target is 2,000 members and 500 active users per workspace. Capacity has not been measured. Define the activity window, concurrent connections, message rate, fan-out and latency targets before claiming support.

## What runs today

| Area          | Current implementation                                                                                    | Planned change                                                          |
| ------------- | --------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
| Web           | SvelteKit, TypeScript, Tailwind CSS and DaisyUI in [frontend](../frontend/package.json)                   | Finish dashboard actions and build workspace and account screens        |
| API           | Node.js, AdonisJS 7, Auth access tokens, VineJS, Lucid 22 and Japa in [the root package](../package.json) | Keep one modular monolith                                               |
| Accounts      | Persona, Mail, Edge templates, SMTP and Limiter                                                           | Complete account settings in the UI                                     |
| Authorization | Membership queries and fixed roles in [WorkspacesController](../app/controllers/workspaces_controller.ts) | Validate Bouncer and Plus Permissions on workspace members              |
| Persistence   | SQLite via better-sqlite3, application-generated NanoIDs                                                  | Evaluate PostgreSQL 17 with Docker Compose and a separate test database |
| Delivery      | HTTP requests and account email                                                                           | HTTP writes, Transmit SSE and later Redis for multiple instances        |

The Flow harness guides development. A harness document alone does not establish that its package is installed. Check the manifests, lockfiles and actual configuration before planning an integration.

## Web deployment

[The frontend](../frontend/README.md) builds as a static SPA. AdonisJS is the only application backend. Route API traffic before applying the SPA fallback. Browser loaders run on the client and must not hold server secrets.

## Boundaries and request flow

1. [Routes](../start/routes.ts) select middleware and the controller action. The API identifies the user through the configured guard.
2. Validate client input with VineJS. Resolve workspace membership and query the target within the tenant. Apply the [authorization rules](authorization.md) to the action and resource.
3. Keep model relationships and record behavior in Lucid models. A multi-record workflow owns its transaction. Keep simple actions local and use a named service for substantial business workflows.
4. Serialize the result through a transformer or return an empty success response as specified in the [HTTP contract](api.md). Schedule email and publish live changes only after commit.
5. SvelteKit renders server results. Hiding a button is a convenience. The API enforces each action independently.

Keep feature code within the existing AdonisJS directories. There is no current need for a repository layer, event sourcing, CQRS or separate services. Evolve boundaries when a concrete workload or ownership problem justifies it.

## Decisions and open questions

- The account is global. [Membership](authorization.md) determines who the user is inside a workspace. A channel adds a second access boundary.
- Preserve the current 21-character IDs and API URLs across the [database transition](database.md). A database change and an authorization change should be independently reversible.
- Prefer workspace-specific role definitions if the package integration supports the required constraints. Validate this before choosing the final schema.
- Keep existing topics until the product chooses how they coexist with message threads. Prefer threads for replies. Do not introduce a second conversation hierarchy without a migration decision.
- Treat [realtime delivery](realtime.md) as a view of committed data. Channel authorization and revocation are launch requirements.

## Verification

Run only checks relevant to the change, from the repository root. Check [test configuration](../.env.test) and the effective database connection first. The test harness migrates and truncates data.

| Scope                           | Commands                                                                                      |
| ------------------------------- | --------------------------------------------------------------------------------------------- |
| API types and style             | `pnpm run typecheck`, `pnpm run lint`                                                         |
| HTTP and model behavior         | `node ace test`                                                                               |
| Route or generated type changes | `node ace codegen`, then `node ace list:routes` and the API checks                            |
| Web                             | `pnpm --dir frontend run check`, `pnpm --dir frontend run lint`                               |
| Documentation                   | Check local links, compare contracts with source, inspect the diff and run `git diff --check` |

Use the [roadmap](roadmap.md) for the order of work and acceptance evidence. Keep branch-specific progress there instead of copying a changing task list into agent instructions.
