import type { ChatChannel, Workspace } from './type.ts';

export function channelPermissions(workspace: Workspace, channel: ChatChannel) {
	const grants = workspace.permissions;
	const manage = grants.includes(channel.isPrivate ? 'channels.private.manage' : 'channels.manage');
	const accessible = !channel.isPrivate || channel.joined;
	const manager = channel.myRole === 'manager';
	return {
		edit: accessible && (manage || manager),
		members:
			accessible &&
			(manager ||
				grants.includes(channel.isPrivate ? 'channels.private.manage' : 'channels.members.manage')),
		delete: manage && channel.name !== 'general'
	};
}
