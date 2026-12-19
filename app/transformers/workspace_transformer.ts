import type Workspace from '#models/workspace'
import { BaseTransformer } from '@adonisjs/core/transformers'

export default class WorkspaceTransformer extends BaseTransformer<Workspace> {
  #role?: 'owner' | 'admin' | 'member'

  constructor(resource: Workspace, role?: 'owner' | 'admin' | 'member') {
    super(resource)
    this.#role = role
  }

  toObject() {
    return {
      ...this.pick(this.resource, ['id', 'name', 'slug', 'ownerId', 'createdAt']),
      role: this.#role,
    }
  }
}
