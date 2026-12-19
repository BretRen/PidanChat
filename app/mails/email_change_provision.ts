import type User from '#models/user'
import { BaseMail } from '@adonisjs/mail'
import { appFrontendUrl } from '#config/app'
import type { EmailVerificationToken } from '@adonisplus/persona/email'

export default class EmailChangeProvision extends BaseMail {
  subject = 'Confirm your email address'
  template = 'emails/change_email'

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
      oldEmail: this.user.email,
      newEmail: this.user.unverifiedEmail!,
      verificationLink: `${appFrontendUrl}/verify-email?token=${tokenValue}`,
    })
  }
}
