# Authorization

Only users from the users collection can access chat routes. Resolve active membership by authenticated user ID and workspace ID. Scope every nested lookup to the same workspace. Re-evaluate membership and effective grants in the transaction performing the mutation. No process-wide permission cache is used.

Ownership comes only from workspaces.owner_id. The active owner manages roles and assignments and may delete the workspace. Admin and Member are immutable workspace-local defaults. Member grants messages.send. Admin additionally grants workspace.update and members.invite. Custom grants combine by union. members.remove excludes self, owner and, for non-owners, Admin targets. channels.manage allows public channel creation. messages.manage is reserved. The role label is display-only.

The invitation claim, inviter recheck, membership transition and role assignment commit together. Active members retain their roles. Suspended recipients cannot join. Removed and departed members return with only Member. Removal revokes outstanding invitations for the email and inviter and clears channel memberships. Access to private channels is disabled.

The users collection denies listing and deletion by regular users. View and update are self-scoped. Chat tables have no generic collection API. The realtime subscribe hook and delivery checks complement HTTP access control.
