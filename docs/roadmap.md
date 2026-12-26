# PidanChat v0

The feat/go-pocketbase worktree is isolated from main. This is a candidate for evaluation. No production cutover or remote tag is implied.

| Stage | Implementation and evidence |
| --- | --- |
| G0 | Isolated development branch. |
| G1 | PocketBase plus embedded SvelteKit. Browser smoke opened direct SPA paths. |
| G2 | Native account SDK. HTTP tests exercise signup, verification, login, reset and invalidation. Email normalization on registration and email change is covered by TestAccountLifecycle. External SMTP delivery remains a deployment check. |
| G3 | Active workspace membership, custom roles, scoped assignment and grant union. HTTP tests cover cross-workspace denial. |
| G4 | Invites, redemption, revocation, member removal and rejoin. Verified loss of inviter grants. |
| G5 | Public channels, persisted history and post-commit SSE notifications. Two isolated browser sessions exchanged a message. |
| G6 | Dashboard, settings, role editor, invitation links and chat on the embedded frontend. |
| G7 | [Fresh database](database.md) with native PocketBase collections. |
| G8 | [Release workflow](deployment.md), local binaries and optional Docker packaging. Remote CI and non-Linux runtimes still require verification. |

## History pagination

The chat view loads older pages on scroll and fills gaps after reconnect. A headless browser check with simulated responses verified scroll anchoring, a 112-message gap, retry, ordered history and channel switching.

## PocketBase collections

Native record IDs, date fields, relation cascades and message subscriptions are the v0 baseline. Breaking schema changes may require a new data directory.

Next decisions include transfer of ownership, private channel membership, message editing, unread state, moderation, delivery scale and backup policy.
