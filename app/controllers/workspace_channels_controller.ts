import Channel from '#models/channel'
import ChannelTransformer from '#transformers/channel_transformer'
import type { HttpContext } from '@adonisjs/core/http'

export default class WorkspaceChannelsController {
  async index({ params, auth, serialize }: HttpContext) {
    const workspaceId = params.workspaceId

    const user = auth.getUserOrFail()

    const channels = await Channel.query()
      .where('workspaceId', workspaceId)
      .where('isPrivate', false)
      .whereHas('workspace', (workspaceQuery) => {
        workspaceQuery.whereHas('members', (memberQuery) => {
          memberQuery.where('userId', user.id)
        })
      })
      .orderBy('createdAt', 'asc')

    return serialize(ChannelTransformer.transform(channels))
  }
}
