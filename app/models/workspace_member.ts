import { DateTime } from 'luxon'
import { belongsTo, beforeCreate } from '@adonisjs/lucid/orm'
import type { BelongsTo } from '@adonisjs/lucid/types/relations'
import { WorkspaceMemberSchema } from '#database/schema'
import { createId } from '#utils/nanoid'
import User from '#models/user'
import Workspace from '#models/workspace'

export default class WorkspaceMember extends WorkspaceMemberSchema {
  static selfAssignPrimaryKey = true

  @beforeCreate()
  static assignDefaults(member: WorkspaceMember) {
    member.id ||= createId()
    member.joinedAt ||= DateTime.now()
  }

  @belongsTo(() => Workspace)
  declare workspace: BelongsTo<typeof Workspace>

  @belongsTo(() => User)
  declare user: BelongsTo<typeof User>
}
