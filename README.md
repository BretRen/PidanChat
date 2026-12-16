# ChatRoomDotnet

A workspace chat application built with ASP.NET Core 11, EF Core + SQLite, ASP.NET Identity,
SignalR, and a SvelteKit + Tailwind CSS + DaisyUI frontend.

The domain model follows a `Workspace → Channel → Topic (optional) → Message` hierarchy.
The current implementation includes the schema, workspace creation/list/detail endpoints, and a
static frontend skeleton. Channel, Topic, and Message business logic plus the real-time chat UI are
left as the next implementation step.

## Run the backend

```bash
dotnet tool restore
dotnet ef database update
dotnet run --launch-profile http
```

The API listens on <http://localhost:5161>. Identity endpoints are mounted under `/api/auth`; the
workspace endpoints are under `/api/workspaces`. See [Docs/ARCHITECTURE.md](Docs/ARCHITECTURE.md)
for the model, permission rules, API examples, and the recommended Channel/Topic/Message
implementation order.

## Run the frontend

```bash
cd frontend
pnpm install
pnpm dev
```

Open <http://localhost:5173>. Vite proxies `/api` and `/hubs` to the backend on port 5161.

## Frontend license notice

The landing page and shell in `frontend/` are a modified derivative of
[Pdnode/shorturl](https://git.pdnode.com/Pdnode/shorturl). That frontend remains licensed under
AGPL-3.0; see `frontend/LICENSE` and `frontend/NOTICE.md`. Auth, data fetching, profile editing, and
theme persistence from the original have been intentionally removed.
