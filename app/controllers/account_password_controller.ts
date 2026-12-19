import type { HttpContext } from '@adonisjs/core/http'
import { changePasswordValidator } from '#validators/user'
import User from '#models/user'

export default class AccountPasswordController {
  async update({ auth, request, response }: HttpContext) {
    const payload = await request.validateUsing(changePasswordValidator)

    const user = auth.getUserOrFail()
    await user.validatePassword(payload.currentPassword)

    user.password = payload.password
    await user.save()

    await User.accessTokens.deleteAll(user)
    return response.noContent()
  }
}
