import emitter from '@adonisjs/core/services/emitter'
import logger from '@adonisjs/core/services/logger'

emitter.on('queued:mail:error', ({ error, mailerName }) => {
  logger.error(
    {
      mailer: mailerName,
      code: error?.code,
      responseCode: error?.responseCode,
      command: error?.command,
    },
    'Failed to send queued email'
  )
})
