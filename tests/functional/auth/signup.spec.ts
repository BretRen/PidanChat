import { test } from '@japa/runner'
import mail from '@adonisjs/mail/services/main'
import testUtils from '@adonisjs/core/services/test_utils'
import { UserFactory } from '#database/factories/user_factory'
import AccountActivationProvision from '#mails/account_activation_provision'

test.group('Signup', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('signs up and returns an access token', async ({ client, assert }) => {
    using mailFake = mail.fake()

    const response = await client.visit('auth.new_account.store').json({
      nickname: 'John Doe',
      email: 'john@example.com',
      password: 'Corr3ct-Horse-Battery-Staple!',
      passwordConfirmation: 'Corr3ct-Horse-Battery-Staple!',
    })

    response.assertStatus(201)
    response.assertBodyContains({ data: { user: { email: 'john@example.com' } } })
    assert.exists(response.body().data.token)
    mailFake.mails.assertQueued(AccountActivationProvision)
  })

  test('returns a validation error for an existing email', async ({ client }) => {
    const existingUser = await UserFactory.apply('verified').create()

    const response = await client.visit('auth.new_account.store').json({
      nickname: 'Another User',
      email: existingUser.email,
      password: 'Corr3ct-Horse-Battery-Staple!',
      passwordConfirmation: 'Corr3ct-Horse-Battery-Staple!',
    })

    response.assertStatus(422)
    response.assertBodyContains({
      errors: [{ message: 'The email has already been taken' }],
    })
  })
})
