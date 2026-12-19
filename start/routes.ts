/*
|--------------------------------------------------------------------------
| Routes file
|--------------------------------------------------------------------------
|
| The routes file is used for defining the HTTP routes.
|
*/

import { formsThrottle } from '#start/limiter'
import { middleware } from '#start/kernel'
import router from '@adonisjs/core/services/router'
import { controllers } from '#generated/controllers'

router.get('/', () => {
  return { hello: 'world' }
})

router
  .group(() => {
    router.put('email-verifications/:token', [controllers.EmailVerifications, 'update'])
    router.get('password-policy', [controllers.PasswordPolicy, 'show'])

    router
      .group(() => {
        router.post('signup', [controllers.NewAccount, 'store']).use(formsThrottle)
        router.post('login', [controllers.AccessTokens, 'store'])
      })
      .prefix('auth')
      .as('auth')

    router
      .group(() => {
        router.get('profile', [controllers.Profile, 'show'])
        router.put('profile', [controllers.Profile, 'update'])
        router.put('password', [controllers.AccountPassword, 'update'])

        router.post('email-verifications', [controllers.EmailVerifications, 'store'])
        router.post('logout', [controllers.AccessTokens, 'destroy'])
      })
      .prefix('account')
      .as('profile')
      .use(middleware.auth())
    router
      .group(() => {
        router.get('', [controllers.Workspaces, 'index'])
        router.post('', [controllers.Workspaces, 'store'])
        router.get(':id', [controllers.Workspaces, 'show'])
        router.patch(':id', [controllers.Workspaces, 'update'])
        router.delete(':id', [controllers.Workspaces, 'destroy'])
      })
      .prefix('workspaces')
      .as('workspaces')
      .use(middleware.auth())
      .use(middleware.verifiedAccount())
  })
  .prefix('/api/v1')
