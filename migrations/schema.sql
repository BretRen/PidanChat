CREATE TABLE workspaces (
 id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, slug TEXT UNIQUE NOT NULL,
 owner_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT, created_at TEXT NOT NULL);
CREATE TABLE workspace_members (
 id TEXT PRIMARY KEY NOT NULL, workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT, status INTEGER NOT NULL DEFAULT 1,
 joined_at TEXT NOT NULL, UNIQUE(workspace_id,user_id), UNIQUE(workspace_id,id));
CREATE INDEX memberships_by_user ON workspace_members(user_id,status);
CREATE TABLE workspace_roles (
 id TEXT PRIMARY KEY NOT NULL, workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 key TEXT NOT NULL, name TEXT NOT NULL, permissions TEXT NOT NULL, is_system INTEGER NOT NULL DEFAULT 0,
 UNIQUE(workspace_id,key), UNIQUE(workspace_id,id));
CREATE TABLE workspace_member_roles (
 workspace_id TEXT NOT NULL,membership_id TEXT NOT NULL,role_id TEXT NOT NULL,
 PRIMARY KEY(membership_id,role_id),
 FOREIGN KEY(workspace_id,membership_id) REFERENCES workspace_members(workspace_id,id) ON DELETE CASCADE,
 FOREIGN KEY(workspace_id,role_id) REFERENCES workspace_roles(workspace_id,id) ON DELETE CASCADE);
CREATE INDEX assignments_by_role ON workspace_member_roles(role_id);
CREATE TABLE workspace_invitations (
 id TEXT PRIMARY KEY NOT NULL,workspace_id TEXT NOT NULL,created_by TEXT NOT NULL,
 email TEXT NOT NULL, token_hash TEXT NOT NULL UNIQUE, expires_at TEXT NOT NULL,created_at TEXT NOT NULL,
 accepted_at TEXT, revoked_at TEXT,
 FOREIGN KEY(workspace_id,created_by) REFERENCES workspace_members(workspace_id,id) ON DELETE CASCADE);
CREATE INDEX invitations_by_creator ON workspace_invitations(created_by,created_at);
CREATE TABLE channels (
 id TEXT PRIMARY KEY NOT NULL,workspace_id TEXT NOT NULL REFERENCES workspaces(id) ON DELETE CASCADE,
 name TEXT NOT NULL, description TEXT, is_private INTEGER NOT NULL DEFAULT 0,
 created_by_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,created_at TEXT NOT NULL,UNIQUE(workspace_id,name));
CREATE TABLE channel_members (
 id TEXT PRIMARY KEY NOT NULL, channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
 user_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,joined_at TEXT NOT NULL,UNIQUE(channel_id,user_id));
CREATE TABLE topics (
 id TEXT PRIMARY KEY NOT NULL, channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
 title TEXT NOT NULL,created_by_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 is_archived INTEGER NOT NULL,created_at TEXT NOT NULL,UNIQUE(channel_id,id));
CREATE TABLE messages (
 seq INTEGER PRIMARY KEY AUTOINCREMENT, id TEXT NOT NULL UNIQUE,channel_id TEXT NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
 topic_id TEXT, sender_id TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,content TEXT NOT NULL,created_at TEXT NOT NULL,
 FOREIGN KEY(channel_id,topic_id) REFERENCES topics(channel_id,id) ON DELETE CASCADE);
CREATE INDEX message_history ON messages(channel_id,seq);
