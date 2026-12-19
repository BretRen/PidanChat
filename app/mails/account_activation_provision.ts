import type User from '#models/user'
import { BaseMail } from '@adonisjs/mail'
import { appFrontendUrl } from '#config/app'
import type { EmailVerificationToken } from '@adonisplus/persona/email'

export default class AccountActivationProvision extends BaseMail {
  subject = 'Confirm your email address'
  template = 'emails/account_activation'

  constructor(
    public user: User,
    public token: EmailVerificationToken
  ) {
    super()
  }

  prepare() {
    const tokenValue = this.token.value!.release()
    this.message.to(this.token.email).htmlView(this.template, {
      title: this.subject,
      verificationLink: `${appFrontendUrl}/verify-email?token=${tokenValue}`,
    })
  }
}
