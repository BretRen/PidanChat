# HTTP API contract

This is the current [route surface](../start/routes.ts). Except for the root probe, paths below are relative to `/api/v1`. Send `Accept: application/json` and use `Content-Type: application/json` for JSON bodies. Authenticated requests use `Authorization: Bearer <access_token>`.

## Account routes

| Method and path                     | Access and input                                                                     | Success                                                                       |
| ----------------------------------- | ------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------- |
| `GET /` at server root              | Public                                                                               | 200 with `{"hello":"world"}`                                                  |
| `GET /password-policy`              | Public                                                                               | 200 with policy in `data`                                                     |
| `POST /auth/signup`                 | Public, throttled. Email, password, passwordConfirmation, optional nullable nickname | 201 with `data.user` and `data.token`                                         |
| `POST /auth/login`                  | Public. Email and password                                                           | 200 with `data.status` equal to `authenticated`, `data.user` and `data.token` |
| `POST /auth/forgot-password` | Public. email | 204 for unknown, throttled and accepted addresses |
| `PUT /auth/reset-password` | Public, throttled. token and newPassword | 204, clears reset tokens and revokes all access tokens |
| `PUT /email-verifications/:token`   | Public. URL-encoded email token from the link                                        | 204                                                                           |
| `GET /account/profile`              | Authenticated                                                                        | 200 with user in `data`                                                       |
| `PUT /account/profile`              | Authenticated. Required email, optional nickname                                     | 200 with user in `data`                                                       |
| `PUT /account/password`             | Authenticated. currentPassword, password and passwordConfirmation                    | 204, revokes all account access tokens                                        |
| `POST /account/email-verifications` | Authenticated. No body                                                               | 204, including throttled or unnecessary resends                               |
| `POST /account/logout`              | Authenticated. No body                                                               | 204, revokes the current token                                                |

[User inputs](../app/validators/user.ts) use lowercased, trimmed email addresses up to 254 characters and trimmed nicknames up to 64. New passwords must match their confirmation and the [policy](../app/validators/password_policy.ts), currently 8–32 characters. Login accepts existing passwords independently of creation policy.

The [user representation](../app/transformers/user_transformer.ts) contains `id`, `nickname`, `email`, `unverifiedEmail`, `initials`, `createdAt` and `updatedAt`. When the pending address equals the current address, activation is pending. A different pending address means a change awaits verification. Submitting the current verified address cancels that change. A null pending address means no change is pending.

Signup allows 10 requests per minute per IP. Login penalizes failed credentials by IP and by IP plus email. Resend has a one-minute cooldown. A successful resend response does not guarantee delivery.

## Workspace routes

All require authentication. List and detail use membership alone. Writes also require account activation. Use the workspace ID in paths. The slug is not a route identifier.

| Method and path          | Actor and input               | Success                                           |
| ------------------------ | ----------------------------- | ------------------------------------------------- |
| `GET /workspaces`        | Current user's memberships    | 200, array in `data`, newest first, no pagination |
| `POST /workspaces`       | Activated user, name and slug | 201, workspace in `data`                          |
| `GET /workspaces/:id`    | Member                        | 200, workspace in `data`                          |
| `PATCH /workspaces/:id`  | Owner or admin, name only     | 200, workspace in `data`                          |
| `DELETE /workspaces/:id` | Owner                         | 204                                               |

The [workspace representation](../app/transformers/workspace_transformer.ts) includes `id`, `name`, `slug`, `ownerId`, `createdAt` and the viewer's `role`. Names are trimmed to 3–50 characters. [Slug validation](../app/validators/workspace.ts) requires 3–48 characters, an initial lowercase ASCII letter, then lowercase letters or digits with optional single internal hyphens. Slugs are globally unique.

## Terra MVP invitations and public chat

| Method and path                                              | Access and input                                                                 | Success                                                                                    |
| ------------------------------------------------------------ | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `POST /workspaces/:workspaceId/invitations`                  | Activated owner or admin, JSON field `email`, 10 requests per minute per inviter | 201 with `data.id`, `email`, `role`, `expiresAt` and one-time `token` in the same envelope |
| `POST /invitations/:token/accept`                            | Authenticated, activated user with the invited address, empty body               | 204 with `X-Workspace-Id` for navigation                                                   |
| `GET /workspaces/:workspaceId/channels`                      | Workspace member                                                                 | 200 with public channels                                                                   |
| `GET /workspaces/:workspaceId/channels/:channelId/messages`  | Activated workspace member, public channel in that workspace                     | 200 with up to 50 messages, oldest first within the window                                 |
| `POST /workspaces/:workspaceId/channels/:channelId/messages` | Same scope, trimmed content of 1–4000 characters                                 | 201 with the message and public sender profile                                             |

The inviter shares the frontend URL `/invites/:token` manually. No email is sent. Keep the token out of analytics and redact invitation paths and login return URLs in proxy logs. The SPA sends a POST only when the invitation page is opened. Signed-out recipients return through login. The recipient must have a verified account.

An unused link expires after seven days. Consuming a fresh link as an existing member preserves the current role. A consumed, expired, mismatched or no-longer-authorized link returns 400. Creation returns 404 for outsiders, 403 for ordinary members, 422 for invalid addresses and 429 for throttling. Missing auth returns 401 and inactive accounts receive 403.

## Client behavior

- Do not parse a 204 response as JSON. Read the success envelope for each operation as shown above.
- On failure, use [apiErrorMessage](../frontend/src/lib/errors.ts). It reads `errors[].message`, then `message`, then falls back to HTTP status. Handle network failures separately.
- Expect 400 for invalid credentials or an invalid or expired email link, 401 for missing or invalid authentication, 403 with `unverified_email` for inactive workspace writes, 404 for inaccessible workspaces, 409 for slug conflicts, 422 for validation and 429 for throttling.
- Recheck the [generated client](../.adonisjs/client/registry/index.ts) and HTTP tests when changing a payload or route name. Document additional endpoints when registered.
