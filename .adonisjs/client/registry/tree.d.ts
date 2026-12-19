/* eslint-disable prettier/prettier */
import type { routes } from './index.ts'

export interface ApiDefinition {
  emailVerifications: {
    update: typeof routes['email_verifications.update']
  }
  passwordPolicy: {
    show: typeof routes['password_policy.show']
  }
  auth: {
    newAccount: {
      store: typeof routes['auth.new_account.store']
    }
    accessTokens: {
      store: typeof routes['auth.access_tokens.store']
    }
  }
  profile: {
    profile: {
      show: typeof routes['profile.profile.show']
      update: typeof routes['profile.profile.update']
    }
    accountPassword: {
      update: typeof routes['profile.account_password.update']
    }
    emailVerifications: {
      store: typeof routes['profile.email_verifications.store']
    }
    accessTokens: {
      destroy: typeof routes['profile.access_tokens.destroy']
    }
  }
  workspaces: {
    workspaces: {
      index: typeof routes['workspaces.workspaces.index']
      store: typeof routes['workspaces.workspaces.store']
      show: typeof routes['workspaces.workspaces.show']
      update: typeof routes['workspaces.workspaces.update']
      destroy: typeof routes['workspaces.workspaces.destroy']
    }
  }
}
