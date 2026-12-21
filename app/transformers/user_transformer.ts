import type User from '#models/user'
import { BaseTransformer } from '@adonisjs/core/transformers'

export default class UserTransformer extends BaseTransformer<User> {
  toObject() {
    return this.pick(this.resource, [
      'id',
      'nickname',
      'email',
      'unverifiedEmail',
      'createdAt',
      'updatedAt',
      'initials',
    ])
  }

  forSender() {
    return this.pick(this.resource, ['id', 'nickname', 'initials'])
  }
}
