import vine from '@vinejs/vine'

export const createWorkspaceValidator = vine.create({
  name: vine.string().trim().minLength(3).maxLength(50),
  slug: vine
    .string()
    .trim()
    .minLength(3)
    .maxLength(50)
    .regex(/^[a-z0-9]+(?:-[a-z0-9]+)*$/),
})

export const updateWorkspaceValidator = vine.create({
  name: vine.string().trim().minLength(3).maxLength(50),
})
