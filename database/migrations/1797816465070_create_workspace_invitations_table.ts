import { BaseSchema } from '@adonisjs/lucid/schema'

export default class extends BaseSchema {
  protected tableName = 'workspace_invitations'

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.string('id', 21).primary().notNullable()
      table
        .string('workspace_id', 21)
        .notNullable()
        .references('id')
        .inTable('workspaces')
        .onDelete('CASCADE')
      table
        .string('created_by', 21)
        .notNullable()
        .references('id')
        .inTable('workspace_members')
        .onDelete('CASCADE')
      table.string('email', 254).notNullable()
      table.string('token_hash', 64).notNullable().unique()
      table.string('role', 16).notNullable().defaultTo('member')
      table.timestamp('expires_at').notNullable()
      table.timestamp('accepted_at').nullable()
      table.timestamp('created_at').notNullable()
      table.timestamp('updated_at').nullable()
      table.index(['workspace_id', 'email'])
      table.index(['created_by'])
    })
  }

  async down() {
    this.schema.dropTable(this.tableName)
  }
}
