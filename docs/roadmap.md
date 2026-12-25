# Go migration status

The feat/go-pocketbase worktree is isolated from main. This is a candidate for evaluation. No production cutover or remote tag is implied.

| Stage | Implementation and evidence |
| --- | --- |
| G0 | Separate branch from 04a3172. AdonisJS and local edits remain in the original checkout. |
| G1 | PocketBase plus embedded SvelteKit. Browser smoke opened direct SPA paths. |
| G2 | Native account SDK. HTTP tests exercise signup, verification, login, reset and invalidation. External SMTP delivery remains a deployment check. |
| G3 | Active workspace membership, custom roles, scoped assignment and grant union. HTTP tests cover cross-workspace denial. |
| G4 | Invites, redemption, revocation, member removal and rejoin. Verified loss of inviter grants. |
| G5 | Public channels, persisted history and post-commit SSE notifications. Two isolated browser sessions exchanged a message. |
| G6 | Dashboard, settings, role editor, invitation links and chat on the embedded frontend. |
| G7 | [Offline importer](database.md) exercised with a disposable AdonisJS snapshot. Rehearse actual cutover separately. |
| G8 | [Release workflow](deployment.md), local binaries and optional Docker packaging. Remote CI and non-Linux runtimes still require verification. |

Next decisions include transfer of ownership, private channel membership, offline history beyond the latest window, message editing, unread state, moderation, delivery scale and backup policy. The original AdonisJS roadmap remains available in main.
