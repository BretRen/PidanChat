import { BaseSchema } from '@adonisjs/lucid/schema'

export default class extends BaseSchema {
  protected tableName = 'workspace_members'

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.string('id', 21).notNullable().primary()
      table
        .string('workspace_id', 21)
        .notNullable()
        .references('id')
        .inTable('workspaces')
        .onDelete('CASCADE')
      table
        .string('user_id', 21)
        .notNullable()
        .references('id')
        .inTable('users')
        .onDelete('CASCADE')
      table.string('role', 16).notNullable().defaultTo('member')
      table.timestamp('joined_at').notNullable().defaultTo(this.now())

      table.unique(['workspace_id', 'user_id'])
      table.index(['user_id'])
    })
  }

  async down() {
    this.schema.dropTable(this.tableName)
  }
}
