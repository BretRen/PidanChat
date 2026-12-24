import mail from '@adonisjs/mail/services/main'
import type { HttpContext } from '@adonisjs/core/http'
import { updateProfileValidator } from '#validators/user'
import UserTransformer from '#transformers/user_transformer'
import EmailChangeProvision from '#mails/email_change_provision'
import AccountActivationProvision from '#mails/account_activation_provision'

export default class ProfileController {
  show({ auth, serialize }: HttpContext) {
    return serialize(UserTransformer.transform(auth.getUserOrFail()))
  }

  async update({ auth, request, serialize }: HttpContext) {
    const user = auth.getUserOrFail()

    const { email, ...rest } = await request.validateUsing(updateProfileValidator, {
      meta: {
        userId: user.id,
      },
    })

    const { lockedUser, token } = await user.lockForUpdate(async (locked) => {
      if (!locked.hasEmailChanged(email)) {
        await locked.merge(rest).save()
        return { lockedUser: locked }
      }

      if (locked.hasEmailReverted(email)) {
        locked.unverifiedEmail = null
        await locked.merge(rest).save()
        await locked.clearEmailVerificationTokens()
        return { lockedUser: locked }
      }

      await locked.withEmail(email).merge(rest).save()
      await locked.clearEmailVerificationTokens()
      if (locked.hasInactiveAccount) {
        await locked.clearPasswordResetTokens()
      }
      const verificationToken = await locked.createEmailVerificationToken()
      return { lockedUser: locked, token: verificationToken }
    })

    if (token) {
      await mail.sendLater(
        lockedUser.hasInactiveAccount
          ? new AccountActivationProvision(lockedUser, token)
          : new EmailChangeProvision(lockedUser, token)
      )
    }

    return serialize(UserTransformer.transform(lockedUser))
  }
}
