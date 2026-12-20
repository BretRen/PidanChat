import type WorkspaceMember from '#models/workspace_member'
import type Workspace from '#models/workspace'
import { BaseTransformer } from '@adonisjs/core/transformers'

export default class WorkspaceTransformer extends BaseTransformer<Workspace> {
  #role?: WorkspaceMember['role']

  constructor(resource: Workspace, role?: WorkspaceMember['role']) {
    super(resource)
    this.#role = role
  }

  toObject() {
    return {
      ...this.pick(this.resource, ['id', 'name', 'slug', 'ownerId', 'createdAt']),
      role: this.#role ?? (this.resource.$extras.viewer_role as WorkspaceMember['role']),
    }
  }
}
