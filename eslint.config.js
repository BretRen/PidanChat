import { configApp } from '@adonisjs/eslint-config'
import { astGrep } from '@adonisjs/eslint-ast-grep'
export default configApp(...astGrep('@adonisplus/flow/rules'), {
  ignores: ['frontend/**', '.tmp/**'],
})
