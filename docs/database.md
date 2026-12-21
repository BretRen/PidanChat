# Data model and migration plan

## Current SQLite schema

Use the [Lucid configuration](../config/database.ts), [migrations](../database/migrations) and [generated schema](../database/schema.ts) to verify the actual database. Application entities use 21-character NanoIDs. Keep schema changes in migrations.

| Table                                                            | Current relationship or constraint                                                                                         |
| ---------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| `users`                                                          | Global account with unique email and optional pending email                                                                |
| `auth_access_tokens`, `email_verification_tokens`, `rate_limits` | Authentication, email verification and throttling                                                                          |
| `workspaces`                                                     | Unique slug up to 48 characters. Owner references a user                                                                   |
| `workspace_members`                                              | Unique workspace and user pair, fixed role and join time                                                                   |
| `workspace_invitations`                                          | Email-bound member grant with unique SHA-256 token hash, expiry, acceptance time and creator membership ID in `created_by` |
| `channels`                                                       | Unique workspace and name pair, privacy flag, creator references a user                                                    |
| `channel_members`                                                | Unique channel and user pair                                                                                               |
| `topics`                                                         | Unique channel and title pair, creator and archive flag                                                                    |
| `messages`                                                       | Channel, optional topic, sender referencing a user, text content and creation time                                         |

Creating a workspace also creates the owner membership and the general channel. It does not create a channel membership. Public chat currently checks workspace membership. Invitations do not create channel membership records.

## Proposed PostgreSQL transition

Keep this work separate from changing authorization. PostgreSQL 17 in Docker Compose is the proposed development target. The current project uses SQLite. No database switch is implied by this guide.

1. Review existing migrations for dialect differences, especially timestamps, indexes, cascade behavior and token IDs. The [email token ID migration](../database/migrations/1797663168724_change_email_verification_tokens_id_to_nanoid.ts) rebuilds its table. Never replay that step against populated tokens without a data preservation decision.
2. After approval, provision independent development and test databases, add the driver and validate configuration. Keep credentials out of tracked files. Confirm the test runner cannot target development data.
3. Rehearse a clean migration and a representative import separately. Verify primary keys, references, ownership, pending emails, timestamps and row counts. Exercise auth, workspace CRUD and rollback on a disposable copy.
4. Before cutover, back up SQLite, verify restore, pause writes and reconcile the final import. Retain the source until acceptance. If writes have resumed on PostgreSQL, reconcile those changes before any rollback.

## Proposed membership schema

Retain existing primary keys and foreign keys unless a transition explicitly changes them. Apply [ownership and access rules](authorization.md) in the same transaction as membership changes.

| Table                    | Proposed additions or changes                                                                                                          |
| ------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
| `workspace_members`      | Add status, creation and update times. Keep unique workspace and user. Add unique workspace and membership ID for composite references |
| `workspace_roles`        | ID, workspace, stable key, display name, permission JSON, system flag, timestamps. Unique workspace/key and workspace/ID pairs         |
| `workspace_member_roles` | Workspace, membership, role and assignment time. Unique membership/role pair                                                           |
| `workspace_invitations`  | Extend the MVP table with revocation and tenant-scoped role references when member administration ships                                |

Reference both membership and role through composite foreign keys including workspace ID. Verify that Plus Permissions can populate the pivot before adopting this layout. Apply the same tenant check to invitation references.

Backfill active status, compare owner IDs with owner roles and resolve inconsistencies before changing permissions. Seed default roles and map existing assignments. Compare old and new decisions for every role. Switch reads and writes together and retain a rollback path. Remove the legacy role column in a later migration only after consumers have moved. Review user deletion cascades before retaining departed memberships for attribution.

## Proposed channel and message changes

- Evolve `is_private` into a channel type for public, private, direct and group direct conversations. Use posting policy for announcements. Prefer archive and restore. Defer direct-channel uniqueness design until that feature starts.
- Map channel membership from user ID to workspace membership through the channel's workspace. Add workspace ID and enforce tenant-matching foreign keys to both parents. Keep channel and membership unique. Backfill general membership and resolve missing matches before requiring it.
- Map message senders through the same workspace. Preserve attribution when members leave. Require any topic, thread root and reply target to belong to the message's channel. Decide how existing topics map to threads before changing stored data.
- Add a channel counter and unique `(channel_id, seq)`. Allocate the next sequence and insert the message in the same transaction. Backfill historical rows deterministically by creation time and ID. Use sequence cursors for history and recovery.
- Track a monotonic last-read sequence per channel membership. Validate bounds and visibility. See [delivery and unread semantics](realtime.md).

Create extension tables only when their consuming feature is scheduled. Do not pre-create reactions, attachments, notifications or audit storage.
