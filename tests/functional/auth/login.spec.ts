import { test } from '@japa/runner'
import { UserFactory } from '#database/factories/user_factory'
import testUtils from '@adonisjs/core/services/test_utils'

test.group('Login', (group) => {
  group.each.setup(() => testUtils.db().truncate())

  test('returns an access token for valid email and password', async ({ client, assert }) => {
    const user = await UserFactory.apply('verified').create()

    const response = await client.visit('auth.access_tokens.store').json({
      email: user.email.toUpperCase(),
      password: 'Corr3ct-Horse-Battery-Staple!',
    })

    response.assertStatus(200)
    response.assertBodyContains({ data: { user: { id: user.id, email: user.email } } })
    const data = response.body().data
    if (!('token' in data)) {
      throw new Error(`Expected token in login response, got ${JSON.stringify(data)}`)
    }
    assert.isString(data.token)
  })

  test('returns an error with invalid credentials', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    const response = await client.visit('auth.access_tokens.store').json({
      email: user.email,
      password: 'wrongpassword',
    })

    response.assertStatus(400)
    response.assertBodyContains({
      errors: [{ message: 'Invalid user credentials' }],
    })
  })

  test('logs out and revokes the access token', async ({ client }) => {
    const user = await UserFactory.apply('verified').create()

    const loginResponse = await client.visit('auth.access_tokens.store').json({
      email: user.email,
      password: 'Corr3ct-Horse-Battery-Staple!',
    })
    const loginData = loginResponse.body().data
    if (!('token' in loginData)) {
      throw new Error(`Expected token in login response, got ${JSON.stringify(loginData)}`)
    }

    const logoutResponse = await client
      .visit('account.access_tokens.destroy')
      .header('Authorization', `Bearer ${loginData.token}`)

    logoutResponse.assertStatus(204)
  })
})
