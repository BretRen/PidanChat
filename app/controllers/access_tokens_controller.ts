import limiter from '@adonisjs/limiter/services/main'
import User from '#models/user'
import { loginValidator } from '#validators/user'
import type { HttpContext } from '@adonisjs/core/http'
import UserTransformer from '#transformers/user_transformer'

export default class AccessTokensController {
  async store({ request, serialize }: HttpContext) {
    const payload = await request.validateUsing(loginValidator)

    const ipKey = `login_${request.ip()}`
    const emailKey = `login_${request.ip()}_${payload.email}`

    const loginLimiter = limiter.multi([
      { duration: '1 min', requests: 10, key: ipKey },
      { duration: '1 min', requests: 5, blockDuration: '20 mins', key: emailKey },
    ])

    const [error, user] = await loginLimiter.penalize(() => {
      return User.verifyCredentials(payload.email, payload.password)
    })
    if (error) {
      throw error
    }

    const token = await User.accessTokens.create(user)

    return serialize({
      status: 'authenticated' as const,
      user: UserTransformer.transform(user),
      token: token.value!.release(),
    })
  }
  async destroy({ auth, response }: HttpContext) {
    const user = auth.getUserOrFail()
    if (user.currentAccessToken) {
      await User.accessTokens.delete(user, user.currentAccessToken.identifier)
    }

    return response.noContent()
  }
}
