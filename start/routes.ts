/*
|--------------------------------------------------------------------------
| Routes file
|--------------------------------------------------------------------------
|
| The routes file is used for defining the HTTP routes.
|
*/

import { formsThrottle, invitationThrottle } from '#start/limiter'
import { middleware } from '#start/kernel'
import router from '@adonisjs/core/services/router'
import { controllers } from '#generated/controllers'

router.get('/', () => {
  return { hello: 'world' }
})

router
  .group(() => {
    router
      .post('invitations/:token/accept', [controllers.InvitationAcceptance, 'store'])
      .use(middleware.auth())
      .use(middleware.verifiedAccount())

    router.put('email-verifications/:token', [controllers.EmailVerifications, 'update'])
    router.get('password-policy', [controllers.PasswordPolicy, 'show'])

    router
      .group(() => {
        router.post('signup', [controllers.NewAccount, 'store']).use(formsThrottle)
        router.post('login', [controllers.AccessTokens, 'store'])
        router.post('forgot-password', [controllers.PasswordResets, 'store']).as('password.forgot')
        router
          .put('reset-password', [controllers.PasswordResets, 'update'])
          .use(formsThrottle)
          .as('password.reset')
      })
      .prefix('auth')
      .as('auth')

    router
      .group(() => {
        router.get('profile', [controllers.Profile, 'show'])
        router.put('profile', [controllers.Profile, 'update'])
        router.put('password', [controllers.AccountPassword, 'update']).as('password.update')

        router.post('email-verifications', [controllers.EmailVerifications, 'store'])
        router.post('logout', [controllers.AccessTokens, 'destroy'])
      })
      .prefix('account')
      .as('account')
      .use(middleware.auth())
    router
      .group(() => {
        // Workspace
        router.get('', [controllers.Workspaces, 'index'])
        router.post('', [controllers.Workspaces, 'store']).use(middleware.verifiedAccount())
        router.get(':workspaceId', [controllers.Workspaces, 'show'])
        router
          .patch(':workspaceId', [controllers.Workspaces, 'update'])
          .use(middleware.verifiedAccount())
        router
          .delete(':workspaceId', [controllers.Workspaces, 'destroy'])
          .use(middleware.verifiedAccount())

        router
          .post(':workspaceId/invitations', [controllers.WorkspaceInvitations, 'store'])
          .use(middleware.verifiedAccount())
          .use(invitationThrottle)

        // Channel
        router
          .get(':workspaceId/channels', [controllers.WorkspaceChannels, 'index'])
          .use(middleware.workspaceMember())

        // Message
        router
          .get(':workspaceId/channels/:channelId/messages', [controllers.ChannelMessages, 'index'])
          .use(middleware.verifiedAccount())
          .use(middleware.workspaceMember())

        router
          .post(':workspaceId/channels/:channelId/messages', [controllers.ChannelMessages, 'store'])
          .use(middleware.verifiedAccount())
          .use(middleware.workspaceMember())
      })
      .prefix('workspaces')
      .use(middleware.auth())
  })
  .prefix('/api/v1')
