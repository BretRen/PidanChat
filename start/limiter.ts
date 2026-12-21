import limiter from '@adonisjs/limiter/services/main'
export const formsThrottle = limiter.define('forms', (ctx) => {
  return limiter
    .allowRequests(10)
    .every('1 minute')
    .usingKey(`${ctx.route?.name ?? 'global'}_${ctx.request.ip()}`)
})

export const invitationThrottle = limiter.define('invitations', ({ auth }) => {
  return limiter
    .allowRequests(10)
    .every('1 minute')
    .usingKey(`invitations:${auth.getUserOrFail().id}`)
})
