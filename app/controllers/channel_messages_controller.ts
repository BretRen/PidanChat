import Channel from '#models/channel'
import Message from '#models/message'
import MessageTransformer from '#transformers/message_transformer'
import { sendMessage } from '#validators/message'
import type { HttpContext } from '@adonisjs/core/http'

export default class ChannelMessagesController {
  async index({ params, response, serialize }: HttpContext) {
    const { workspaceId, channelId } = params

    const channel = await Channel.query()
      .where('workspaceId', workspaceId)
      .where('id', channelId)
      .where('isPrivate', false)
      .first()

    if (!channel) {
      return response.notFound({ message: 'Channel not found' })
    }

    const messages = await Message.query()
      .where('channelId', channel.id)
      .limit(50)
      .preload('sender')
      .orderBy('createdAt', 'desc')
      .orderBy('id', 'desc')

    return serialize(MessageTransformer.transform(messages.reverse()))
  }

  async store({ params, response, serialize, auth, request }: HttpContext) {
    const { workspaceId, channelId } = params
    const user = auth.getUserOrFail()
    const payload = await request.validateUsing(sendMessage)

    const channel = await Channel.query()
      .where('workspaceId', workspaceId)
      .where('id', channelId)
      .where('isPrivate', false)
      .first()

    if (!channel) {
      return response.notFound({ message: 'Channel not found' })
    }

    const message = await Message.create({
      channelId: channel.id,
      content: payload.content,
      senderId: user.id,
    })

    await message.load('sender')

    return response.created(await serialize(MessageTransformer.transform(message)))
  }
}
