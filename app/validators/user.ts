import vine from '@vinejs/vine'
import { passwordPolicy } from '#validators/password_policy'

// flow-allow flow-code-placement: the pack shares Vine field builders across account validators
const email = () => vine.string().trim().toLowerCase().email().maxLength(254)
const newEmail = () => email()
const password = () => vine.string().passwordPolicy(passwordPolicy)

export const loginValidator = vine.create({
  email: email(),
  password: vine.string(),
})

export const signupValidator = vine.create({
  nickname: vine.string().trim().maxLength(64).nullable().optional(),
  email: newEmail().unique({ table: 'users', column: 'email' }),
  password: password(),
  passwordConfirmation: password().sameAs('password'),
})

export const updateProfileValidator = vine.withMetaData<{ userId: string }>().create({
  nickname: vine.string().trim().maxLength(64).optional(),
  email: newEmail().unique({
    table: 'users',
    column: 'email',
    filter: async (db, _, field) => {
      await db.whereNot('id', field.meta.userId)
    },
  }),
})

export const changePasswordValidator = vine.create({
  currentPassword: vine.string(),
  password: password(),
  passwordConfirmation: vine.string().sameAs('password'),
})

export const forgotPasswordValidator = vine.create({
  email: email(),
})

export const resetPasswordValidator = vine.create({
  token: vine.string(),
  newPassword: password(),
})
