import { test } from '@japa/runner'
import Channel from '#models/channel'
import ChannelMember from '#models/channel_member'
import Message from '#models/message'
import Topic from '#models/topic'
import User from '#models/user'
import Workspace from '#models/workspace'
import WorkspaceMember from '#models/workspace_member'

test.group('Models', () => {
  test('assign nanoid ids and persist the workspace hierarchy', async ({ assert }) => {
    const suffix = Date.now().toString(36)
    const user = await User.create({
      email: `model-${suffix}@example.com`,
      password: 'Password123!',
    })

    assert.lengthOf(user.id, 21)
    assert.match(user.email, new RegExp(`^model-${suffix}@example.com$`))
    assert.lengthOf(user.nickname, 21)

    const workspace = await Workspace.create({
      name: 'Model Test',
      slug: `model-test-${suffix}`,
      ownerId: user.id,
    })
    const workspaceMember = await WorkspaceMember.create({
      workspaceId: workspace.id,
      userId: user.id,
      role: 'owner',
    })
    const channel = await Channel.create({
      workspaceId: workspace.id,
      name: 'general',
      createdById: user.id,
    })
    const channelMember = await ChannelMember.create({
      channelId: channel.id,
      userId: user.id,
    })
    const topic = await Topic.create({
      channelId: channel.id,
      title: 'Ideas',
      createdById: user.id,
    })
    const message = await Message.create({
      channelId: channel.id,
      topicId: topic.id,
      senderId: user.id,
      content: 'Hello, world',
    })

    for (const record of [workspace, workspaceMember, channel, channelMember, topic, message]) {
      assert.lengthOf(record.id, 21)
    }

    assert.isTrue(workspaceMember.joinedAt.isValid)
    assert.isTrue(channelMember.joinedAt.isValid)

    const accessToken = await User.accessTokens.create(user)
    assert.lengthOf(String(accessToken.identifier), 21)
    assert.isDefined(accessToken.value)

    const loadedWorkspace = await Workspace.query()
      .where('id', workspace.id)
      .preload('owner')
      .preload('members')
      .firstOrFail()
    assert.equal(loadedWorkspace.owner.id, user.id)
    assert.equal(loadedWorkspace.members.length, 1)

    const loadedMessage = await Message.query()
      .where('id', message.id)
      .preload('channel')
      .preload('topic')
      .preload('sender')
      .firstOrFail()
    assert.equal(loadedMessage.channel.id, channel.id)
    assert.equal(loadedMessage.topic?.id, topic.id)
    assert.equal(loadedMessage.sender.id, user.id)

    await workspace.delete()
    assert.isNull(await Workspace.find(workspace.id))
    assert.isNull(await WorkspaceMember.find(workspaceMember.id))
    assert.isNull(await Channel.find(channel.id))
    assert.isNull(await ChannelMember.find(channelMember.id))
    assert.isNull(await Topic.find(topic.id))
    assert.isNull(await Message.find(message.id))
  })
})
