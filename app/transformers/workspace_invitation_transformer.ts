import { BaseTransformer } from '@adonisjs/core/transformers'
import type WorkspaceInvitation from '#models/workspace_invitation'

export default class WorkspaceInvitationTransformer extends BaseTransformer<WorkspaceInvitation> {
  constructor(
    resource: WorkspaceInvitation,
    private readonly token: string
  ) {
    super(resource)
  }

  toObject() {
    return {
      ...this.pick(this.resource, ['id', 'email', 'role', 'expiresAt']),
      token: this.token,
    }
  }
}
