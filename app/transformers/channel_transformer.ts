import { BaseTransformer } from '@adonisjs/core/transformers'
import type Channel from '#models/channel'

export default class ChannelTransformer extends BaseTransformer<Channel> {
  toObject() {
    return this.pick(this.resource, [
      'id',
      'workspaceId',
      'name',
      'description',
      'isPrivate',
      'createdAt',
    ])
  }
}
