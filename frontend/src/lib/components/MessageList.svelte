<script lang="ts">
	import { tick } from 'svelte';
	import Compass from '@lucide/svelte/icons/compass';
	import type { Workspace, ChatChannel, User, Message } from '#lib/type.ts';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { pb } from '#lib/pb.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import MessageItem from './MessageItem.svelte';
	import DeleteMessageModal from './DeleteMessageModal.svelte';

	let {
		workspace,
		user,
		activeChannel,
		messages,
		onMessageDeleted,
		onMessageUpdated,
		loadOlder,
		historyError,
		ready,
		loadingOlder,
		hasMore,
		browse
	}: {
		workspace: Workspace;
		user?: User;
		activeChannel?: ChatChannel;
		messages: Message[];
		onMessageDeleted: (id: string) => void;
		onMessageUpdated: (id: string, content: string) => void;
		loadOlder?: () => Promise<void>;
		historyError: string;
		ready: boolean;
		loadingOlder: boolean;
		hasMore: boolean;

		browse: () => void;
	} = $props();
	let log: HTMLDivElement;

	$effect.pre(() => {
		const first = messages[0]?.id;
		if (!first || !log) return;
		const anchor = log.querySelector('article');
		const top = anchor?.getBoundingClientRect().top;
		const follow = log.scrollHeight - log.scrollTop - log.clientHeight < 80;
		void tick().then(() => {
			if (!log || first !== messages[0]?.id) return;
			if (!anchor || !anchor.isConnected) {
				log.scrollTop = log.scrollHeight;
			} else if (anchor !== log.querySelector('article') && top !== undefined) {
				log.scrollTop += anchor.getBoundingClientRect().top - top;
			} else if (follow) {
				log.scrollTop = log.scrollHeight;
			}
		});
	});
	let updateMessageId = $state('');
	let pendingEdit = $state<AbortController>();
	let deleteId = $state('');
	const deleteTarget = $derived(
		deleteId ? messages.find((m) => m.id === deleteId && !m.deletedAt) : undefined
	);
	const editingChannelId = $derived(activeChannel?.id);

	$effect(() => {
		if (!editingChannelId) return;
		return () => {
			deleteId = '';
			pendingEdit?.abort();
			pendingEdit = undefined;
			cancelEdit();
		};
	});

	function cancelEdit() {
		updateMessageId = '';
	}
	async function saveMessage(id: string, content: string) {
		if (!activeChannel || pendingEdit || id !== updateMessageId) return;
		const controller = new AbortController();
		pendingEdit = controller;
		const { signal } = controller;
		try {
			const response = await fetch(
				`/api/v1/workspaces/${workspace.id}/channels/${activeChannel.id}/messages/${id}`,
				{
					method: 'PATCH',
					signal,
					headers: {
						Accept: 'application/json',
						'Content-Type': 'application/json',
						Authorization: `Bearer ${pb.authStore.token}`
					},
					body: JSON.stringify({ content })
				}
			);
			if (!response.ok) {
				const reason = await apiErrorMessage(response);
				if (!signal.aborted) toast.error(reason);
				return;
			}
			if (signal.aborted) return;
			onMessageUpdated(id, content);
			cancelEdit();
		} catch {
			if (!signal.aborted) toast.error('Edit failed');
		} finally {
			if (pendingEdit === controller) pendingEdit = undefined;
		}
	}
</script>

<div
	role="log"
	aria-label="Messages"
	class="flex min-h-0 flex-1 flex-col overflow-y-auto overscroll-contain px-4 py-5 md:px-6"
	bind:this={log}
	style="overflow-anchor: none"
	onscroll={() => {
		if (log.scrollTop <= 200 && hasMore && !loadingOlder && !historyError) void loadOlder?.();
	}}
>
	{#if !activeChannel}
		<div class="m-auto flex flex-col items-center gap-3 text-center">
			<Compass size={36} class="text-primary" />
			<h3 class="text-xl font-bold">No channels joined yet</h3>
			<p class="text-sm text-base-content/65">Browse channels to find a conversation.</p>
			<button class="btn btn-primary" onclick={browse}>Browse Channels</button>
		</div>
	{:else if hasMore}
		<div class="flex h-10 shrink-0 items-center justify-center">
			{#if historyError}<span class="truncate text-xs text-error" role="alert">
					{historyError}
				</span>{/if}
			<button
				type="button"
				class="btn btn-ghost btn-sm"
				disabled={loadingOlder}
				onclick={() => loadOlder?.()}
			>
				{#if loadingOlder}<span class="loading loading-sm"></span>Loading…
				{:else if historyError}Retry
				{:else}Load older messages{/if}
			</button>
		</div>
	{:else if activeChannel && ready}
		<div class="mt-auto flex shrink-0 flex-col gap-2 pb-3">
			<h3 class="text-2xl font-bold tracking-tight wrap-anywhere">
				Welcome to #{activeChannel.name}
			</h3>
			<p class="text-sm text-base-content/65">Start the conversation with your team.</p>
		</div>
	{/if}
	{#each messages as message (message.id)}
		{@const canEdit =
			!message.deletedAt &&
			message.sender.id === user?.id &&
			!!activeChannel?.joined &&
			workspace.permissions.includes('messages.send')}
		{@const canDelete =
			!message.deletedAt &&
			(message.sender.id === user?.id || workspace.permissions.includes('messages.manage'))}

		<MessageItem
			{message}
			{canEdit}
			{canDelete}
			editing={updateMessageId === message.id}
			saving={!!pendingEdit}
			onEdit={() => (updateMessageId = message.id)}
			onCancel={cancelEdit}
			onSave={(content) => saveMessage(message.id, content)}
			onDelete={() => (deleteId = message.id)}
		/>
	{/each}
</div>
{#if deleteTarget}
	<DeleteMessageModal
		message={deleteTarget}
		workspaceId={workspace.id}
		onClose={() => (deleteId = '')}
		onDeleted={(id) => {
			if (updateMessageId === id) cancelEdit();
			deleteId = '';
			onMessageDeleted(id);
		}}
	/>
{/if}
