import '@adonisjs/core/types/http'

type ParamValue = string | number | bigint | boolean

export type ScannedRoutes = {
  ALL: {
    'invitation_acceptance.store': { paramsTuple: [ParamValue]; params: {'token': ParamValue} }
    'email_verifications.update': { paramsTuple: [ParamValue]; params: {'token': ParamValue} }
    'password_policy.show': { paramsTuple?: []; params?: {} }
    'auth.new_account.store': { paramsTuple?: []; params?: {} }
    'auth.access_tokens.store': { paramsTuple?: []; params?: {} }
    'auth.password.forgot': { paramsTuple?: []; params?: {} }
    'auth.password.reset': { paramsTuple?: []; params?: {} }
    'account.profile.show': { paramsTuple?: []; params?: {} }
    'account.profile.update': { paramsTuple?: []; params?: {} }
    'account.password.update': { paramsTuple?: []; params?: {} }
    'account.email_verifications.store': { paramsTuple?: []; params?: {} }
    'account.access_tokens.destroy': { paramsTuple?: []; params?: {} }
    'workspaces.index': { paramsTuple?: []; params?: {} }
    'workspaces.store': { paramsTuple?: []; params?: {} }
    'workspaces.show': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'workspaces.update': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'workspaces.destroy': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'workspace_invitations.store': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'workspace_channels.index': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'channel_messages.index': { paramsTuple: [ParamValue,ParamValue]; params: {'workspaceId': ParamValue,'channelId': ParamValue} }
    'channel_messages.store': { paramsTuple: [ParamValue,ParamValue]; params: {'workspaceId': ParamValue,'channelId': ParamValue} }
  }
  GET: {
    'password_policy.show': { paramsTuple?: []; params?: {} }
    'account.profile.show': { paramsTuple?: []; params?: {} }
    'workspaces.index': { paramsTuple?: []; params?: {} }
    'workspaces.show': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'workspace_channels.index': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'channel_messages.index': { paramsTuple: [ParamValue,ParamValue]; params: {'workspaceId': ParamValue,'channelId': ParamValue} }
  }
  HEAD: {
    'password_policy.show': { paramsTuple?: []; params?: {} }
    'account.profile.show': { paramsTuple?: []; params?: {} }
    'workspaces.index': { paramsTuple?: []; params?: {} }
    'workspaces.show': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'workspace_channels.index': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'channel_messages.index': { paramsTuple: [ParamValue,ParamValue]; params: {'workspaceId': ParamValue,'channelId': ParamValue} }
  }
  POST: {
    'invitation_acceptance.store': { paramsTuple: [ParamValue]; params: {'token': ParamValue} }
    'auth.new_account.store': { paramsTuple?: []; params?: {} }
    'auth.access_tokens.store': { paramsTuple?: []; params?: {} }
    'auth.password.forgot': { paramsTuple?: []; params?: {} }
    'account.email_verifications.store': { paramsTuple?: []; params?: {} }
    'account.access_tokens.destroy': { paramsTuple?: []; params?: {} }
    'workspaces.store': { paramsTuple?: []; params?: {} }
    'workspace_invitations.store': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
    'channel_messages.store': { paramsTuple: [ParamValue,ParamValue]; params: {'workspaceId': ParamValue,'channelId': ParamValue} }
  }
  PUT: {
    'email_verifications.update': { paramsTuple: [ParamValue]; params: {'token': ParamValue} }
    'auth.password.reset': { paramsTuple?: []; params?: {} }
    'account.profile.update': { paramsTuple?: []; params?: {} }
    'account.password.update': { paramsTuple?: []; params?: {} }
  }
  PATCH: {
    'workspaces.update': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
  }
  DELETE: {
    'workspaces.destroy': { paramsTuple: [ParamValue]; params: {'workspaceId': ParamValue} }
  }
}
declare module '@adonisjs/core/types/http' {
  export interface RoutesList extends ScannedRoutes {}
}