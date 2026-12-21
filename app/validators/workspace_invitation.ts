import vine from '@vinejs/vine'

export const createInvitationValidator = vine.create({
  email: vine.string().trim().toLowerCase().email().maxLength(254),
})
