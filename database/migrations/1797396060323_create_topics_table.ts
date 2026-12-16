import { BaseSchema } from '@adonisjs/lucid/schema'

export default class extends BaseSchema {
  protected tableName = 'topics'

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.string('id', 21).notNullable().primary()
      table
        .string('channel_id', 21)
        .notNullable()
        .references('id')
        .inTable('channels')
        .onDelete('CASCADE')
      table.string('title', 120).notNullable()
      table
        .string('created_by_id', 21)
        .notNullable()
        .references('id')
        .inTable('users')
        .onDelete('RESTRICT')
      table.boolean('is_archived').notNullable().defaultTo(false)

      table.timestamp('created_at').notNullable()

      table.unique(['channel_id', 'title'])
    })
  }

  async down() {
    this.schema.dropTable(this.tableName)
  }
}
