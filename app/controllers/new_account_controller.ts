import mail from '@adonisjs/mail/services/main'
import AccountActivationProvision from '#mails/account_activation_provision'
import User from '#models/user'
import { signupValidator } from '#validators/user'
import type { HttpContext } from '@adonisjs/core/http'
import UserTransformer from '#transformers/user_transformer'
import db from '@adonisjs/lucid/services/db'

export default class NewAccountController {
  async store({ request, response, serialize }: HttpContext) {
    const { nickname, email, password } = await request.validateUsing(signupValidator)

    const { user, token, accessToken } = await db.transaction(async (trx) => {
      const newUser = await User.create(
        { nickname: nickname ?? undefined, email, password, unverifiedEmail: email },
        { client: trx }
      )
      const verificationToken = await newUser.createEmailVerificationToken()
      const issuedToken = await User.accessTokens.create(newUser, ['*'], undefined, trx)
      return { accessToken: issuedToken, user: newUser, token: verificationToken }
    })

    await mail.sendLater(new AccountActivationProvision(user, token))

    return response.created(
      await serialize({
        user: UserTransformer.transform(user),
        token: accessToken.value!.release(),
      })
    )
  }
}
