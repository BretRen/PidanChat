import { withManagedEmail } from '@adonisplus/persona/email'
import { UserSchema } from '#database/schema'
import hash from '@adonisjs/core/services/hash'
import { compose } from '@adonisjs/core/helpers'
import { withAuthFinder } from '@adonisjs/auth/mixins/lucid'
import { type AccessToken } from '@adonisjs/auth/access_tokens'
import { beforeCreate, hasMany } from '@adonisjs/lucid/orm'
import type { HasMany } from '@adonisjs/lucid/types/relations'
import { createId, createNickname } from '#utils/nanoid'
import { NanoidDbAccessTokensProvider } from '#models/concerns/nanoid_db_access_tokens_provider'
import { NanoidDbEmailTokensProvider } from '#models/concerns/nanoid_db_email_tokens_provider'
import Channel from '#models/channel'
import ChannelMember from '#models/channel_member'
import Message from '#models/message'
import Topic from '#models/topic'
import Workspace from '#models/workspace'
import WorkspaceMember from '#models/workspace_member'
import { withManagedPassword } from '@adonisplus/persona/password'

export default class User extends compose(
  UserSchema,
  withAuthFinder(hash),
  withManagedEmail(),
  withManagedPassword()
) {
  static selfAssignPrimaryKey = true
  static accessTokens = new NanoidDbAccessTokensProvider({
    tokenableModel: User,
    table: 'auth_access_tokens',
    prefix: 'pidanchatat_', // PidanChat Access Token
  })
  static emailVerificationTokens = new NanoidDbEmailTokensProvider({
    tokenableModel: User,
    table: 'email_verification_tokens',
  })

  declare currentAccessToken?: AccessToken

  @beforeCreate()
  static assignDefaults(user: User) {
    user.id ||= createId()
    user.nickname ||= createNickname()
  }

  @hasMany(() => Workspace, { foreignKey: 'ownerId' })
  declare ownedWorkspaces: HasMany<typeof Workspace>

  @hasMany(() => WorkspaceMember)
  declare workspaceMemberships: HasMany<typeof WorkspaceMember>

  @hasMany(() => ChannelMember)
  declare channelMemberships: HasMany<typeof ChannelMember>

  @hasMany(() => Channel, { foreignKey: 'createdById' })
  declare createdChannels: HasMany<typeof Channel>

  @hasMany(() => Topic, { foreignKey: 'createdById' })
  declare createdTopics: HasMany<typeof Topic>

  @hasMany(() => Message, { foreignKey: 'senderId' })
  declare sentMessages: HasMany<typeof Message>

  get initials() {
    const [first, last] = this.nickname ? this.nickname.split(' ') : this.email.split('@')
    if (first && last) {
      return `${first.charAt(0)}${last.charAt(0)}`.toUpperCase()
    }
    return `${first.slice(0, 2)}`.toUpperCase()
  }
}
