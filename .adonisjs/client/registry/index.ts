/* eslint-disable prettier/prettier */
import type { AdonisEndpoint } from '@tuyau/core/types'
import type { Registry } from './schema.d.ts'
import type { ApiDefinition } from './tree.d.ts'

export type { Route, Path } from './schema.d.ts'

const placeholder: any = {}

const routes = {
  'email_verifications.update': {
    methods: ["PUT"],
    pattern: '/api/v1/email-verifications/:token',
    tokens: [[0,"api"],[0,"v1"],[0,"email-verifications"],[1,"token"]],
    types: placeholder as Registry['email_verifications.update']['types'],
  },
  'password_policy.show': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/password-policy',
    tokens: [[0,"api"],[0,"v1"],[0,"password-policy"]],
    types: placeholder as Registry['password_policy.show']['types'],
  },
  'auth.new_account.store': {
    methods: ["POST"],
    pattern: '/api/v1/auth/signup',
    tokens: [[0,"api"],[0,"v1"],[0,"auth"],[0,"signup"]],
    types: placeholder as Registry['auth.new_account.store']['types'],
  },
  'auth.access_tokens.store': {
    methods: ["POST"],
    pattern: '/api/v1/auth/login',
    tokens: [[0,"api"],[0,"v1"],[0,"auth"],[0,"login"]],
    types: placeholder as Registry['auth.access_tokens.store']['types'],
  },
  'profile.profile.show': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/account/profile',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"profile"]],
    types: placeholder as Registry['profile.profile.show']['types'],
  },
  'profile.profile.update': {
    methods: ["PUT"],
    pattern: '/api/v1/account/profile',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"profile"]],
    types: placeholder as Registry['profile.profile.update']['types'],
  },
  'profile.account_password.update': {
    methods: ["PUT"],
    pattern: '/api/v1/account/password',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"password"]],
    types: placeholder as Registry['profile.account_password.update']['types'],
  },
  'profile.email_verifications.store': {
    methods: ["POST"],
    pattern: '/api/v1/account/email-verifications',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"email-verifications"]],
    types: placeholder as Registry['profile.email_verifications.store']['types'],
  },
  'profile.access_tokens.destroy': {
    methods: ["POST"],
    pattern: '/api/v1/account/logout',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"logout"]],
    types: placeholder as Registry['profile.access_tokens.destroy']['types'],
  },
  'workspaces.workspaces.index': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/workspaces',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"]],
    types: placeholder as Registry['workspaces.workspaces.index']['types'],
  },
  'workspaces.workspaces.store': {
    methods: ["POST"],
    pattern: '/api/v1/workspaces',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"]],
    types: placeholder as Registry['workspaces.workspaces.store']['types'],
  },
  'workspaces.workspaces.show': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/workspaces/:id',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"id"]],
    types: placeholder as Registry['workspaces.workspaces.show']['types'],
  },
  'workspaces.workspaces.update': {
    methods: ["PATCH"],
    pattern: '/api/v1/workspaces/:id',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"id"]],
    types: placeholder as Registry['workspaces.workspaces.update']['types'],
  },
  'workspaces.workspaces.destroy': {
    methods: ["DELETE"],
    pattern: '/api/v1/workspaces/:id',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"id"]],
    types: placeholder as Registry['workspaces.workspaces.destroy']['types'],
  },
} as const satisfies Record<string, AdonisEndpoint>

export { routes }

export const registry = {
  routes,
  $tree: {} as ApiDefinition,
}

declare module '@tuyau/core/types' {
  export interface UserRegistry {
    routes: typeof routes
    $tree: ApiDefinition
  }
}
