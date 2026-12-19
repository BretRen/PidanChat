import '@adonisjs/core/types/http'

type ParamValue = string | number | bigint | boolean

export type ScannedRoutes = {
  ALL: {
    'email_verifications.update': { paramsTuple: [ParamValue]; params: {'token': ParamValue} }
    'password_policy.show': { paramsTuple?: []; params?: {} }
    'auth.new_account.store': { paramsTuple?: []; params?: {} }
    'auth.access_tokens.store': { paramsTuple?: []; params?: {} }
    'profile.profile.show': { paramsTuple?: []; params?: {} }
    'profile.profile.update': { paramsTuple?: []; params?: {} }
    'profile.account_password.update': { paramsTuple?: []; params?: {} }
    'profile.email_verifications.store': { paramsTuple?: []; params?: {} }
    'profile.access_tokens.destroy': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.index': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.store': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.show': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
    'workspaces.workspaces.update': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
    'workspaces.workspaces.destroy': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
  }
  GET: {
    'password_policy.show': { paramsTuple?: []; params?: {} }
    'profile.profile.show': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.index': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.show': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
  }
  HEAD: {
    'password_policy.show': { paramsTuple?: []; params?: {} }
    'profile.profile.show': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.index': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.show': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
  }
  PUT: {
    'email_verifications.update': { paramsTuple: [ParamValue]; params: {'token': ParamValue} }
    'profile.profile.update': { paramsTuple?: []; params?: {} }
    'profile.account_password.update': { paramsTuple?: []; params?: {} }
  }
  POST: {
    'auth.new_account.store': { paramsTuple?: []; params?: {} }
    'auth.access_tokens.store': { paramsTuple?: []; params?: {} }
    'profile.email_verifications.store': { paramsTuple?: []; params?: {} }
    'profile.access_tokens.destroy': { paramsTuple?: []; params?: {} }
    'workspaces.workspaces.store': { paramsTuple?: []; params?: {} }
  }
  PATCH: {
    'workspaces.workspaces.update': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
  }
  DELETE: {
    'workspaces.workspaces.destroy': { paramsTuple: [ParamValue]; params: {'id': ParamValue} }
  }
}
declare module '@adonisjs/core/types/http' {
  export interface RoutesList extends ScannedRoutes {}
}