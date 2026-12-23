# Workspace authorization

## Enforced today

[Routes](../start/routes.ts) require authentication for all workspace endpoints. Only creation, rename and deletion also use [verifiedAccount](../app/middleware/verified_account_middleware.ts). Persona treats an account as inactive when its pending address equals its current address. An activated account with a different pending address retains access.

[WorkspaceMember](../app/models/workspace_member.ts) links a user and a workspace with a single role. [WorkspacesController](../app/controllers/workspaces_controller.ts) scopes the list and detail to members, permits owner and admin renames, and permits deletion by the owner role. Inaccessible workspaces return 404. Creation writes the workspace, owner membership and general channel together.

The current owner is represented twice, by `workspaces.owner_id` and by a membership role. Activated owners and admins can create email-bound member links. Acceptance claims the unused invitation and establishes membership in one transaction. The invitation must still have an authorized creator in the same workspace. Public channels currently use workspace membership. There are no member administration routes yet. Bouncer and Plus Permissions are planned dependencies. The following design is a proposal.

## Target authorization flow

1. Authenticate the user. Apply account activation rules for the route. Creating a workspace has no pre-existing membership.
2. For an existing workspace, resolve the actor by workspace ID and authenticated user ID. Require active membership. Scope collection queries before returning results.
3. Resolve every target member, role, invitation, channel or message inside the same tenant. For nested resources verify the parent relationship too.
4. Check the relevant grant through Plus Permissions and the resource conditions through Bouncer. Deny by default. A permission to manage a workspace never implies access to private conversations.
5. Recheck mutable membership, ownership and target conditions inside critical write transactions. Serialize competing ownership changes. Preserve 404 for inaccessible workspace resources.
6. After commit, invalidate affected grants and revoke access to future deliveries. See [realtime](realtime.md).

## Proposed role boundaries

| Action                                                       | Owner          | Admin | Member |
| ------------------------------------------------------------ | -------------- | ----- | ------ |
| View workspace and list active members                       | Yes            | Yes   | Yes    |
| Rename workspace, invite members, list or revoke invitations | Yes            | Yes   | No     |
| Remove or suspend an ordinary member                         | Yes            | Yes   | No     |
| Manage admins or assign privileged roles                     | Yes            | No    | No     |
| Transfer ownership or delete workspace                       | Yes            | No    | No     |
| Leave voluntarily                                            | After transfer | Yes   | Yes    |

Use `workspaces.owner_id` as the sole ownership authority after migration. Keep the API's owner label. Ordinary role assignment cannot confer ownership. Transfer to another active member in one transaction. Reject self-promotion, grants beyond the actor's authority, suspension or removal of the owner and departure by an owner who has not transferred ownership. Decide the former owner's resulting role explicitly.

Proposed membership states are `active`, `suspended`, `left` and `removed`. Preserve historical attribution. Rejoining must not restore old elevated roles or private channel access automatically. An invitation cannot override a suspension.

## Package integration checkpoint

The official [team permissions example](https://plus.adonisjs.com/docs/packages/permissions/team-permissions) shares roles across teams. PidanChat proposes per-workspace roles. Verify the installed types and exercise a real assignment before committing to the [proposed pivot](database.md).

- Evaluate `withRoles` on WorkspaceMember and `withPermissions` on WorkspaceRole. Keep account authentication on User.
- Use the package's permission registry and generated abilities. Bind workspace checks to the resolved member. The request's default Bouncer identity is the authenticated user. See [Bouncer](https://docs.adonisjs.com/guides/auth/authorization) and [access checks](https://plus.adonisjs.com/docs/packages/permissions/access).
- Verify string IDs, scoped role lookup, pivot key mapping, extra workspace fields, transaction support and permission refresh after changes. If unsupported, compare fixed shared roles with a supported tenant-scoped assignment design before changing the schema.
- Start with the permissions exercised by actual routes. Keep ownership checks explicit. Avoid personal grant overrides, custom channel overrides and a second RBAC implementation.

## Invitations and channels

Start with email-bound invitations. Store a token hash, expiry, inviter, workspace and permitted role. Accept once, using the authenticated account's verified address. In one transaction check invitation validity and current grants, establish membership, assign the permitted role, join general and mark the invitation accepted. Send notifications after commit.

Allow discovery of public channels by workspace members. Require channel membership to read and post in the MVP. Restrict private channels and direct conversations to participants, including names and membership metadata. Start with fixed channel roles of owner, manager and member. Restrict edits to the author even when moderators can delete messages.

## Required evidence for rollout

Exercise HTTP requests with one user in two workspaces with different roles, a non-member, a suspended member and an inactive account. Cover cross-workspace role and target IDs, self-promotion, owner protection, competing transfers, reused or revoked invitations and removal during an active subscription. Test collection filtering as well as single-resource denial. Add cases alongside the feature they protect.
