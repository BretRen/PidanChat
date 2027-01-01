export interface ApiResponse<T> {
	data: T;
}

export interface Person {
	id: string;
	nickname: string;
	initials: string;
}

export interface User {
	id: string;
	name: string;
	email: string;
	verified: boolean;
	created: string;
	updated: string;
}

export interface UserData {
	user?: User;
	token?: string;
}

export type WorkspaceRole = 'owner' | 'admin' | 'member';

export interface Workspace {
	id: string;
	name: string;
	slug: string;
	ownerId: string;
	role: WorkspaceRole;
	permissions: Permission[];
	membershipId: string;
	createdAt: string;
}

export type ChannelRole = 'member' | 'manager';

export interface Channel {
	id: string;
	workspaceId: string;
	name: string;
	description: string | null;
	isPrivate: boolean;
	joined: boolean;
	myRole: ChannelRole | null;
	unreadCount: number;
	firstUnreadId: string | null;
	lastReadId: string;
	joinedAt: string;
	createdAt: string;
}

export type ChatChannel = Pick<
	Channel,
	| 'id'
	| 'name'
	| 'joined'
	| 'myRole'
	| 'isPrivate'
	| 'unreadCount'
	| 'firstUnreadId'
	| 'lastReadId'
	| 'joinedAt'
> &
	Partial<Pick<Channel, 'description'>>;

export interface Message {
	id: string;
	channelId: string;

	content: string;
	createdAt: string;
	deletedAt: string;
	editedAt: string;
	sender: Person;
}

export interface MenuItem {
	id: string;
	label: string;
	danger?: boolean;
	disabled?: boolean;
	dividerBefore?: boolean;
	onclick?: () => void;
}

export type ToastVariant = 'info' | 'success' | 'warning' | 'error';

export interface ToastItem {
	id: string;
	message: string;
	variant: ToastVariant;
	duration: number;
}

export type Permission =
	| 'workspace.update'
	| 'members.invite'
	| 'members.remove'
	| 'channels.manage'
	| 'channels.private.create'
	| 'channels.private.manage'
	| 'messages.send'
	| 'messages.manage'
	| 'channels.members.manage';

export interface RealtimeMessage {
	id: string;
	channel_id: string;
	content: string;
	created_at: string;
	edited_at: string;
	deleted_at: string;
	sender: Message['sender'];
}
