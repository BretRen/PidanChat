import vine from '@vinejs/vine'

export const sendMessage = vine.create({
  content: vine.string().trim().minLength(1).maxLength(4000),
})
