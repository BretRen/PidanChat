import { AccessToken, DbAccessTokensProvider } from '@adonisjs/auth/access_tokens'
import type { LucidModel } from '@adonisjs/lucid/types/model'
import { createId } from '#utils/nanoid'
import type { QueryClientContract } from '@adonisjs/lucid/types/database'

/**
 * Adonis' database access-token provider expects the database to generate
 * the token id (and therefore inserts no id). The project uses application
 * generated nanoid ids for every table, so this provider supplies the token
 * id explicitly while keeping the default verification/find/delete behavior.
 */
export class NanoidDbAccessTokensProvider<
  TokenableModel extends LucidModel,
> extends DbAccessTokensProvider<TokenableModel> {
  async create(
    user: InstanceType<TokenableModel>,
    abilities: string[] = ['*'],
    options?: { name?: string; expiresIn?: string | number },
    client?: QueryClientContract
  ): Promise<AccessToken> {
    if (!user.$primaryKeyValue) {
      throw new Error(
        `Cannot create an access token for a ${user.constructor.name} without a primary key value`
      )
    }

    const db = client ?? (await this.getDb())
    const transientToken = AccessToken.createTransientToken(
      user.$primaryKeyValue,
      this.tokenSecretLength,
      options?.expiresIn || this.options.expiresIn
    )
    const now = new Date()
    const id = createId()
    const dbRow = {
      id,
      tokenable_id: transientToken.userId,
      type: this.type,
      name: options?.name || null,
      hash: transientToken.hash,
      abilities: JSON.stringify(abilities),
      created_at: now,
      updated_at: now,
      last_used_at: null,
      expires_at: transientToken.expiresAt || null,
    }

    await db.table(this.table).insert(dbRow)

    return new AccessToken({
      identifier: id,
      tokenableId: dbRow.tokenable_id,
      type: dbRow.type,
      prefix: this.prefix,
      secret: transientToken.secret,
      name: dbRow.name,
      hash: dbRow.hash,
      abilities,
      createdAt: now,
      updatedAt: now,
      lastUsedAt: null,
      expiresAt: dbRow.expires_at,
    })
  }
}
