<script lang="ts">
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import Hash from '@lucide/svelte/icons/hash';
	import SendHorizontal from '@lucide/svelte/icons/send-horizontal';
	import UserPlus from '@lucide/svelte/icons/user-plus';
	import WorkspaceSettings from '#lib/components/WorkspaceSettings.svelte';

	import Avatar from './Avatar.svelte';

	import type { ChatChannel, Message, User, Workspace } from '#lib/type.ts';
	import BrowseChannels from './BrowseChannels.svelte';
	import { goto, invalidate } from '$app/navigation';
	import { apiErrorMessage } from '#lib/errors.ts';
	import {
		ChevronDown,
		Settings,
		Compass,
		Plus,
		Ellipsis,
		Copy,
		Pencil,
		Trash
	} from '@lucide/svelte';
	import DeleteMessageModal from './DeleteMessageModal.svelte';
	import ChannelSettings from './ChannelSettings.svelte';
	import { pb } from '#lib/pb.ts';
	import { toast } from '#lib/toast.svelte.ts';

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

	let canSend = $derived(!!activeChannel?.joined && !!onSend && !sending);

	let placeholder = $derived(
		!activeChannel
			? 'Select a channel'
			: !onSend
				? 'You do not have permission to send messages in this channel.'
				: sending
					? 'Sending...'
					: `Message #${activeChannel.name}`
	);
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

	let settings = $state<ReturnType<typeof WorkspaceSettings>>();

	let openChannelSetting = $state(false);
	const joinedChannels = $derived(channels.filter((c) => c.joined));
	const canManage = $derived(workspace.permissions.includes('channels.manage'));
	let browsing = $state(false);
	let pendingId = $state('');
	let membershipError = $state('');

	function browse() {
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

	// This file became hugeeeee
	let updateMessageId = $state('');
	let updateMessageContent = $state('');
	// pendingEdit? ?-?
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

	function focusEditor(node: HTMLTextAreaElement) {
		node.focus();
		node.setSelectionRange(node.value.length, node.value.length);
	}

	function handleMessageKey(event: KeyboardEvent, submit: () => void, cancel?: () => void) {
		if (event.isComposing) return;
		if (event.key === 'Enter' && !event.shiftKey) {
			event.preventDefault();
			if (!event.repeat) submit();
		} else if (event.key === 'Escape' && cancel) {
			event.preventDefault();
			cancel();
		}
	}

	function cancelEdit() {
		updateMessageContent = '';
		updateMessageId = '';
	}

	async function saveMessage(id: string) {
		if (!activeChannel || pendingEdit || id !== updateMessageId) return;
		const content = updateMessageContent.trim();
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

	// leaveWorkspace
	async function leaveWorkspace() {
		try {
			const response = await fetch(`/api/v1/workspaces/${workspace.id}/members/me`, {
				method: 'DELETE',
				headers: {
					Accept: 'application/json',
					Authorization: `Bearer ${pb.authStore.token}`
				}
			});
			if (!response.ok) {
				const reason = await apiErrorMessage(response);
				toast.error(reason);
				return;
			}

			toast.info('Successfully left the workspace!');
			goto(resolve('/dashboard'));
		} catch {
			toast.error('Edit failed');
		}
	}
</script>

<div
	class="workspace-chat grid min-h-0 flex-1 grid-rows-[auto_minmax(0,1fr)] bg-base-100 md:grid-cols-[16rem_minmax(0,1fr)] md:grid-rows-1"
>
	<aside class="flex min-h-0 min-w-0 flex-col bg-base-100 text-base-content">
		<div class="flex h-14 shrink-0 items-center gap-3 px-4 md:h-18">
			<a
				href={resolve('/dashboard')}
				aria-label="Back to dashboard"
				class="btn btn-square shrink-0 btn-ghost btn-sm"
			>
				<ArrowLeft size={17} />
			</a>

			<button
				class="btn min-w-0 flex-1 justify-between btn-ghost"
				popovertarget="workspace-menu"
				style="anchor-name: --workspace-menu"
			>
				<span class="min-w-0 truncate font-semibold" title={workspace.name}>
					{workspace.name}
				</span>

				<ChevronDown size={16} class="shrink-0" />
			</button>

			<ul
				popover="auto"
				id="workspace-menu"
				style="position-anchor: --workspace-menu"
				class="menu dropdown dropdown-start dropdown-bottom
				w-56 rounded-box bg-base-200 p-2 shadow-lg"
			>
				<li class="menu-title">Workspace</li>

				<li><button onclick={() => settings?.open()}>Workspace settings</button></li>
				{#if workspace.permissions.includes('channels.manage')}
					<li><button onclick={() => settings?.open('Channels')}>Create channel</button></li>
				{/if}
				{#if workspace.permissions.includes('members.invite')}
					<li><button onclick={onInvite}>Invite members</button></li>
				{/if}
				<div class="divider my-1"></div>

				<li>
					<button class="text-error" onclick={leaveWorkspace}>Leave workspace</button>
				</li>
			</ul>
		</div>

		<div class="hidden items-center justify-between px-5 pt-4 md:flex">
			<h2 class="text-xs font-semibold tracking-widest text-base-content/70 uppercase">Channels</h2>
			{#if canManage}<button
					class="btn btn-square btn-ghost btn-xs"
					aria-label="Create channel"
					onclick={() => settings?.open('Channels')}
				>
					<Plus size={16} />
				</button>{/if}
		</div>
		<nav
			aria-label="Channels"
			class="flex gap-1 overflow-x-auto p-2 md:min-h-0 md:flex-1 md:flex-col md:overflow-x-hidden md:overflow-y-auto md:px-3"
		>
			<button
				type="button"
				class="flex shrink-0 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-base-content/75 hover:bg-base-200"
				onclick={browse}
				disabled={!!pendingId}
			>
				<Compass size={16} /> Browse Channels
			</button>
			{#each joinedChannels as channel (channel.id)}
				<button
					type="button"
					aria-current={activeChannel?.id === channel.id ? 'page' : undefined}
					class="flex shrink-0 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-base-content hover:bg-base-200 aria-[current=page]:bg-primary/10 aria-[current=page]:font-semibold aria-[current=page]:text-primary aria-[current=page]:hover:bg-primary/10 md:w-full"
					onclick={() => {
						membershipError = '';
						onSelect(channel.id);
					}}
					disabled={!!pendingId}
				>
					<Hash size={16} class="shrink-0 opacity-80" />
					<span class="truncate">{channel.name}</span>
				</button>
			{/each}
		</nav>

		{#if user}
			<div class="hidden items-center gap-3 border-t border-base-300 p-4 md:flex">
				<Avatar id={user.id} name={user.name} initials={user.name[0]} round="rounded-xl" />
				<div class="min-w-0">
					<p class="truncate text-sm font-semibold">{user.name}</p>
					<p class="text-xs text-base-content/70">{user.id}</p>
				</div>
			</div>
		{/if}
	</aside>

	<section aria-label="Conversation" class="flex min-h-0 min-w-0 flex-col bg-base-200">
		<header
			class="flex min-h-15 shrink-0 items-center gap-3 border-b border-base-300 bg-base-100 px-4 md:h-18 md:px-6"
		>
			<Hash size={21} class="shrink-0 text-base-content/55" />
			<div class="min-w-0 flex-1">
				<h2 class="truncate font-bold">{activeChannel?.name ?? 'Select a channel'}</h2>
				{#if activeChannel?.description}
					<p class="truncate text-sm text-base-content/65">{activeChannel.description}</p>
				{/if}
			</div>

			{#if onInvite}
				<button type="button" class="btn btn-sm" onclick={onInvite}>
					<UserPlus size={16} /> Invite
				</button>
			{/if}
			{#if activeChannel}
				<button
					disabled={!!pendingId}
					type="button"
					class="btn btn-sm"
					aria-label="Channel settings"
					title="Channel settings"
					onclick={() => {
						membershipError = '';
						openChannelSetting = true;
					}}
				>
					<Settings size={16} />
				</button>
			{/if}
		</header>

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
				{@const menuId = `message-actions-${message.id}`}
				<!-- To be honestly, I first time know Svelte have this thing -->
				{@const canEdit =
					!message.deletedAt &&
					message.sender.id === user?.id &&
					activeChannel?.joined &&
					workspace.permissions.includes('messages.send')}
				{@const canDelete =
					!message.deletedAt &&
					(message.sender.id === user?.id || workspace.permissions.includes('messages.manage'))}
				<article
					class="message-row -mx-2 flex shrink-0 items-start gap-3 rounded-lg px-2 py-2.5 hover:bg-base-300/40 has-[:popover-open]:bg-base-300/40"
				>
					<Avatar
						id={message.sender.id}
						name={message.sender.nickname}
						initials={message.sender.initials[0]}
						round="rounded-xl"
					/>

					<div class="min-w-0 flex-1">
						<div class="flex flex-wrap items-baseline gap-x-2">
							<strong class="text-sm wrap-anywhere">
								{message.sender.nickname}
							</strong>
							<time
								class="text-xs text-base-content/60"
								datetime={message.createdAt}
								title={new Date(message.createdAt).toLocaleString()}
							>
								{new Date(message.createdAt).toLocaleTimeString([], {
									hour: '2-digit',
									minute: '2-digit'
								})}
							</time>
						</div>

						{#if message.deletedAt}
							<p class="mt-1 text-sm text-base-content/60 italic">{message.content}</p>
						{:else if updateMessageId === message.id && canEdit}
							{@const canSave =
								!pendingEdit &&
								!!updateMessageContent.trim() &&
								updateMessageContent.trim() !== message.content}
							<div class="mt-2 flex flex-col gap-2">
								<textarea
									class="textarea-bordered textarea min-h-20 w-full resize-y textarea-sm"
									bind:value={updateMessageContent}
									use:focusEditor
									maxlength="4000"
									disabled={!!pendingEdit}
									onkeydown={(event) =>
										handleMessageKey(
											event,
											() => {
												if (canSave) void saveMessage(message.id);
											},
											cancelEdit
										)}
									placeholder="Edit message..."
									aria-label="Edit message"></textarea>

								<div class="flex flex-wrap items-center justify-end gap-2">
									<span class="mr-auto hidden text-xs text-base-content/60 sm:inline">
										<!-- Im so kind to give this thing -->
										Esc to cancel · Enter to save · Shift + Enter for a new line
									</span>
									<button
										type="button"
										class="btn btn-ghost btn-sm"
										disabled={!!pendingEdit}
										onclick={cancelEdit}
									>
										Cancel
									</button>

									<button
										type="button"
										class="btn btn-primary btn-sm"
										disabled={!canSave}
										onclick={() => saveMessage(message.id)}
									>
										{#if pendingEdit}<span class="loading loading-xs loading-spinner"
											></span>{/if}Save Changes
									</button>
								</div>
							</div>
						{:else}
							<p class="mt-1 leading-relaxed wrap-anywhere whitespace-pre-wrap">
								{message.content}
								{#if message.editedAt}
									<time
										class="text-xs text-base-content/60"
										datetime={message.editedAt}
										title={new Date(message.editedAt).toLocaleString()}
									>
										(edited)
									</time>
								{/if}
							</p>
						{/if}
					</div>

					{#if !message.deletedAt}
						<button
							type="button"
							class="message-trigger btn btn-square shrink-0 btn-ghost text-base-content/65 btn-sm hover:bg-base-100 hover:text-base-content"
							style:anchor-name={`--${menuId}`}
							aria-label={`Message actions for ${message.sender.nickname}`}
							popovertarget={menuId}
						>
							<Ellipsis size={18} />
						</button>
						<div
							id={menuId}
							style:position-anchor={`--${menuId}`}
							popover="auto"
							class="message-actions w-48 rounded-xl border border-base-300 bg-base-100 p-1.5 text-sm font-medium text-base-content shadow-xl"
						>
							<button
								type="button"
								popovertarget={menuId}
								popovertargetaction="hide"
								onclick={() => navigator.clipboard.writeText(message.content)}
							>
								<Copy size={16} /> Copy message
							</button>
							{#if canEdit}
								<button
									disabled={!!pendingEdit || updateMessageId === message.id}
									type="button"
									popovertarget={menuId}
									popovertargetaction="hide"
									onclick={() => {
										updateMessageId = message.id;
										updateMessageContent = message.content;
									}}
								>
									<Pencil size={16} /> Edit message
								</button>
							{/if}

							{#if canDelete}
								<hr class="mx-2 my-1 border-base-300" />
								<button
									type="button"
									popovertarget={menuId}
									popovertargetaction="hide"
									disabled={!!pendingEdit}
									onclick={() => (deleteId = message.id)}
									class="text-error"
								>
									<Trash size={16} /> Delete message
								</button>
							{/if}
						</div>
					{/if}
				</article>
			{/each}
		</div>

		<div class="shrink-0 px-4 pb-4 md:px-6 md:pb-6">
			{#if error}<p role="alert" class="mb-2 text-sm whitespace-pre-line text-error">
					{error}
				</p>{/if}
			{#if activeChannel && !activeChannel.joined}
				{#if membershipError && !browsing && !openChannelSetting}<p
						role="alert"
						class="mb-2 text-sm text-error"
					>
						{membershipError}
					</p>{/if}
				<div
					class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-base-300 bg-base-100 p-4"
				>
					<p class="min-w-0 text-sm wrap-anywhere">
						You're previewing <strong>#{activeChannel.name}</strong>
					</p>
					<button
						class="btn btn-primary btn-sm"
						disabled={!!pendingId}
						onclick={() => activeChannel && setChannelMembership(activeChannel.id, true)}
					>
						{#if pendingId === activeChannel.id}<span class="loading loading-xs loading-spinner"
							></span>{/if}Join Channel
					</button>
				</div>
			{:else if activeChannel}
				{#key activeChannel.id}
					<form
						class="flex items-end gap-2 rounded-2xl border border-base-300 bg-base-100 p-2 shadow-sm focus-within:border-primary"
						onsubmit={(event) => {
							event.preventDefault();
							onSend?.(event);
						}}
					>
						<textarea
							name="content"
							aria-label="Message"
							onkeydown={(event) => {
								const form = event.currentTarget.form;
								handleMessageKey(event, () => form?.requestSubmit());
							}}
							rows="2"
							required
							maxlength="4000"
							disabled={!canSend}
							{placeholder}
							class="min-w-0 flex-1 resize-none bg-transparent px-2 py-1.5 text-base outline-none"
						></textarea>
						<button
							type="submit"
							class="btn rounded-xl btn-primary"
							aria-label="Send message"
							disabled={!canSend}
						>
							{#if sending}<span class="loading loading-sm loading-spinner"
								></span>{:else}<SendHorizontal size={17} />{/if}
							<span class="hidden sm:inline">Send</span>
						</button>
					</form>
				{/key}
			{/if}
		</div>
	</section>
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

<BrowseChannels
	open={browsing}
	{channels}
	{pendingId}
	errorMessage={membershipError}
	onClose={() => {
		browsing = false;
		membershipError = '';
	}}
	onJoin={(id) => setChannelMembership(id, true)}
	onSelect={(id) => {
		onSelect(id);
		browsing = false;
		membershipError = '';
	}}
/>
<WorkspaceSettings bind:this={settings} {workspace} />
{#if activeChannel}
	{#key activeChannel.id}
		<ChannelSettings
			channel={activeChannel}
			{canManage}
			changing={!!pendingId}
			{membershipError}
			onMembership={setChannelMembership}
			workspaceId={workspace.id}
			token={pb.authStore.token}
			open={openChannelSetting}
			onClose={() => {
				openChannelSetting = false;
				membershipError = '';
			}}
		/>
	{/key}
{/if}

<!-- I don't know what it is below so better not change it -->
<style>
	@media (hover: hover) and (pointer: fine) {
		.message-row:not(:hover, :focus-within, :has(:popover-open)) .message-trigger {
			opacity: 0;
		}
	}
	.message-row:has(:popover-open) .message-trigger {
		background: var(--color-base-100);
		color: var(--color-primary);
	}
	.message-actions {
		max-width: calc(100vw - 1rem);
		max-height: calc(100dvh - 1rem);
		overflow-y: auto;
	}
	@supports (top: anchor(bottom)) and (position-try-fallbacks: flip-block) {
		.message-actions {
			position: fixed;
			inset: auto;
			top: anchor(bottom);
			right: anchor(right);
			margin: 0.25rem 0;
			position-try-fallbacks: flip-block;
			position-visibility: anchors-visible;
		}
	}
	.message-actions button {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		width: 100%;
		min-height: 2.5rem;
		padding: 0.5rem 0.75rem;
		border-radius: 0.5rem;
		cursor: pointer;
	}
	.message-actions button:is(:hover, :focus-visible) {
		background: var(--color-base-200);
	}
	.message-actions button.text-error:is(:hover, :focus-visible) {
		background: color-mix(in srgb, var(--color-error) 10%, transparent);
	}
</style>
