export interface ApiResponse<T> {
	data: T;
}

export interface Person {
	id: string;
	nickname: string;
	initials: string;
}

export interface User extends Person {
	email: string;
	unverifiedEmail: string | null;
	createdAt: string;
	updatedAt: string | null;
}

export interface UserData {
	user?: User;
	token?: string;
}

export interface AuthData {
	user: User;
	token: string;
	status?: 'authenticated';
}

export type WorkspaceRole = 'owner' | 'admin' | 'member';

export interface Workspace {
	id: string;
	name: string;
	slug: string;
	ownerId: string;
	role: WorkspaceRole;
	permissions: string[];
	membershipId: string;
	createdAt: string;
}

export interface Channel {
	id: string;
	workspaceId: string;
	name: string;
	description: string | null;
	isPrivate: boolean;
	createdAt: string;
}

export type ChatChannel = Pick<Channel, 'id' | 'name'> & Partial<Pick<Channel, 'description'>>; // Actually I even don't know what it is

export interface Message {
	id: string;
	channelId: string;
	sequence: number;
	content: string;
	createdAt: string;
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
