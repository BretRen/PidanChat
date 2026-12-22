import { test } from '@japa/runner'
import testUtils from '@adonisjs/core/services/test_utils'
import { UserFactory } from '#database/factories/user_factory'
import Workspace from '#models/workspace'
import WorkspaceMember from '#models/workspace_member'

test.group('Workspaces', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('lists only joined workspaces with the current member role', async ({ client, assert }) => {
    const [owner, viewer] = await UserFactory.apply('verified').createMany(2)
    const shared = await Workspace.create({ ownerId: owner.id, name: 'Shared', slug: 'shared' })
    await Workspace.create({ ownerId: owner.id, name: 'Private', slug: 'private' })
    await WorkspaceMember.create({ workspaceId: shared.id, userId: owner.id, role: 'owner' })
    await WorkspaceMember.create({ workspaceId: shared.id, userId: viewer.id, role: 'member' })

    const response = await client.visit('workspaces.index').loginAs(viewer)
    response.assertStatus(200)
    assert.lengthOf(response.body().data, 1)
    response.assertBodyContains({ data: [{ id: shared.id, role: 'member' }] })
  })

  test('returns the administrator role after a rename', async ({ client }) => {
    const [owner, admin] = await UserFactory.apply('verified').createMany(2)
    const workspace = await Workspace.create({ ownerId: owner.id, name: 'Team', slug: 'team' })
    await WorkspaceMember.create({ workspaceId: workspace.id, userId: admin.id, role: 'admin' })
    const response = await client
      .visit('workspaces.update', { workspaceId: workspace.id })
      .loginAs(admin)
      .json({ name: 'Renamed' })
    response.assertStatus(200)
    response.assertBodyContains({ data: { name: 'Renamed', role: 'admin' } })
  })

  test('lets an activated owner with a pending email change rename the workspace', async ({
    client,
  }) => {
    const owner = await UserFactory.apply('verified')
      .merge({ unverifiedEmail: 'pending@example.com' })
      .create()
    const workspace = await Workspace.create({ ownerId: owner.id, name: 'Team', slug: 'team' })
    await WorkspaceMember.create({ workspaceId: workspace.id, userId: owner.id, role: 'owner' })

    const response = await client
      .visit('workspaces.update', { workspaceId: workspace.id })
      .loginAs(owner)
      .json({ name: 'Renamed' })
    response.assertStatus(200)
    response.assertBodyContains({ data: { name: 'Renamed', role: 'owner' } })
  })

  test('hides workspaces from unauthorized deletion', async ({ client }) => {
    const [owner, admin] = await UserFactory.apply('verified').createMany(2)
    const workspace = await Workspace.create({ ownerId: owner.id, name: 'Team', slug: 'team' })
    await WorkspaceMember.create({ workspaceId: workspace.id, userId: admin.id, role: 'admin' })
    const response = await client
      .visit('workspaces.destroy', { workspaceId: workspace.id })
      .loginAs(admin)
    response.assertStatus(404)
    response.assertBodyContains({ message: 'Workspace not found' })
  })

  test('accepts a 48 character slug and returns the owner role', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()
    const slug = 'a'.repeat(48)
    const response = await client
      .visit('workspaces.store')
      .loginAs(user)
      .json({ name: 'Team', slug })
    response.assertStatus(201)
    response.assertBodyContains({ data: { slug, role: 'owner' } })
  })

  test('rejects slugs longer than 48 characters', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()
    const response = await client
      .visit('workspaces.store')
      .loginAs(user)
      .json({ name: 'Team', slug: 'a'.repeat(49) })
    response.assertStatus(422)
    response.assertBodyContains({ errors: [{ field: 'slug' }] })
  })
})
