import { test } from '@japa/runner'
import testUtils from '@adonisjs/core/services/test_utils'
import { DateTime } from 'luxon'
import { UserFactory } from '#database/factories/user_factory'
import { setupWorkspace } from '#tests/helpers/workspace'
import WorkspaceMember from '#models/workspace_member'
import WorkspaceInvitation from '#models/workspace_invitation'

test.group('Workspace invitations', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('issues only member grants and lets the recipient chat in general', async ({
    client,
    assert,
  }) => {
    const [owner, guest] = await UserFactory.apply('verified').createMany(2)
    const created = await client
      .visit('workspaces.store')
      .loginAs(owner)
      .json({ name: 'Chat team', slug: 'chat-team' })
    const id = created.body().data.id
    const payload = { email: ' ' + guest.email.toUpperCase() + ' ', role: 'owner' }
    const issue = await client
      .visit('workspace_invitations.store', { workspaceId: id })
      .loginAs(owner)
      .json(payload)
    issue.assertStatus(201)
    issue.assertBodyContains({ data: { email: guest.email, role: 'member' } })
    const { token } = issue.body().data
    assert.isString(token)
    assert.notProperty(issue.body().data, 'tokenHash')
    const join = await client.visit('invitation_acceptance.store', { token }).loginAs(guest)
    join.assertStatus(204)
    join.assertHeader('x-workspace-id', id)
    const list = await client.visit('workspace_channels.index', { workspaceId: id }).loginAs(guest)
    list.assertStatus(200)
    const channelId = list.body().data[0].id
    const send = await client
      .visit('channel_messages.store', { workspaceId: id, channelId })
      .loginAs(guest)
      .json({ content: 'Hello team' })
    send.assertStatus(201)
    const read = await client
      .visit('channel_messages.index', { workspaceId: id, channelId })
      .loginAs(owner)
    read.assertBodyContains({ data: [{ content: 'Hello team', sender: { id: guest.id } }] })
  })

  test('accepts a link only once even when two requests race', async ({ client, assert }) => {
    const { inviter, guest, workspaceId } = await setupWorkspace()
    const { token } = await WorkspaceInvitation.issue(inviter, guest.email)
    const responses = await Promise.all(
      [0, 1].map(() => client.visit('invitation_acceptance.store', { token }).loginAs(guest))
    )
    assert.deepEqual(responses.map((r) => r.status()).sort(), [204, 400])
    const list = await client.visit('workspaces.index').loginAs(guest)
    assert.lengthOf(list.body().data, 1)
    list.assertBodyContains({ data: [{ id: workspaceId, role: 'member' }] })
  })

  test('does not consume a link for a different account or a guest', async ({ client }) => {
    const { inviter, guest, owner } = await setupWorkspace()
    const { token } = await WorkspaceInvitation.issue(inviter, guest.email)
    const anonymous = await client.visit('invitation_acceptance.store', { token })
    anonymous.assertStatus(401)
    const wrongUser = await client.visit('invitation_acceptance.store', { token }).loginAs(owner)
    wrongUser.assertStatus(400)
    const recipient = await client.visit('invitation_acceptance.store', { token }).loginAs(guest)
    recipient.assertStatus(204)
  })

  test('rejects a pending link after the inviting admin loses permission', async ({ client }) => {
    const { workspaceId, guest } = await setupWorkspace()
    const admin = await UserFactory.apply('verified').create()
    const inviter = await WorkspaceMember.create({ workspaceId, userId: admin.id, role: 'admin' })
    const { token } = await WorkspaceInvitation.issue(inviter, guest.email)
    inviter.role = 'member'
    await inviter.save()
    const response = await client.visit('invitation_acceptance.store', { token }).loginAs(guest)
    response.assertStatus(400)
    const list = await client.visit('workspaces.index').loginAs(guest)
    list.assertBodyContains({ data: [] })
  })

  test('rejects expired invitations', async ({ client }) => {
    const { inviter, guest } = await setupWorkspace()
    const { invitation, token } = await WorkspaceInvitation.issue(inviter, guest.email)
    invitation.expiresAt = DateTime.now().minus({ minutes: 1 })
    await invitation.save()
    const expired = await client.visit('invitation_acceptance.store', { token }).loginAs(guest)
    expired.assertStatus(400)
  })

  test('requires an active account to accept', async ({ client }) => {
    const { inviter } = await setupWorkspace()
    const pending = await UserFactory.merge({
      email: 'pending@example.com',
      unverifiedEmail: 'pending@example.com',
    }).create()
    const { token } = await WorkspaceInvitation.issue(inviter, pending.email)
    const inactive = await client.visit('invitation_acceptance.store', { token }).loginAs(pending)
    inactive.assertStatus(403)
  })

  test('admin can invite an existing owner without downgrading them', async ({ client }) => {
    const { owner, guest, workspaceId } = await setupWorkspace()
    await WorkspaceMember.create({ workspaceId, userId: guest.id, role: 'admin' })
    const issue = await client
      .visit('workspace_invitations.store', { workspaceId })
      .loginAs(guest)
      .json({ email: owner.email })
    issue.assertStatus(201)
    const { token } = issue.body().data
    const accepted = await client.visit('invitation_acceptance.store', { token }).loginAs(owner)
    accepted.assertStatus(204)
    const result = await client.visit('workspaces.show', { workspaceId }).loginAs(owner)
    result.assertBodyContains({ data: { role: 'owner' } })
  })

  test('hides other workspaces and forbids member invitations', async ({ client }) => {
    const { owner, guest, workspaceId } = await setupWorkspace()
    const issue = () =>
      client
        .visit('workspace_invitations.store', { workspaceId })
        .loginAs(guest)
        .json({ email: owner.email })
    const outsider = await issue()
    outsider.assertStatus(404)
    await WorkspaceMember.create({ workspaceId, userId: guest.id, role: 'member' })
    const member = await issue()
    member.assertStatus(403)
  })

  test('rejects an invalid invitation email', async ({ client }) => {
    const { owner, workspaceId } = await setupWorkspace()
    const result = await client
      .visit('workspace_invitations.store', { workspaceId })
      .loginAs(owner)
      .json({ email: 'invalid' })
    result.assertStatus(422)
  })

  test('throttles creation by inviter', async ({ client }) => {
    const { owner, guest, workspaceId } = await setupWorkspace()
    const issue = () =>
      client
        .visit('workspace_invitations.store', { workspaceId })
        .loginAs(owner)
        .json({ email: guest.email })
    for (let i = 0; i < 10; i++) {
      const issued = await issue()
      issued.assertStatus(201)
    }
    const limited = await issue()
    limited.assertStatus(429)
  })
})
