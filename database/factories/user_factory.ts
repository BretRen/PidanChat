import factory from '@adonisjs/lucid/factories'
import User from '#models/user'

export const UserFactory = factory
  .define(User, ({ faker }) => ({
    nickname: faker.person.fullName(),
    email: faker.internet.email().toLowerCase(),
    password: 'Corr3ct-Horse-Battery-Staple!',
    unverifiedEmail: faker.internet.email().toLowerCase(),
  }))
  .state('verified', (user) => {
    user.unverifiedEmail = null
  })
  .build()
