import { BaseMail } from '@adonisjs/mail'
import { appFrontendUrl } from '#config/app'
import type { PasswordResetToken } from '@adonisplus/persona/password'

export default class ResetPassword extends BaseMail {
  subject = 'Reset your PidanChat password'

  constructor(
    public email: string,
    public token: PasswordResetToken
  ) {
    super()
  }

  prepare() {
    const url = new URL('/reset-password', appFrontendUrl)
    url.searchParams.set('token', this.token.value!.release())

    const data = {
      title: this.subject,
      resetLink: url.toString(),
    }

    this.message
      .to(this.email)
      .htmlView('emails/reset_password', data)
      .textView('emails/reset_password_text', data)
  }
}
