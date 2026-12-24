# PidanChat roadmap

**Baseline reviewed on 2026-12-23.** This snapshot includes work in the checkout. An implementation may still be uncommitted. The first product milestone is a two-person conversation that survives refresh and reconnect.

## Current baseline

| Area          | Implemented                                                                                                                                                                       | Outstanding                                                                                    |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------- |
| Account API   | [Signup, login, verification, profile, password and logout](api.md)                                                                                                               | Verify [password recovery](api.md) (POST request, PUT reset), including revocation on email changes                                                        |
| Account UI    | [Login and registration](../frontend/src/routes), email verification, [resend with cooldown recovery](../frontend/src/lib/components/ResendVerificationEmailAlert.svelte), [profile page](../frontend/src/routes/profile/+page.svelte) with settings edit and password change, avatar menu and logout | Verify the recovery UI against the PUT reset endpoint                                                                |
| Workspace API | [CRUD](../app/controllers/workspaces_controller.ts), membership filtering, owner/admin checks, default general channel, [HTTP tests](../tests/functional/workspaces.spec.ts)      | Member administration, invitation management, ownership transfer and centralized authorization |
| Workspace UI  | [Dashboard](../frontend/src/routes/dashboard/+page.svelte) list and creation, [rename and owner-only delete confirmation](../frontend/src/lib/components/WorkspaceActions.svelte) | Workspace settings screens (member administration follows P3)                                 |
| Chat          | [Public channel chat](api.md), five-second foreground polling, [copyable invites](../frontend/src/lib/components/WorkspaceInvite.svelte)                                          | Dedicated channel membership, history pagination, live delivery and revocation                 |

## Terra MVP

The invitation and public chat slice shipped ahead of the full P3, C1, M1 and R1 designs. It uses fixed roles, SQLite and foreground polling. Invitees need an existing verified account. Manual link sharing replaces email delivery. Revocation UI, private channels and Transmit remain planned.

## Delivery order

Each row describes a work item with a stable ID. Sequence reflects dependencies. Rows marked planned require a separate implementation request.

| ID  | State       | Work and dependency                                                               | Evidence required to close                                                                                                                                                |
| --- | ----------- | --------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D1  | Planned     | Rehearse [PostgreSQL migration](database.md) after approval                       | Fresh install, sample import and restore succeed. Dedicated test database passes account and workspace tests. SQLite source retained                                      |
| P1  | Planned     | Validate [member-based authorization](authorization.md) before choosing the pivot | Demonstrate NanoID assignment, tenant isolation, grant revocation and supported pivot writes. Record the chosen schema and package versions                               |
| P2  | Planned     | Migrate membership and roles after D1 and P1                                      | Compare legacy and new permissions, resolve owner mismatches, pass cross-tenant and privilege tests and preserve HTTP response shapes                                     |
| P3  | Planned     | Member management, invitations and transfer after P2                              | A verified invitee joins exactly once. Expired invitations fail. Removal revokes access. Ownership stays unique through concurrent changes                                |
| C1  | Planned     | Channel membership and workspace screen after P3                                  | Owner and invitee can enter general. Existing data is mapped. Public discovery, private access, archive and restore have HTTP coverage                                    |
| M1  | Planned     | Durable messaging after C1                                                        | Two users can send, edit their own messages and load ordered history. Concurrent sends have distinct sequences. Cursor pagination survives inserts                        |
| R1  | Planned     | [Live delivery and unread state](realtime.md) after M1                            | Two sessions receive committed messages, reconnect without gaps or duplicates, advance read cursors and lose access immediately after revocation                          |

**MVP walkthrough.** Create a workspace, invite a second verified user, open general in both sessions and exchange messages. Disconnect one client, send more messages and reconnect. Confirm ordered history after refresh. Remove one participant and confirm both HTTP and live access stop.

## Later work

- Add direct and group conversations, threads, reactions, mentions, attachments and notifications in separate slices. Resolve existing topics before adding thread storage.
- Before public rollout, review recovery, rate limits, authorization tests, backups, audit needs and operational monitoring. Measure capacity against the [design target](architecture.md).
- Introduce multi-instance delivery and cache invalidation when scaling requires them. Re-run revocation and recovery checks across instances.

## Keeping this file current

1. Give each new item a stable ID, dependency, scope and observable acceptance condition. Split work that cannot be verified independently.
2. Use **Planned**, **In progress**, **Blocked** or **Done**. For blocked items record the unresolved decision and the condition for resuming. Change status only when supported by the checkout and verification evidence.
3. When closing an item, move it to the delivery log, link the relevant tests or recorded checks, update the baseline and revise the affected guide. Keep the ID so dependent work remains traceable.
4. Update the review date when reconciling the baseline. Keep the [agent instructions](../AGENTS.md) focused on durable rules.

## Delivery log

| ID   | Date       | State | Evidence                                                                                                                                                                                   |
| ---- | ---------- | ----- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| A1   | 2026-12-23 | Done  | [Profile page](../frontend/src/routes/profile/+page.svelte) saves nickname and email through the existing account API, warns on password change and signs the user out after the 204 that revokes all tokens. [Resend](../frontend/src/lib/components/ResendVerificationEmailAlert.svelte) recovers after the 60-second cooldown and network failure. Verify-email refreshes the layout profile. passwordConfirmation now only checks the match, dropping duplicated policy errors. 33 Japa tests, typecheck, lint, svelte-check and prettier passed in the CI node container. Profile save, resend cooldown and change-password flows were exercised during development against the running dev server. |
| W1   | 2026-12-21 | Done  | [Workspace HTTP tests](../tests/functional/workspaces.spec.ts) cover role-scoped rename and deletion, failure-preserving writes and an activated owner retaining write access with a pending email change. [WorkspaceActions](../frontend/src/lib/components/WorkspaceActions.svelte) hides member controls. 33 Japa tests, typecheck, lint and svelte-check passed in the CI node container. |
| INV1 | 2026-12-20 | Done  | [Invitation HTTP tests](../tests/functional/workspace_invitations.spec.ts) and two isolated browser sessions verified creation, login return, automatic membership and chat after refresh. |
| SPA1 | 2026-12-20 | Done  | Static SPA configuration and client navigation. Frontend check and static build passed. See [deployment checks](../frontend/README.md).                                                    |
| DOC1 | 2026-12-20 | Done  | Project guidance added alongside the existing Flow blocks. [Architecture](architecture.md) links the design guides and verification workflow                                               |
| OPS1 | 2026-12-20 | Done  | [Local Compose deployment](deployment.md). Both images built. Isolated SQLite migration, SPA fallback (200), profile (401) and password policy (200) passed. Public distribution pending review. |
| CI1 | 2026-12-20 | Verified | [Pipeline setup](deployment.md#forgejo-actions). Local Docker checks, 32 Japa tests, both image builds and isolated deployment passed. Node container CI and local release packaging verified. Remote CI passed on v0.1.3. Production rollout remains optional. |
| CI2 | 2026-12-20 | Verified | Version tags publish API and web before Release. Local script simulation and pinned Compose checks passed. Anonymous image manifests and release checksums verified on v0.1.3. |
| CI3 | 2026-12-20 | Verified | Route images exclusively to chatroom-images (the label at that time; renamed to pidanchat-images on 2026-12-23). Dedicated image runner published v0.1.2 and v0.1.3. |
| DEMO1 | 2026-12-20 | Local smoke passed | [Hourly demo](../deploy/demo/README.md) initially tested on v0.1.2. Both accounts exchanged messages. API restart invalidated the session and restored the initial chat. Server timer installation pending. |
