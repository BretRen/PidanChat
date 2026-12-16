import { nanoid } from 'nanoid'

export const NANOID_LENGTH = 21

/**
 * Generate an application-side primary key. Every table in this app uses
 * string IDs, so Lucid models call this before inserting a new row.
 */
export function createId() {
  return nanoid(NANOID_LENGTH)
}

/**
 * Default display name for users that did not choose a nickname.
 */
export function createNickname() {
  return nanoid(NANOID_LENGTH)
}
