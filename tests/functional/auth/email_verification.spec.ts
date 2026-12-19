import { test } from '@japa/runner'
import mail from '@adonisjs/mail/services/main'
import testUtils from '@adonisjs/core/services/test_utils'
import { UserFactory } from '#database/factories/user_factory'
import AccountActivationProvision from '#mails/account_activation_provision'

test.group('Email Verification', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('consumes a valid token', async ({ client }) => {
    const user = await UserFactory.create()
    const token = await user.createEmailVerificationToken()

    const response = await client.visit('email_verifications.update', {
      token: token.value!.release(),
    })

    response.assertStatus(204)
  })

  test('rejects an invalid token', async ({ client }) => {
    const response = await client.visit('email_verifications.update', {
      token: 'invalid-value',
    })

    response.assertStatus(400)
  })

  test('queues a resend email for an authenticated user', async ({ client }) => {
    const email = 'unverified@example.com'
    const user = await UserFactory.merge({ email, unverifiedEmail: email }).create()

    using mailFake = mail.fake()

    const response = await client.visit('profile.email_verifications.store').loginAs(user)

    response.assertStatus(204)
    mailFake.mails.assertQueued(AccountActivationProvision)
  })
})
