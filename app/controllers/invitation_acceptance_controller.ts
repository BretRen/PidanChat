import type { HttpContext } from '@adonisjs/core/http'
import WorkspaceInvitation from '#models/workspace_invitation'

export default class InvitationAcceptanceController {
  async store({ auth, params, response }: HttpContext) {
    const workspaceId = await WorkspaceInvitation.accept(params.token, auth.getUserOrFail())
    if (!workspaceId) {
      return response.badRequest({ message: 'Invalid or expired invitation' })
    }
    response.header('X-Workspace-Id', workspaceId)
    return response.noContent()
  }
}
