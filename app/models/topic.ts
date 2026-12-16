import { belongsTo, beforeCreate, hasMany } from '@adonisjs/lucid/orm'
import type { BelongsTo, HasMany } from '@adonisjs/lucid/types/relations'
import { TopicSchema } from '#database/schema'
import { createId } from '#utils/nanoid'
import Channel from '#models/channel'
import Message from '#models/message'
import User from '#models/user'

export default class Topic extends TopicSchema {
  static selfAssignPrimaryKey = true

  @beforeCreate()
  static assignId(topic: Topic) {
    topic.id ||= createId()
  }

  @belongsTo(() => Channel)
  declare channel: BelongsTo<typeof Channel>

  @belongsTo(() => User, { foreignKey: 'createdById' })
  declare createdBy: BelongsTo<typeof User>

  @hasMany(() => Message)
  declare messages: HasMany<typeof Message>
}
