import { test } from '@japa/runner'
import testUtils from '@adonisjs/core/services/test_utils'
import { UserFactory } from '#database/factories/user_factory'

test.group('Change Password', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('changes the password with the correct current password', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    const response = await client.visit('profile.account_password.update').loginAs(user).json({
      currentPassword: 'Corr3ct-Horse-Battery-Staple!',
      password: 'N3w-Purple-Monkey-Dishwasher!',
      passwordConfirmation: 'N3w-Purple-Monkey-Dishwasher!',
    })

    response.assertStatus(204)
  })

  test('rejects with a wrong current password', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    const response = await client.visit('profile.account_password.update').loginAs(user).json({
      currentPassword: 'wrongpassword',
      password: 'N3w-Purple-Monkey-Dishwasher!',
      passwordConfirmation: 'N3w-Purple-Monkey-Dishwasher!',
    })

    response.assertStatus(422)
  })
})
