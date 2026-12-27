<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import WorkspaceInvite from '#lib/components/WorkspaceInvite.svelte';
	import WorkspaceChat from '#lib/components/WorkspaceChat.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { ApiResponse, Message } from '#lib/type.ts';
	import type { PageProps } from './$types';

	import { pb } from '#lib/pb.ts';

	let { data }: PageProps = $props();

	const chat = $derived('loadError' in data ? undefined : data);

	let inviteOpen = $state(false);
	const canInvite = $derived(chat?.workspace.permissions.includes('members.invite'));

	let activeChannelId = $state<string | undefined>();
	const activeChannel = $derived(
		chat?.channels.find((c) => c.id === activeChannelId) ?? chat?.channels.find((c) => c.joined)
	);

	let messages = $state<Message[]>([]);
	let error = $state<string | undefined>();
	const pageSize = 50;
	let loadingOlder = $state(false);
	let hasMore = $state(false);
	let ready = $state(false);
	let historyError = $state('');
	let sending = $state(false);
	let loadOlder = $state<() => Promise<void>>();
	let messageRevision = 0;
	// hhhh good morning! good night, good bye
	function handleMessageUpdated(id: string, content: string) {
		const message = messages.find((item) => item.id === id);
		if (!message || message.deletedAt || message.content === content) return;
		messageRevision++;
		message.content = content;
		// PATCH returns 204. Use a local timestamp until the server refresh arrives.
		message.editedAt = new Date().toISOString();
	}

	function handleMessageDeleted(id: string, deletedAt = new Date().toISOString()) {
		const message = messages.find((item) => item.id === id);
		if (!message || message.deletedAt) return;
		messageRevision++;
		message.content = 'This message has been deleted.';
		message.deletedAt = deletedAt;
	}

	let refreshMessages: (() => void) | undefined;

	// Editing channel metadata must not reset the loaded history or subscription.
	const currentChannelId = $derived(activeChannel?.id);
	const workspaceId = $derived(chat?.workspace.id);
	const authToken = $derived(chat?.token);

	$effect(() => {
		const channelId = currentChannelId;
		const token = authToken;
		messages = [];
		error = undefined;
		historyError = '';
		loadingOlder = false;
		hasMore = false;
		ready = false;
		sending = false;
		if (!channelId || !workspaceId || !token) return;

		const url = `/api/v1/workspaces/${workspaceId}/channels/${channelId}/messages`;
		const controller = new AbortController();
		const { signal } = controller;
		let refreshing = false;
		let queued = false;
		let revision = 0;

		async function fetchPage(before?: string) {
			const res = await fetch(before ? url + '?before=' + encodeURIComponent(before) : url, {
				headers: { Accept: 'application/json', Authorization: `Bearer ${token}` },
				signal
			});
			if (!res.ok) {
				if (!signal.aborted && [401, 403, 404].includes(res.status)) {
					revision++;
					messages = [];
					ready = false;
					hasMore = false;
					historyError = '';
				}
				throw new Error(await apiErrorMessage(res));
			}
			const { data }: ApiResponse<Message[]> = await res.json();
			return data;
		}

		loadOlder = async () => {
			const before = messages[0]?.id;
			if (signal.aborted || !before || !hasMore || loadingOlder) return;
			const start = revision;
			loadingOlder = true;
			historyError = '';
			try {
				const older = await fetchPage(before);
				if (signal.aborted || start !== revision || messages[0]?.id !== before) return;
				messages = [...older, ...messages];
				hasMore = older.length === pageSize;
			} catch (err) {
				if (signal.aborted) return;
				const reason = err instanceof Error ? err.message : 'Unable to load older messages.';
				if (ready) historyError = reason;
				else error = reason;
			} finally {
				if (!signal.aborted) loadingOlder = false;
			}
		};

		// Coalesce bursts of SSE events without dropping a refresh during a request.
		async function syncLatest() {
			if (signal.aborted) return;
			if (refreshing) {
				queued = true;
				return;
			}
			refreshing = true;
			const messagesAtStart = messageRevision;
			const start = revision;
			try {
				let page = await fetchPage();
				if (signal.aborted || start !== revision) return;
				const newest = messages.at(-1)?.id;
				const pages = [page];
				while (newest && page.length === pageSize && !page.some((item) => item.id === newest)) {
					page = await fetchPage(page[0].id);
					if (signal.aborted || start !== revision) return;
					pages.push(page);
				}
				// An in-flight history response may predate a successful edit or deletion.
				if (messagesAtStart !== messageRevision) {
					queued = true;
					return;
				}
				const incoming = pages.reverse().flat();
				const overlap = incoming.length
					? messages.findIndex((item) => item.id === incoming[0].id)
					: -1;
				if (overlap < 0 || page.length < pageSize) {
					messages = incoming;
					hasMore = page.length === pageSize;
				} else {
					messages = [...messages.slice(0, overlap), ...incoming];
				}
				ready = true;
				error = undefined;
			} catch (err) {
				if (signal.aborted) return;
				error = err instanceof Error ? err.message : 'Unable to load messages. Please try again.';
			} finally {
				refreshing = false;
				if (queued) {
					queued = false;
					void syncLatest();
				}
			}
		}

		const refresh = () => {
			if (!document.hidden) void syncLatest();
		};
		refreshMessages = syncLatest;
		void syncLatest();
		const sub = pb
			.collection('messages')
			.subscribe<{ id: string; deleted_at?: string }>(
				'*',
				({ record }) => {
					if (signal.aborted) return;
					// A deleted message may be older than the latest history page.
					if (record.deleted_at) handleMessageDeleted(record.id, record.deleted_at);
					refresh();
				},
				{
					filter: pb.filter('channel_id = {:channelId}', { channelId }),
					fields: 'id,deleted_at'
				}
			)
			.then((unsubscribe) => {
				if (signal.aborted) void unsubscribe();
				else refresh();
				return unsubscribe;
			})
			.catch(() => undefined);
		const reconnect = pb.realtime.subscribe('PB_CONNECT', refresh).catch(() => undefined);
		const timer = setInterval(refresh, 30000);
		document.addEventListener('visibilitychange', refresh);
		return () => {
			controller.abort();
			refreshMessages = undefined;
			loadOlder = undefined;
			clearInterval(timer);
			document.removeEventListener('visibilitychange', refresh);
			void sub.then((fn) => fn?.());
			void reconnect.then((fn) => fn?.());
		};
	});
	function handleSelectChannel(id: string) {
		activeChannelId = id;
	}

	async function handleSendMessage(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
		const form = event.currentTarget;
		const content = String(new FormData(form).get('content') ?? '').trim();
		if (!content || !chat || !activeChannel?.joined || sending) return;

		const token = chat.token;
		if (!token) return;

		const channelId = activeChannel.id;
		const refresh = refreshMessages;
		if (!refresh) return;
		sending = true;
		error = undefined;

		try {
			const res = await fetch(
				`/api/v1/workspaces/${chat.workspace.id}/channels/${channelId}/messages`,
				{
					method: 'POST',
					headers: {
						Accept: 'application/json',
						'Content-Type': 'application/json',
						Authorization: `Bearer ${token}`
					},
					body: JSON.stringify({ content })
				}
			);
			if (!res.ok) throw new Error(await apiErrorMessage(res));
			if (refresh !== refreshMessages) return;
			form.reset();
			refresh();
		} catch (err) {
			if (refresh !== refreshMessages) return;
			error = err instanceof Error ? err.message : 'Unable to send the message. Please try again.';
		} finally {
			if (refresh === refreshMessages) sending = false;
		}
	}
</script>

<svelte:head>
	<title>{chat?.workspace.name ?? 'Workspace'} · PidanChat</title>
</svelte:head>

{#if 'loadError' in data}
	<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
		<div class="w-full max-w-lg bg-base-100">
			<div
				role="alert"
				class="alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-error"
			>
				<span class="min-w-0 flex-1">{data.loadError}</span>
				<button class="btn btn-ghost btn-error btn-sm" onclick={() => goto(resolve('/dashboard'))}>
					Return to Dashboard
				</button>
			</div>
		</div>
	</div>
{:else}
	<WorkspaceChat
		workspace={data.workspace}
		channels={data.channels}
		user={data.user}
		{activeChannel}
		{messages}
		{error}
		onInvite={canInvite ? () => (inviteOpen = true) : undefined}
		onSelect={handleSelectChannel}
		onMessageUpdated={handleMessageUpdated}
		onMessageDeleted={handleMessageDeleted}
		onSend={data.workspace.permissions.includes('messages.send') ? handleSendMessage : undefined}
		{sending}
		{loadOlder}
		{loadingOlder}
		{hasMore}
		{historyError}
		{ready}
	/>
	{#if canInvite && data.token && inviteOpen}
		{#key data.workspace.id}
			<WorkspaceInvite
				workspace={data.workspace}
				token={data.token}
				onClose={() => (inviteOpen = false)}
			/>
		{/key}
	{/if}
{/if}
