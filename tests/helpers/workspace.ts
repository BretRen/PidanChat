import { UserFactory } from '#database/factories/user_factory'
import Workspace from '#models/workspace'
import WorkspaceMember from '#models/workspace_member'

export const setupWorkspace = async () => {
  const [owner, guest] = await UserFactory.apply('verified').createMany(2)
  const { id: workspaceId } = await Workspace.create({
    name: 'Team',
    slug: 'team',
    ownerId: owner.id,
  })
  const inviter = await WorkspaceMember.create({ workspaceId, userId: owner.id, role: 'owner' })
  return { owner, guest, workspaceId, inviter }
}
