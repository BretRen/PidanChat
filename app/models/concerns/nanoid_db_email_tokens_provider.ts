import { DbEmailTokensProvider, EmailVerificationToken } from '@adonisplus/persona/email'
import type { LucidModel } from '@adonisjs/lucid/types/model'
import { createId } from '#utils/nanoid'

/**
 * Persona's database email-token provider expects the database to generate
 * the token id (and therefore inserts no id). The project uses application
 * generated nanoid ids for every table, so this provider supplies the token
 * id explicitly while keeping the default verification/find/delete behavior.
 */
export class NanoidDbEmailTokensProvider<
  TokenableModel extends LucidModel,
> extends DbEmailTokensProvider<TokenableModel> {
  async create(
    user: InstanceType<TokenableModel>,
    email: string,
    options?: { expiresIn?: string | number }
  ): Promise<EmailVerificationToken> {
    const model = this.options.tokenableModel

    if (user instanceof model === false) {
      throw new Error(`Invalid user object. It must be an instance of the "${model.name}" model`)
    }

    if (!user.$primaryKeyValue) {
      throw new Error(
        `Cannot use "${model.name}" model for managing email verification tokens. The value of column "${model.primaryKey}" is undefined or null`
      )
    }

    const queryClient = user.$trx || (await this.getDb())
    const transientToken = EmailVerificationToken.createTransientToken(
      user.$primaryKeyValue,
      this.tokenSecretLength,
      options?.expiresIn || this.expiresIn
    )
    const now = new Date()
    const id = createId()
    const dbRow = {
      id,
      tokenable_id: transientToken.userId,
      email,
      hash: transientToken.hash,
      created_at: now,
      expires_at: transientToken.expiresAt,
    }

    await queryClient.table(this.table).insert(dbRow)

    return new EmailVerificationToken({
      identifier: id,
      tokenableId: dbRow.tokenable_id,
      email: dbRow.email,
      secret: transientToken.secret,
      hash: dbRow.hash,
      createdAt: dbRow.created_at,
      expiresAt: dbRow.expires_at,
    })
  }
}
