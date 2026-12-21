# Realtime delivery plan

**Planned.** There is no live message transport in the current API. The first implementation should use HTTP for durable changes and AdonisJS Transmit for server-sent events. Validate the installed server and client APIs before choosing a subscription mechanism.

## Delivery contract

1. Authorize the HTTP operation against the active membership and channel. Enforce posting policy and archive state.
2. In one transaction allocate the channel sequence and persist the message. Commit before emitting any event. A rollback must produce no delivery.
3. Emit the minimum event needed for authorized clients to refresh their state. Use stable resource IDs and message sequences. Deduplicate messages by ID and order them by channel sequence.
4. Treat the database as authoritative. On reconnect, reauthorize, subscribe and reconcile through HTTP. Merge overlapping live and historical results. Recover from a missed broadcast even if no subsequent event arrives.

Message sequences order new messages. They cannot by themselves reveal edits or deletions to older messages. For the first version, refresh the visible history window on reconnect. Define revision tracking or a change feed before promising fully synchronized offline history.

## Proposed audiences

| Subscription              | Intended traffic                                | Required checks                                           |
| ------------------------- | ----------------------------------------------- | --------------------------------------------------------- |
| `users/:userId`           | Account-specific notifications                  | Authenticated user matches the destination                |
| `workspaces/:workspaceId` | Workspace updates and allowed membership events | Active membership, payload visible to the entire audience |
| `channels/:channelId`     | Message changes, typing and channel updates     | Active workspace membership and current channel access    |

Never include private channel names, message bodies or direct-message membership in workspace-wide events. Public channel discovery is separate from permission to read messages.

## Release conditions

- Verify authentication with the existing bearer-token client and the actual Transmit version. Never place access tokens in subscription URLs.
- Verify that access can be revoked on every connected instance after logout, suspension, removal and private channel changes. An initial subscription check is insufficient. If direct revocation cannot be guaranteed, restrict fan-out to reauthorized per-user recipients or send non-sensitive hints and require authorized HTTP reads.
- Test removal with a live connection open, including reconnect and stale client state. Verify that later events cannot reveal protected content. Include duplicate, reordered and missed delivery tests.
- Add Redis Pub/Sub only for multi-instance coordination. It provides ephemeral distribution. Recovery always uses durable data.

## Unread state

Store `last_message_seq` on the channel and `last_read_seq` on channel membership. Advance the read cursor monotonically within the visible sequence range. A newer sequence is a candidate unread indicator. Sequence differences are approximate when history is restricted, messages are deleted or replies are hidden. Do not create a receipt row per message and reader.
