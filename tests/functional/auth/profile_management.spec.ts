import { test } from '@japa/runner'
import mail from '@adonisjs/mail/services/main'
import testUtils from '@adonisjs/core/services/test_utils'
import { UserFactory } from '#database/factories/user_factory'
import EmailChangeProvision from '#mails/email_change_provision'

test.group('Profile Management', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('returns the authenticated user', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    const response = await client.visit('profile.profile.show').loginAs(user)

    response.assertStatus(200)
    response.assertBodyContains({ data: { id: user.id, email: user.email } })
  })

  test('updates the name without sending a verification email', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    using mailFake = mail.fake()

    const response = await client.visit('profile.profile.update').loginAs(user).json({
      nickname: 'Updated Name',
      email: user.email,
    })

    response.assertStatus(200)
    response.assertBodyContains({ data: { user: { nickname: 'Updated Name' } } })
    mailFake.mails.assertNoneQueued()
  })

  test('queues an email change email when the email changes', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    using mailFake = mail.fake()

    const response = await client.visit('profile.profile.update').loginAs(user).json({
      nickname: user.nickname,
      email: 'newemail@example.com',
    })

    response.assertStatus(200)
    response.assertBodyContains({
      data: { user: { unverifiedEmail: 'newemail@example.com' } },
    })
    mailFake.mails.assertQueued(EmailChangeProvision)
  })

  test('clears previous verification tokens when the email changes', async ({ client, db }) => {
    const user = await UserFactory.apply('verified').create()
    user.unverifiedEmail = 'pending@example.com'
    await user.save()
    await user.createEmailVerificationToken()

    using mailFake = mail.fake()

    const response = await client.visit('profile.profile.update').loginAs(user).json({
      nickname: user.nickname,
      email: 'newemail@example.com',
    })

    response.assertStatus(200)
    await db.assertCount('email_verification_tokens', 1)
    await db.assertHas('email_verification_tokens', {
      tokenable_id: user.id,
      email: 'newemail@example.com',
    })
    mailFake.mails.assertQueued(EmailChangeProvision)
  })

  test('clears the unverified email when reverted to the original', async ({ client, assert }) => {
    const user = await UserFactory.merge({ unverifiedEmail: 'pending@example.com' }).create()

    using mailFake = mail.fake()

    const response = await client.visit('profile.profile.update').loginAs(user).json({
      nickname: user.nickname,
      email: user.email,
    })

    response.assertStatus(200)
    assert.isNull(response.body().data.user.unverifiedEmail)
    mailFake.mails.assertNoneQueued()
  })

  test('clears verification tokens when the email change is reverted', async ({ client, db }) => {
    const user = await UserFactory.merge({ unverifiedEmail: 'pending@example.com' }).create()
    await user.createEmailVerificationToken()

    const response = await client.visit('profile.profile.update').loginAs(user).json({
      nickname: user.nickname,
      email: user.email,
    })

    response.assertStatus(200)
    await db.assertCount('email_verification_tokens', 0)
  })
})
