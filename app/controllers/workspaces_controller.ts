import Workspace from '#models/workspace'
import db from '@adonisjs/lucid/services/db'
import { createWorkspaceValidator, updateWorkspaceValidator } from '#validators/workspace'
import type { HttpContext } from '@adonisjs/core/http'
import WorkspaceMember from '#models/workspace_member'
import Channel from '#models/channel'
import WorkspaceTransformer from '#transformers/workspace_transformer'

export default class WorkspacesController {
  /**
   * Display a list of resource
   */
  async index({ auth, serialize }: HttpContext) {
    const user = auth.getUserOrFail()
    const workspaces = await Workspace.query()
      .join('workspace_members', 'workspace_members.workspace_id', 'workspaces.id')
      .where('workspace_members.user_id', user.id)
      .select('workspaces.*', 'workspace_members.role as viewer_role')
      .orderBy('workspaces.created_at', 'desc')

    return serialize(WorkspaceTransformer.transform(workspaces))
  }

  /**
   * Handle form submission for the create action
   */
  async store({ request, auth, response, serialize }: HttpContext) {
    const user = auth.getUserOrFail()
    const payload = await request.validateUsing(createWorkspaceValidator)

    try {
      const workspace = await db.transaction(async (trx) => {
        const ws = await Workspace.create(
          {
            name: payload.name,
            ownerId: user.id,
            slug: payload.slug,
          },
          { client: trx }
        )

        await WorkspaceMember.create(
          {
            workspaceId: ws.id,
            userId: user.id,
            role: 'owner',
          },
          { client: trx }
        )

        await Channel.create(
          {
            workspaceId: ws.id,
            name: 'general',
            createdById: user.id,
          },
          { client: trx }
        )

        return ws
      })

      return response.created(await serialize(WorkspaceTransformer.transform(workspace, 'owner')))
    } catch (error: any) {
      // Support Pgsql & Sqlite
      if (error?.code === '23505' || error?.code === 'SQLITE_CONSTRAINT_UNIQUE') {
        return response.conflict({ message: 'Slug is already taken' })
      }
      throw error
    }
  }

  /**
   * Show individual record
   */
  async show({ params, auth, response, serialize }: HttpContext) {
    const workspaceId = params.workspaceId
    const user = auth.getUserOrFail()

    const member = await WorkspaceMember.query()
      .where('user_id', user.id)
      .where('workspace_id', workspaceId)
      .preload('workspace')
      .first()

    if (!member || !member.workspace) {
      return response.notFound({ message: 'Workspace not found' })
    }

    return serialize(WorkspaceTransformer.transform(member.workspace, member.role))
  }

  /**
   * Handle form submission for the edit action
   */
  async update({ params, request, auth, response, serialize }: HttpContext) {
    const workspaceId = params.workspaceId
    const user = auth.getUserOrFail()
    const payload = await request.validateUsing(updateWorkspaceValidator)

    const member = await WorkspaceMember.query()
      .where('workspace_id', workspaceId)
      .where('user_id', user.id)
      .whereIn('role', ['owner', 'admin'])
      .first()
    if (!member) {
      return response.notFound({ message: 'Workspace not found' })
    }

    const workspace = await Workspace.findOrFail(workspaceId)
    workspace.name = payload.name
    await workspace.save()

    return serialize(WorkspaceTransformer.transform(workspace, member.role))
  }

  /**
   * Delete record
   */
  async destroy({ params, auth, response }: HttpContext) {
    const workspaceId = params.workspaceId
    const user = auth.getUserOrFail()

    const member = await WorkspaceMember.query()
      .where('workspace_id', workspaceId)
      .where('user_id', user.id)
      .where('role', 'owner')
      .first()
    if (!member) {
      return response.notFound({ message: 'Workspace not found' })
    }

    const workspace = await Workspace.findOrFail(workspaceId)
    await workspace.delete()

    return response.noContent()
  }
}
