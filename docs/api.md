# HTTP API

Authentication is a breaking change from AdonisJS. Use the [PocketBase users SDK](../frontend/src/lib/pb.ts) for registration, password login, email verification, password recovery, email changes and profile edits. Existing AdonisJS tokens and /api/v1/auth routes are unsupported. The client uses a new PocketBase session. Sign out rotates the account token key across devices.

Go routes use /api/v1 with an Authorization bearer token. Successful JSON responses wrap data. Mutations returning 204 have no body. See [route registration](../internal/chat/api.go).

- GET /account/profile, POST /account/logout
- GET and POST /workspaces, GET, PATCH and DELETE /workspaces/{ws}
- POST /invitations/{token}/accept returns X-Workspace-Id on 204. Links expire after seven days. Only creation discloses the link secret.

The following endpoints are relative to /workspaces/{ws}.

| Resource | Operations |
| --- | --- |
| /roles | GET, POST with name and permissions |
| /roles/{role} | PATCH and DELETE for custom roles |
| /members | GET up to 100 active members per page. Pass the last membership ID as after. |
| /members/{member} | DELETE removes a member |
| /members/{member}/roles/{role} | PUT and DELETE update one assignment |
| /invitations | GET latest 100 pending invitations, POST with email |
| /invitations/{invitation} | DELETE revokes the link |
| /channels | GET public channels, POST with name |
| /channels/{channel}/messages | GET latest 50 in ascending sequence, optional exclusive before cursor. POST with content. |

Authentication failures return 401. Inaccessible scopes return 404. Denied actions return 403 or 404 for protected operations. Expect 400 for invalid invite claims, 409 for duplicate slugs, 422 for invalid chat input and 429 for throttling. Native account requests use PocketBase error formats.
