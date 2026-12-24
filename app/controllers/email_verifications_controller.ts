import EmailChangeProvision from '#mails/email_change_provision'
import User from '#models/user'
import mail from '@adonisjs/mail/services/main'
import type { HttpContext } from '@adonisjs/core/http'
import AccountActivationProvision from '#mails/account_activation_provision'

export default class EmailVerificationsController {
  async store({ auth, response }: HttpContext) {
    const user = auth.getUserOrFail()
    if (!user.unverifiedEmail) {
      return response.noContent()
    }

    const token = await user.createEmailVerificationToken(true, '1 minute')

    if (token) {
      await mail.sendLater(
        user.hasInactiveAccount
          ? new AccountActivationProvision(user, token)
          : new EmailChangeProvision(user, token)
      )
    }

    return response.noContent()
  }
  async update({ params, response }: HttpContext) {
    const user = await User.verifyEmail(params.token)
    await user.clearEmailVerificationTokens()
    await user.clearPasswordResetTokens()
    return response.noContent()
  }
}
