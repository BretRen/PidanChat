<script lang="ts">
	import { tick, untrack } from 'svelte';
	import { invalidate } from '$app/navigation';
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
	const latestId = $derived(messages.findLast((m) => !m.deletedAt)?.id);
	const joinedChannelId = $derived(activeChannel?.joined ? activeChannel.id : undefined);
	const historyChannelId = $derived(messages.at(-1)?.channelId);
	// Freeze the boundary for this visit, even after /read refreshes the sidebar.
	let entryUnreadId = $derived(
		joinedChannelId ? untrack(() => activeChannel?.firstUnreadId ?? null) : null
	);
	const dividerId = $derived.by(() => {
		if (!entryUnreadId || joinedChannelId !== historyChannelId) return;
		const start = messages.findIndex((m) => m.id === entryUnreadId);
		// The boundary can still be on an older page. Don't guess from unreadCount.
		if (start < 0) return;
		for (let i = start; i < messages.length; i++) {
			const message = messages[i];
			if (!message.deletedAt && message.sender.id !== user?.id) return message.id;
		}
	});
	let divider = $state<HTMLDivElement>();
	let seenBoundary = $state<string>();
	let manualChannel = $state<string>();
	let jumping = $state(false);
	let savingRead = $state(false);
	let acknowledged = '';
	const held = $derived(!!joinedChannelId && manualChannel === joinedChannelId);
	const waiting = $derived(
		!!entryUnreadId && seenBoundary !== entryUnreadId && (hasMore || !!dividerId)
	);
	const expected = $derived(activeChannel?.lastReadId);

	$effect(() => {
		if (!joinedChannelId) return;
		return () => {
			seenBoundary = manualChannel = undefined;
			acknowledged = '';
		};
	});

	$effect(() => {
		const boundary = entryUnreadId;
		if (!divider || !boundary || held) return;
		const observer = new IntersectionObserver(
			([entry]) => {
				if (entry.isIntersecting && entry.target === divider) seenBoundary = boundary;
			},
			{ root: log }
		);
		observer.observe(divider);
		return () => observer.disconnect();
	});

	export function clearUnread() {
		manualChannel = undefined;
		entryUnreadId = null;
	}

	async function jumpToUnread() {
		const channel = joinedChannelId;
		const boundary = entryUnreadId;
		if (!channel || !boundary || jumping) return;
		jumping = true;
		try {
			while (!dividerId && hasMore && loadOlder && !loadingOlder) {
				const first = messages[0]?.id;
				await loadOlder();
				await tick();
				if (channel !== joinedChannelId || boundary !== entryUnreadId || first === messages[0]?.id)
					return;
			}
			await tick();
			if (channel === joinedChannelId && boundary === entryUnreadId) {
				divider?.scrollIntoView({ block: 'start' });
			}
		} finally {
			jumping = false;
		}
	}

	async function changeRead(id: string | undefined, unread: boolean) {
		const channel = joinedChannelId;
		if (!channel || !id || savingRead) return;
		savingRead = true;
		const list = `/api/v1/workspaces/${workspace.id}/channels`;
		try {
			const res = await fetch(`${list}/${channel}/${unread ? 'unread' : 'read'}`, {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					Authorization: `Bearer ${pb.authStore.token}`
				},
				body: JSON.stringify({ message_id: id })
			});
			if (!res.ok) throw new Error(await apiErrorMessage(res));
			if (channel === joinedChannelId) {
				if (unread) {
					manualChannel = channel;
					entryUnreadId = id;
					seenBoundary = undefined;
				} else clearUnread();
			}
			await invalidate(list);
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Could not update read status.');
		} finally {
			savingRead = false;
		}
	}

	$effect(() => {
		const channelId = joinedChannelId;
		const id = latestId;
		if (
			!ready ||
			!channelId ||
			!id ||
			historyChannelId !== channelId ||
			held ||
			waiting ||
			jumping ||
			savingRead
		)
			return;
		const cursor = expected;
		if (cursor === id) return;
		const list = `/api/v1/workspaces/${workspace.id}/channels`;
		const url = `${list}/${channelId}/read`;
		const key = `${url}/${id}`;
		if (acknowledged === key) return;
		let timer: ReturnType<typeof setTimeout>;
		let pending = false;
		let disposed = false;

		function viewingLatest() {
			return (
				!document.hidden &&
				document.hasFocus() &&
				log?.clientHeight > 0 &&
				log.scrollHeight - log.scrollTop - log.clientHeight <= 2
			);
		}

		async function markRead() {
			if (disposed || pending || acknowledged === key || !viewingLatest()) return;
			pending = true;
			try {
				const response = await fetch(url, {
					method: 'POST',
					headers: {
						'Content-Type': 'application/json',
						Authorization: `Bearer ${pb.authStore.token}`
					},
					body: JSON.stringify({ message_id: id, expected_read_id: cursor })
				});
				if (response.status === 409) {
					await invalidate(list);
					return;
				}
				if (!response.ok) {
					if (!disposed) toast.error(await apiErrorMessage(response));
					return;
				}
				if (!disposed) acknowledged = key;
				await invalidate(list);
			} catch {
				if (!disposed) toast.error('Could not sync read status.');
			} finally {
				pending = false;
			}
		}

		function schedule() {
			clearTimeout(timer);
			if (viewingLatest()) timer = setTimeout(markRead, 500);
		}

		const events = new AbortController();
		const { signal } = events;
		log.addEventListener('scroll', schedule, { signal });
		window.addEventListener('focus', schedule, { signal });
		window.addEventListener('blur', schedule, { signal });
		document.addEventListener('visibilitychange', schedule, { signal });
		const observer = new ResizeObserver(schedule);
		observer.observe(log);
		schedule();
		return () => {
			disposed = true;
			clearTimeout(timer);
			events.abort();
			observer.disconnect();
		};
	});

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

{#if ready && (waiting || held || jumping)}
	<div class="flex shrink-0 items-center justify-between gap-2 bg-primary/10 px-4 py-1 text-sm">
		<button
			class="btn btn-ghost text-primary btn-sm"
			disabled={jumping || loadingOlder || savingRead}
			onclick={jumpToUnread}
		>
			{jumping ? 'Loading…' : 'Jump to unread'}
		</button>
		<button
			class="btn btn-ghost btn-sm"
			disabled={savingRead || jumping || !latestId}
			onclick={() => changeRead(latestId, false)}
		>
			Mark as read
		</button>
	</div>
{/if}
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

		{#if message.id === dividerId}
			<div
				bind:this={divider}
				class="my-2 flex shrink-0 items-center gap-2 text-xs font-semibold text-error"
			>
				<span class="h-px flex-1 bg-error/60"></span>
				New<span class="sr-only"> messages</span>
			</div>
		{/if}
		<MessageItem
			{message}
			{canEdit}
			{canDelete}
			onUnread={activeChannel?.joined &&
			message.sender.id !== user?.id &&
			message.createdAt >= activeChannel.joinedAt
				? () => changeRead(message.id, true)
				: undefined}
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
