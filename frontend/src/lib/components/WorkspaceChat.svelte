<script lang="ts">
	import { invalidate } from '$app/navigation';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { pb } from '#lib/pb.ts';
	import type { ChatChannel, Message, User, Workspace } from '#lib/type.ts';
	import WorkspaceSidebar from './WorkspaceSidebar.svelte';
	import ChannelHeader from './ChannelHeader.svelte';
	import MessageList from './MessageList.svelte';
	import MessageComposer from './MessageComposer.svelte';
	import BrowseChannels from './BrowseChannels.svelte';
	import DeleteChannelModal from './DeleteChannelModal.svelte';
	import ChannelSettings from './ChannelSettings.svelte';

	interface Props {
		workspace: Workspace;
		user?: User;
		channels: ChatChannel[];
		activeChannel?: ChatChannel;
		messages?: Message[];
		onSelect: (id: string) => void;
		onMessageDeleted: (id: string) => void;
		onMessageUpdated: (id: string, content: string) => void;
		onInvite?: () => void;
		onSend?: (event: SubmitEvent & { currentTarget: HTMLFormElement }) => void;
		sending?: boolean;
		error?: string;
		loadOlder?: () => Promise<void>;
		historyError: string;
		ready: boolean;
		loadingOlder: boolean;
		hasMore: boolean;
	}

	let {
		workspace,
		user,
		channels,
		activeChannel,
		messages = [],
		onSelect,
		onMessageDeleted,
		onMessageUpdated,
		onInvite,
		onSend,
		sending = false,
		error,
		loadOlder,
		historyError,
		ready,
		loadingOlder,
		hasMore
	}: Props = $props();
	let openChannelSetting = $state(false);
	let messageList: ReturnType<typeof MessageList>;
	let browsing = $state(false);
	let deletion = $state<ChatChannel>();
	let pendingId = $state('');
	let membershipError = $state('');

	function browse() {
		void invalidate(`/api/v1/workspaces/${workspace.id}/channels`);
		membershipError = '';
		browsing = true;
	}

	async function setChannelMembership(channelId: string, joined: boolean) {
		if (pendingId) return;
		pendingId = channelId;
		membershipError = '';
		const url = `/api/v1/workspaces/${workspace.id}/channels`;
		try {
			const response = await fetch(`${url}/${channelId}/membership`, {
				method: joined ? 'PUT' : 'DELETE',
				headers: { Authorization: `Bearer ${pb.authStore.token}` }
			});
			if (!response.ok) {
				membershipError = await apiErrorMessage(response);
				return;
			}
			// Pin the default selection so leaving it keeps the same history in preview.
			if (activeChannel?.id === channelId) onSelect(channelId);
			try {
				await invalidate(url);
				openChannelSetting = false;
			} catch {
				membershipError = 'Membership updated. Reload to refresh the channel list.';
			}
		} catch {
			membershipError = 'Could not update channel membership. Please try again.';
		} finally {
			pendingId = '';
		}
	}

	function selectChannel(id: string) {
		membershipError = '';
		browsing = false;
		onSelect(id);
	}
</script>

<div
	class="workspace-chat grid min-h-0 flex-1 grid-rows-[auto_minmax(0,1fr)] bg-base-100 md:grid-cols-[16rem_minmax(0,1fr)] md:grid-rows-1"
>
	<WorkspaceSidebar
		onAllRead={() => messageList.clearUnread()}
		{workspace}
		{user}
		{channels}
		{activeChannel}
		{browse}
		{onInvite}
		changing={!!pendingId}
		onSelect={selectChannel}
	/>
	<section aria-label="Conversation" class="flex min-h-0 min-w-0 flex-col bg-base-200">
		<ChannelHeader
			{activeChannel}
			{onInvite}
			changing={!!pendingId}
			onSettings={() => {
				membershipError = '';
				void invalidate(`/api/v1/workspaces/${workspace.id}/channels`);
				openChannelSetting = true;
			}}
		/>
		<MessageList
			bind:this={messageList}
			{workspace}
			{user}
			{activeChannel}
			{messages}
			{onMessageDeleted}
			{onMessageUpdated}
			{loadOlder}
			{historyError}
			{ready}
			{loadingOlder}
			{hasMore}
			{browse}
		/>
		<MessageComposer
			{activeChannel}
			{onSend}
			{sending}
			{error}
			{pendingId}
			membershipError={browsing || openChannelSetting ? '' : membershipError}
			onJoin={(id) => setChannelMembership(id, true)}
		/>
	</section>
</div>
<BrowseChannels
	open={browsing}
	onDelete={workspace.permissions.includes('channels.private.manage')
		? (channel) => {
				deletion = channel;
			}
		: undefined}
	{channels}
	{pendingId}
	errorMessage={membershipError}
	onClose={() => {
		browsing = false;
		membershipError = '';
	}}
	onJoin={(id) => setChannelMembership(id, true)}
	onSelect={selectChannel}
/>
{#if deletion}
	<DeleteChannelModal
		open
		channel={deletion}
		token={pb.authStore.token}
		workspaceId={workspace.id}
		onClose={() => (deletion = undefined)}
	/>
{/if}
{#if activeChannel}
	{#key activeChannel.id}
		<ChannelSettings
			channel={activeChannel}
			{workspace}
			changing={!!pendingId}
			{membershipError}
			onMembership={setChannelMembership}
			currentUserId={user?.id ?? pb.authStore.record?.id}
			token={pb.authStore.token}
			open={openChannelSetting}
			onClose={() => {
				openChannelSetting = false;
				membershipError = '';
			}}
		/>
	{/key}
{/if}
