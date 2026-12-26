# PocketBase data

Start v0 with an empty data directory. The default is `pidan_data` under the working directory. Override it with `--dir`. The server runs the [account migration](../migrations/001_accounts.go) and [chat migration](../migrations/002_chat.go) at startup. Create a superuser and configure the public URL and SMTP. The dashboard lists users and nine chat collections.

Use PocketBase record IDs, UTC date fields and automatic creation timestamps. Optional dates and single relations use the empty string. Message history uses the channel, topic, creation time and ID index. Workspace and role deletion goes through PocketBase to apply relation cascades.

Breaking builds may require a fresh database. Stop the server before archiving the complete data directory with its matching binary. Start a fresh directory separately. Restore the matching pair to roll back. The application does not import or convert older databases.
