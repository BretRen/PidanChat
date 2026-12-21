import type { HttpContext } from '@adonisjs/core/http'
import WorkspaceMember from '#models/workspace_member'
import WorkspaceInvitation from '#models/workspace_invitation'
import WorkspaceInvitationTransformer from '#transformers/workspace_invitation_transformer'
import { createInvitationValidator } from '#validators/workspace_invitation'

export default class WorkspaceInvitationsController {
  async store({ params, auth, request, response, serialize }: HttpContext) {
    const inviter = await WorkspaceMember.query()
      .where('workspaceId', params.workspaceId)
      .where('userId', auth.getUserOrFail().id)
      .first()
    if (!inviter) return response.notFound({ message: 'Workspace not found' })
    if (inviter.role !== 'owner' && inviter.role !== 'admin') {
      return response.forbidden({ message: 'Only owners and admins can invite members.' })
    }

    const { email } = await request.validateUsing(createInvitationValidator)

    if (email === auth.user?.email) {
      return response.unprocessableEntity({ message: "You can't invite yourself" })
    }

    const { invitation, token } = await WorkspaceInvitation.issue(inviter, email)
    response.header('Cache-Control', 'no-store')
    return response.created(
      await serialize(WorkspaceInvitationTransformer.transform(invitation, token))
    )
  }
}
