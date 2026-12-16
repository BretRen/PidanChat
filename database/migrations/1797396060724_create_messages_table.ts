import { BaseSchema } from '@adonisjs/lucid/schema'

export default class extends BaseSchema {
  protected tableName = 'messages'

  async up() {
    this.schema.createTable(this.tableName, (table) => {
      table.string('id', 21).notNullable().primary()
      table
        .string('channel_id', 21)
        .notNullable()
        .references('id')
        .inTable('channels')
        .onDelete('CASCADE')
      table
        .string('topic_id', 21)
        .nullable()
        .references('id')
        .inTable('topics')
        .onDelete('RESTRICT')
      table
        .string('sender_id', 21)
        .notNullable()
        .references('id')
        .inTable('users')
        .onDelete('RESTRICT')
      table.text('content').notNullable()

      table.timestamp('created_at').notNullable()

      table.index(['channel_id', 'created_at'])
      table.index(['topic_id', 'created_at'])
      table.index(['sender_id'])
    })
  }

  async down() {
    this.schema.dropTable(this.tableName)
  }
}
