import { nanoid } from 'nanoid'

export const NANOID_LENGTH = 21

/**
 * Generate an application-side primary key. Every table in this app uses
 * string IDs, so Lucid models call this before inserting a new row.
 */
/* eslint-disable ast-grep/exported-functions-are-factories */
// flow-allow flow-code-placement: Lucid primary keys require a shared string generator instead of a class factory.
export function createId() {
  return nanoid(NANOID_LENGTH)
}
/* eslint-enable ast-grep/exported-functions-are-factories */

/**
 * Default display name for users that did not choose a nickname.
 */
/* eslint-disable ast-grep/exported-functions-are-factories */
// flow-allow flow-code-placement: the nickname default must return a plain string for the user column.
export function createNickname() {
  return nanoid(NANOID_LENGTH)
}
/* eslint-enable ast-grep/exported-functions-are-factories */
