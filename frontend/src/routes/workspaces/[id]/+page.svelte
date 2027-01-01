<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import WorkspaceInvite from '#lib/components/WorkspaceInvite.svelte';
	import WorkspaceChat from '#lib/components/WorkspaceChat.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { ApiResponse, Message, RealtimeMessage } from '#lib/type.ts';
	import type { PageProps } from './$types';

	import { pb } from '#lib/pb.ts';

	let { data }: PageProps = $props();

	const chat = $derived('loadError' in data ? undefined : data);

	let inviteOpen = $state(false);
	const canInvite = $derived(chat?.workspace.permissions.includes('members.invite'));

	let activeChannelId = $state<string | undefined>();
	const activeChannel = $derived(
		chat?.channels.find((c) => c.id === activeChannelId && (!c.isPrivate || c.joined)) ??
			chat?.channels.find((c) => c.joined)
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

	// Keep counts server-authoritative: deletes and reads on other devices can lower them.
	$effect(() => {
		const id = workspaceId;
		if (!id || !authToken) return;
		let stopped = false;
		let timer: ReturnType<typeof setTimeout> | undefined;
		function refreshCounts() {
			if (stopped || document.hidden || timer !== undefined) return;
			timer = setTimeout(() => {
				timer = undefined;
				void invalidate(`/api/v1/workspaces/${id}/channels`);
			}, 300);
		}
		const events = pb
			.collection('messages')
			.subscribe<RealtimeMessage>(
				'*',
				({ action, record }) => {
					if (action !== 'update' || record.deleted_at) refreshCounts();
				},
				{
					filter: pb.filter('channel_id.workspace_id = {:id}', { id }),
					fields: 'id,channel_id,deleted_at'
				}
			)
			.catch(() => undefined);
		const reconnect = pb.realtime.subscribe('PB_CONNECT', refreshCounts).catch(() => undefined);
		const fallback = setInterval(refreshCounts, 30000);
		document.addEventListener('visibilitychange', refreshCounts);
		window.addEventListener('focus', refreshCounts);
		return () => {
			stopped = true;
			clearTimeout(timer);
			clearInterval(fallback);
			document.removeEventListener('visibilitychange', refreshCounts);
			window.removeEventListener('focus', refreshCounts);
			void events.then((off) => off?.());
			void reconnect.then((off) => off?.());
		};
	});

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
		// Only completed history requests establish a gap-free position for this channel.
		let syncedThrough: Pick<Message, 'createdAt' | 'id'> | undefined;

		async function fetchPage(before?: string) {
			const res = await fetch(before ? url + '?before=' + encodeURIComponent(before) : url, {
				headers: { Accept: 'application/json', Authorization: `Bearer ${token}` },
				signal
			});
			if (!res.ok) {
				if (!signal.aborted && [401, 403, 404].includes(res.status)) {
					revision++;
					syncedThrough = undefined;
					messages = [];
					ready = false;
					hasMore = false;
					historyError = '';
					if (res.status === 404 && !before)
						void invalidate(`/api/v1/workspaces/${workspaceId}/channels`);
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
				const pages = [page];
				// Cross the previous position even if the message itself was hard-deleted.
				while (
					syncedThrough &&
					page.length === pageSize &&
					compareMessages(page[0], syncedThrough) > 0
				) {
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
				if (!syncedThrough || page.length < pageSize) {
					messages = incoming;
					hasMore = page.length === pageSize;
				} else {
					const older = messages.filter((item) => compareMessages(item, incoming[0]) < 0);
					messages = [...older, ...incoming];
				}
				const latest = incoming.at(-1);
				syncedThrough = latest && { createdAt: latest.createdAt, id: latest.id };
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
			.subscribe<RealtimeMessage>(
				'*',
				({ action, record }) => {
					if (signal.aborted) return;
					const message: Message = {
						id: record.id,
						channelId: record.channel_id,
						content: record.content,
						createdAt: record.created_at,
						editedAt: record.edited_at,
						deletedAt: record.deleted_at,
						sender: record.sender
					};

					switch (action) {
						case 'create':
							insertMessage(message);
							break;

						case 'update':
							if (!messages.some((m) => m.id === message.id)) break;
							messages = messages.map((m) => (m.id === message.id ? message : m));
							messageRevision++;
							break;

						case 'delete':
							if (!messages.some((m) => m.id === message.id)) break;
							messages = messages.filter((m) => m.id !== message.id);
							messageRevision++;
							break;
					}
				},
				{
					filter: pb.filter('channel_id = {:channelId}', { channelId }),
					fields: 'id,channel_id,content,created_at,edited_at,deleted_at,sender'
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
	function compareMessages(a: Message, b: Pick<Message, 'createdAt' | 'id'>) {
		return a.createdAt.localeCompare(b.createdAt) || (a.id < b.id ? -1 : a.id > b.id ? 1 : 0);
	}

	function insertMessage(message: Message) {
		if (messages.some((m) => m.id === message.id)) return;

		messageRevision++;
		messages = [...messages, message].sort(compareMessages);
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

			const { data }: ApiResponse<Message> = await res.json();

			if (refresh !== refreshMessages) return;

			form.reset();
			insertMessage(data);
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
