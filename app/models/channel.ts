import { belongsTo, beforeCreate, hasMany } from '@adonisjs/lucid/orm'
import type { BelongsTo, HasMany } from '@adonisjs/lucid/types/relations'
import { ChannelSchema } from '#database/schema'
import { createId } from '#utils/nanoid'
import ChannelMember from '#models/channel_member'
import Message from '#models/message'
import Topic from '#models/topic'
import User from '#models/user'
import Workspace from '#models/workspace'

export default class Channel extends ChannelSchema {
  static selfAssignPrimaryKey = true

  @beforeCreate()
  static assignId(channel: Channel) {
    channel.id ||= createId()
  }

  @belongsTo(() => Workspace)
  declare workspace: BelongsTo<typeof Workspace>

  @belongsTo(() => User, { foreignKey: 'createdById' })
  declare createdBy: BelongsTo<typeof User>

  @hasMany(() => ChannelMember)
  declare members: HasMany<typeof ChannelMember>

  @hasMany(() => Topic)
  declare topics: HasMany<typeof Topic>

  @hasMany(() => Message)
  declare messages: HasMany<typeof Message>
}
