/* eslint-disable prettier/prettier */
import type { routes } from './index.ts'

export interface ApiDefinition {
  invitationAcceptance: {
    store: typeof routes['invitation_acceptance.store']
  }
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
    password: {
      forgot: typeof routes['auth.password.forgot']
      reset: typeof routes['auth.password.reset']
    }
  }
  account: {
    profile: {
      show: typeof routes['account.profile.show']
      update: typeof routes['account.profile.update']
    }
    password: {
      update: typeof routes['account.password.update']
    }
    emailVerifications: {
      store: typeof routes['account.email_verifications.store']
    }
    accessTokens: {
      destroy: typeof routes['account.access_tokens.destroy']
    }
  }
  workspaces: {
    index: typeof routes['workspaces.index']
    store: typeof routes['workspaces.store']
    show: typeof routes['workspaces.show']
    update: typeof routes['workspaces.update']
    destroy: typeof routes['workspaces.destroy']
  }
  workspaceInvitations: {
    store: typeof routes['workspace_invitations.store']
  }
  workspaceChannels: {
    index: typeof routes['workspace_channels.index']
  }
  channelMessages: {
    index: typeof routes['channel_messages.index']
    store: typeof routes['channel_messages.store']
  }
}
