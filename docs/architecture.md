# Architecture

PidanChat runs one Go process. PocketBase 0.42.1 owns authentication, email templates, the admin dashboard, the SSE broker and SQLite connections. The SvelteKit SPA uses the PocketBase JS SDK for accounts and realtime, and the versioned [chat API](api.md) for business operations. Go embeds the static build including the _app directory.

[Chat tables](../migrations/schema.sql) are ordinary SQLite tables in the PocketBase data database. Only Go routes expose them. PocketBase collection rules cover records managed by the built-in APIs. Custom routes check [authorization](authorization.md) explicitly. The subscription hook checks membership before registering a chat topic.

Use [the source build steps](../README.md#build-from-source), then run:

```sh
go mod verify
go vet ./...
go test ./...
pnpm --dir frontend run check
pnpm --dir frontend run lint
git diff --check
```

Go HTTP tests use a temporary application per test. No development database is required. Test the binary with two separate browser profiles. Verify invitation, posting, refresh, revocation and denied requests. Capacity and multi-node delivery have not been validated.
