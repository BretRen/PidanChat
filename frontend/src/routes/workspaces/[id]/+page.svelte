<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import WorkspaceInvite from '#lib/components/WorkspaceInvite.svelte';
	import WorkspaceChat from '#lib/components/WorkspaceChat.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { ApiResponse, Message } from '#lib/type.ts';
	import type { PageProps } from './$types';

	const POLL_INTERVAL_MS = 5000;

	let { data }: PageProps = $props();

	const chat = $derived('loadError' in data ? undefined : data);

	let inviteOpen = $state(false);
	const canInvite = $derived(chat?.workspace.role === 'owner' || chat?.workspace.role === 'admin');

	let activeChannelId = $state<string | undefined>();
	const activeChannel = $derived(
		chat?.channels.find((c) => c.id === activeChannelId) ?? chat?.channels[0]
	);

	let messages = $state<Message[]>([]);
	let error = $state<string | undefined>();
	let jumpToBottom = $state(false);

	async function requestMessages(channelId: string) {
		if (!chat) return;
		const token = chat.token;
		if (!token) return;

		const workspaceId = chat.workspace.id;

		try {
			const res = await fetch(`/api/v1/workspaces/${workspaceId}/channels/${channelId}/messages`, {
				headers: { Accept: 'application/json', Authorization: `Bearer ${token}` }
			});
			// The user may have switched channels while the request was in flight.
			if (activeChannel?.id !== channelId) return;

			if (!res.ok) {
				error = await apiErrorMessage(res);
				return;
			}

			const { data: list }: ApiResponse<Message[]> = await res.json();
			// Connected again: clear a stale error only after a successful load.
			error = undefined;
			messages = list;
		} catch {
			error = 'Unable to load messages. Please try again.';
		}
	}

	// Loads on entry and again whenever the selected channel changes.
	$effect(() => {
		if (!activeChannel) return;
		messages = [];
		error = undefined;
		jumpToBottom = true;
		requestMessages(activeChannel.id);
	});

	// Polls the active channel so both sides of a conversation stay current.
	$effect(() => {
		if (!activeChannel) return;
		const channelId = activeChannel.id;
		const timer = setInterval(() => {
			// Skip background tabs; the next visible tick catches up.
			if (document.hidden) return;
			requestMessages(channelId);
		}, POLL_INTERVAL_MS);
		return () => clearInterval(timer);
	});

	// Keeps the newest message in view without yanking a user who scrolled up.
	$effect(() => {
		const count = messages.length;
		const log = document.querySelector('[aria-label="Messages"]');
		if (!log) return;

		if (jumpToBottom && count > 0) {
			jumpToBottom = false;
			log.scrollTop = log.scrollHeight;
			return;
		}

		const nearBottom = log.scrollHeight - log.scrollTop - log.clientHeight < 80;
		if (!nearBottom) return;
		log.scrollTop = log.scrollHeight;
	});

	function handleSelectChannel(id: string) {
		activeChannelId = id;
	}

	let sending = $state(false);

	async function handleSendMessage(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
		const form = event.currentTarget;
		const content = String(new FormData(form).get('content') ?? '').trim();
		if (!content || !chat || !activeChannel || sending) return;

		const token = chat.token;
		if (!token) return;

		const channelId = activeChannel.id;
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
			if (activeChannel?.id !== channelId) return;

			if (!res.ok) {
				error = await apiErrorMessage(res);
				return;
			}

			const { data: message }: ApiResponse<Message> = await res.json();
			messages.push(message);
			form.reset();
		} catch {
			error = 'Unable to send the message. Please try again.';
		} finally {
			sending = false;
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
		onSend={handleSendMessage}
		{sending}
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
