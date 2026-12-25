# PidanChat

A self-hosted team chat server. A single Go executable includes PocketBase, the SvelteKit client and SQLite migrations. Run one instance per data directory.

## Run

Download the executable for your platform and check it against the release SHA256SUMS. On Linux amd64:

```sh
chmod +x pidanchat-linux-amd64
./pidanchat-linux-amd64 serve --http=127.0.0.1:8090 --dir=./pb_data
```

Visit http://127.0.0.1:8090. Follow the local PocketBase installer instructions to create a superuser. In the dashboard at /_/ set the public application URL, sender and SMTP before inviting users. On a local test instance you can verify a test user in the dashboard. Use HTTPS and restrict dashboard access before exposing the server. Configure the proxy to stream /api/realtime and redact invitation paths and verification query strings from logs.

**Existing AdonisJS installation?** Use the [offline migration guide](docs/database.md). Keep the source database and application for rollback. This branch changes the authentication API. Passwords, active sessions and invitation links do not transfer.

## Build from source

Use Go 1.27.3 or later, Node 24+ and pnpm 12. The embedded assets must exist before compiling the root package.

```sh
pnpm --dir frontend install --frozen-lockfile
pnpm --dir frontend run build
go test ./...
go build -o pidanchat .
./pidanchat serve --dir=./pb_data
```

For development, start the server and run `pnpm --dir frontend run dev` in another terminal. For containers use `docker compose up --build`. See [operations](docs/deployment.md), [architecture](docs/architecture.md) and [status](docs/roadmap.md).

## Features

- Registration, email verification, password recovery and account settings
- Workspaces, email-bound invitation links, multi-role permissions and member removal
- Public channels, persistent messages and live refresh on both clients

The [frontend notice](frontend/NOTICE.md) and [license](LICENSE) apply. When distributing a binary or operating a modified network service, provide access to the corresponding source.
