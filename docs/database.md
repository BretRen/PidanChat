# Offline migration from AdonisJS

Use a consistent SQLite backup of the source with all AdonisJS account and workspace migrations applied. Stop writers for the final snapshot. Never copy a live WAL database by copying only its main file. Rehearse with disposable directories and configure SMTP before cutover.

```sh
sqlite3 /path/to/tmp/db.sqlite3 ".backup '/path/to/snapshot.sqlite3'"
./pidanchat import-adonis /path/to/snapshot.sqlite3 --dir=./pb_data_new
./pidanchat serve --dir=./pb_data_new --http=127.0.0.1:8090
```

The [importer](../internal/chat/import.go) opens the snapshot read-only and requires an empty target. Schema setup runs first. Data import uses one transaction. Failure leaves the source untouched. Fix conflicts in a separate snapshot before retrying.

- Users receive new PocketBase IDs and random passwords. All chat references are remapped. Current verified email is retained, pending changes are discarded, and account timestamps restart. Users must request a password reset. Never distribute the snapshot.
- Workspace, membership, role, channel, topic and message IDs are preserved. On a legacy schema, fixed roles seed equivalent assignments. On a P2 schema the pivot is authoritative. Reconcile missing assignments before import. The importer refuses missing active owners or missing defaults. Message order follows legacy creation time and ID.
- Existing sessions, grants from obsolete role labels on P2, password reset links, outstanding invitations and email tokens are excluded. Send new invitations after cutover. Private channels and topic records are stored but unavailable in the UI.

Compare row counts for users, workspaces, members, channels and messages. Check assignments and run `PRAGMA foreign_key_check` in the destination. Exercise reset, login, cross-workspace denial, history and realtime before switching the proxy. Retain the original checkout and database. To roll back before new writes, switch the proxy back. After new writes, pause traffic and reconcile changes first. There is no automatic reverse import.
