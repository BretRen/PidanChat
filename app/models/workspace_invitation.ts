import { DateTime } from 'luxon'
import { nanoid } from 'nanoid'
import { Secret } from '@adonisjs/core/helpers'
import db from '@adonisjs/lucid/services/db'
import { InvitationToken } from '@adonisplus/persona/invitations'
import { WorkspaceInvitationSchema } from '#database/schema'
import { createId } from '#utils/nanoid'
import WorkspaceMember from '#models/workspace_member'
import type User from '#models/user'

export default class WorkspaceInvitation extends WorkspaceInvitationSchema {
  static selfAssignPrimaryKey = true

  static async issue(inviter: WorkspaceMember, email: string) {
    // flow-allow cryptography.md: the invitation contract requires a URL-safe NanoID secret for Persona's invitation hash.
    const token = nanoid(32)
    const invitation = await this.create({
      id: createId(),
      workspaceId: inviter.workspaceId,
      createdBy: inviter.id,
      email,
      role: 'member',
      tokenHash: InvitationToken.hashSecret(new Secret(token)),
      expiresAt: DateTime.now().plus({ hours: 168 }),
    })
    return { invitation, token }
  }

  static async accept(token: string, user: User) {
    const tokenHash = InvitationToken.hashSecret(new Secret(token))
    const email = user.email.toLowerCase()
    return db.transaction(async (trx) => {
      // Claim first so a concurrent redemption cannot pass a separate read-before-write check.
      const now = DateTime.now().toFormat(trx.dialect.dateTimeFormat)
      const [claimed] = await this.query({ client: trx })
        .where({ tokenHash, email, role: 'member' })
        .whereNull('acceptedAt')
        .where('expiresAt', '>', now)
        .whereExists(
          WorkspaceMember.query({ client: trx })
            .whereColumn('workspace_members.id', 'workspace_invitations.created_by')
            .whereColumn('workspace_members.workspace_id', 'workspace_invitations.workspace_id')
            .whereIn('role', ['owner', 'admin'])
        )
        .update({ acceptedAt: now, updatedAt: now })
      if (!claimed) return null

      const invitation = await this.query({ client: trx }).where({ tokenHash, email }).firstOrFail()
      await WorkspaceMember.firstOrCreate(
        { workspaceId: invitation.workspaceId, userId: user.id },
        { role: 'member' },
        { client: trx }
      )
      return invitation.workspaceId
    })
  }
}
