import { BaseTransformer } from '@adonisjs/core/transformers'
import type Message from '#models/message'
import UserTransformer from '#transformers/user_transformer'

export default class MessageTransformer extends BaseTransformer<Message> {
  toObject() {
    return {
      ...this.pick(this.resource, ['id', 'channelId', 'content', 'createdAt']),
      sender: UserTransformer.transform(this.whenLoaded(this.resource.sender))?.useVariant(
        'forSender'
      ),
    }
  }
}
