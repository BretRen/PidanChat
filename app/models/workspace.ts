import { belongsTo, beforeCreate, hasMany } from '@adonisjs/lucid/orm'
import type { BelongsTo, HasMany } from '@adonisjs/lucid/types/relations'
import { WorkspaceSchema } from '#database/schema'
import { createId } from '#utils/nanoid'
import Channel from '#models/channel'
import User from '#models/user'
import WorkspaceMember from '#models/workspace_member'

export default class Workspace extends WorkspaceSchema {
  static selfAssignPrimaryKey = true

  @beforeCreate()
  static assignId(workspace: Workspace) {
    workspace.id ||= createId()
  }

  @belongsTo(() => User, { foreignKey: 'ownerId' })
  declare owner: BelongsTo<typeof User>

  @hasMany(() => WorkspaceMember)
  declare members: HasMany<typeof WorkspaceMember>

  @hasMany(() => Channel)
  declare channels: HasMany<typeof Channel>
}
