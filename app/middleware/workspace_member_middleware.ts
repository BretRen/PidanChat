import type { HttpContext } from '@adonisjs/core/http'
import type { NextFn } from '@adonisjs/core/types/http'
import WorkspaceMember from '#models/workspace_member'

export default class WorkspaceMemberMiddleware {
  async handle(ctx: HttpContext, next: NextFn) {
    const { auth, params, response } = ctx

    const user = auth.getUserOrFail()
    const workspaceId = params.workspaceId

    const membership = await WorkspaceMember.query()
      .where('workspaceId', workspaceId)
      .where('userId', user.id)
      .first()

    if (!membership) {
      return response.notFound({
        message: 'Workspace not found or access denied',
      })
    }

    await next()
  }
}
