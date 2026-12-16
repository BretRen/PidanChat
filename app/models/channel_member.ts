import { DateTime } from 'luxon'
import { belongsTo, beforeCreate } from '@adonisjs/lucid/orm'
import type { BelongsTo } from '@adonisjs/lucid/types/relations'
import { ChannelMemberSchema } from '#database/schema'
import { createId } from '#utils/nanoid'
import Channel from '#models/channel'
import User from '#models/user'

export default class ChannelMember extends ChannelMemberSchema {
  static selfAssignPrimaryKey = true

  @beforeCreate()
  static assignDefaults(member: ChannelMember) {
    member.id ||= createId()
    member.joinedAt ||= DateTime.now()
  }

  @belongsTo(() => Channel)
  declare channel: BelongsTo<typeof Channel>

  @belongsTo(() => User)
  declare user: BelongsTo<typeof User>
}
