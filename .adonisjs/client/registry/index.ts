/* eslint-disable prettier/prettier */
import type { AdonisEndpoint } from '@tuyau/core/types'
import type { Registry } from './schema.d.ts'
import type { ApiDefinition } from './tree.d.ts'

export type { Route, Path } from './schema.d.ts'

const placeholder: any = {}

const routes = {
  'invitation_acceptance.store': {
    methods: ["POST"],
    pattern: '/api/v1/invitations/:token/accept',
    tokens: [[0,"api"],[0,"v1"],[0,"invitations"],[1,"token"],[0,"accept"]],
    types: placeholder as Registry['invitation_acceptance.store']['types'],
  },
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
  'auth.password.forgot': {
    methods: ["POST"],
    pattern: '/api/v1/auth/forgot-password',
    tokens: [[0,"api"],[0,"v1"],[0,"auth"],[0,"forgot-password"]],
    types: placeholder as Registry['auth.password.forgot']['types'],
  },
  'auth.password.reset': {
    methods: ["PUT"],
    pattern: '/api/v1/auth/reset-password',
    tokens: [[0,"api"],[0,"v1"],[0,"auth"],[0,"reset-password"]],
    types: placeholder as Registry['auth.password.reset']['types'],
  },
  'account.profile.show': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/account/profile',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"profile"]],
    types: placeholder as Registry['account.profile.show']['types'],
  },
  'account.profile.update': {
    methods: ["PUT"],
    pattern: '/api/v1/account/profile',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"profile"]],
    types: placeholder as Registry['account.profile.update']['types'],
  },
  'account.password.update': {
    methods: ["PUT"],
    pattern: '/api/v1/account/password',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"password"]],
    types: placeholder as Registry['account.password.update']['types'],
  },
  'account.email_verifications.store': {
    methods: ["POST"],
    pattern: '/api/v1/account/email-verifications',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"email-verifications"]],
    types: placeholder as Registry['account.email_verifications.store']['types'],
  },
  'account.access_tokens.destroy': {
    methods: ["POST"],
    pattern: '/api/v1/account/logout',
    tokens: [[0,"api"],[0,"v1"],[0,"account"],[0,"logout"]],
    types: placeholder as Registry['account.access_tokens.destroy']['types'],
  },
  'workspaces.index': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/workspaces',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"]],
    types: placeholder as Registry['workspaces.index']['types'],
  },
  'workspaces.store': {
    methods: ["POST"],
    pattern: '/api/v1/workspaces',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"]],
    types: placeholder as Registry['workspaces.store']['types'],
  },
  'workspaces.show': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/workspaces/:workspaceId',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"]],
    types: placeholder as Registry['workspaces.show']['types'],
  },
  'workspaces.update': {
    methods: ["PATCH"],
    pattern: '/api/v1/workspaces/:workspaceId',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"]],
    types: placeholder as Registry['workspaces.update']['types'],
  },
  'workspaces.destroy': {
    methods: ["DELETE"],
    pattern: '/api/v1/workspaces/:workspaceId',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"]],
    types: placeholder as Registry['workspaces.destroy']['types'],
  },
  'workspace_invitations.store': {
    methods: ["POST"],
    pattern: '/api/v1/workspaces/:workspaceId/invitations',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"],[0,"invitations"]],
    types: placeholder as Registry['workspace_invitations.store']['types'],
  },
  'workspace_channels.index': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/workspaces/:workspaceId/channels',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"],[0,"channels"]],
    types: placeholder as Registry['workspace_channels.index']['types'],
  },
  'channel_messages.index': {
    methods: ["GET","HEAD"],
    pattern: '/api/v1/workspaces/:workspaceId/channels/:channelId/messages',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"],[0,"channels"],[1,"channelId"],[0,"messages"]],
    types: placeholder as Registry['channel_messages.index']['types'],
  },
  'channel_messages.store': {
    methods: ["POST"],
    pattern: '/api/v1/workspaces/:workspaceId/channels/:channelId/messages',
    tokens: [[0,"api"],[0,"v1"],[0,"workspaces"],[1,"workspaceId"],[0,"channels"],[1,"channelId"],[0,"messages"]],
    types: placeholder as Registry['channel_messages.store']['types'],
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
