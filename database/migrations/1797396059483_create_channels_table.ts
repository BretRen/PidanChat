import { BaseSchema } from '@adonisjs/lucid/schema'

export default class extends BaseSchema {
  protected tableName = 'channels'

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.string('id', 21).notNullable().primary()
      table
        .string('workspace_id', 21)
        .notNullable()
        .references('id')
        .inTable('workspaces')
        .onDelete('CASCADE')
      table.string('name', 80).notNullable()
      table.string('description', 500).nullable()
      table.boolean('is_private').notNullable().defaultTo(false)
      table
        .string('created_by_id', 21)
        .notNullable()
        .references('id')
        .inTable('users')
        .onDelete('RESTRICT')

      table.timestamp('created_at').notNullable()

      table.unique(['workspace_id', 'name'])
    })
  }

  async down() {
    this.schema.dropTable(this.tableName)
  }
}
