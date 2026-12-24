import type { HttpContext } from '@adonisjs/core/http'
import { forgotPasswordValidator, resetPasswordValidator } from '#validators/user'
import User from '#models/user'
import ResetPassword from '#mails/reset_password_notification'
import mail from '@adonisjs/mail/services/main'

export default class PasswordResetsController {
  async store({ request, response }: HttpContext) {
    const { email } = await request.validateUsing(forgotPasswordValidator)
    // Recovery starts before sign-in, so look up the account by its registered email.
    const user = await User.findBy('email', email)
    if (!user) {
      return response.noContent()
    }

    const token = await user.createPasswordResetToken(true, '1 min')
    if (!token) {
      return response.noContent()
    }

    await mail.sendLater(new ResetPassword(user.email, token))
    return response.noContent()
  }

  async update({ request, response }: HttpContext) {
    const { token, newPassword } = await request.validateUsing(resetPasswordValidator)
    const user = await User.resetPassword(token, newPassword, { redirectTo: '/forgot-password' })
    await user.clearPasswordResetTokens()
    await User.accessTokens.deleteAll(user)
    return response.noContent()
  }
}
