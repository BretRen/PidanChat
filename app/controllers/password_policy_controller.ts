import type { HttpContext } from '@adonisjs/core/http'
import { passwordPolicy } from '#validators/password_policy'

export default class PasswordPolicyController {
  async show({ serialize }: HttpContext) {
    return serialize(passwordPolicy)
  }
}
