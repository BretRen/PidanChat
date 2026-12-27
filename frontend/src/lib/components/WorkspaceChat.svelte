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
	import { ChevronDown, Settings } from '@lucide/svelte';
	import ChannelSettings from './ChannelSettings.svelte';
	import { pb } from '#lib/pb.ts';

	interface Props {
		workspace: Workspace;
		user?: User;
		channels: ChatChannel[];
		activeChannel?: ChatChannel;
		messages?: Message[];
		onSelect?: (id: string) => void;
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

	let canSend = $derived(!!activeChannel && !!onSend && !sending);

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
					<button class="text-error" disabled>Leave workspace</button>
				</li>
			</ul>
		</div>

		<h2
			class="hidden px-5 pt-6 pb-2 text-xs font-semibold tracking-widest text-base-content/70 uppercase md:block"
		>
			Channels
		</h2>
		<nav
			aria-label="Channels"
			class="flex gap-1 overflow-x-auto p-2 md:min-h-0 md:flex-1 md:flex-col md:overflow-x-hidden md:overflow-y-auto md:px-3"
		>
			{#each channels as channel (channel.id)}
				<button
					type="button"
					aria-current={activeChannel?.id === channel.id ? 'page' : undefined}
					class="flex shrink-0 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-base-content hover:bg-base-200 aria-[current=page]:bg-primary/10 aria-[current=page]:font-semibold aria-[current=page]:text-primary aria-[current=page]:hover:bg-primary/10 md:w-full"
					onclick={() => onSelect?.(channel.id)}
					disabled={!onSelect}
				>
					<Hash size={16} class="shrink-0 opacity-80" />
					<span class="truncate">{channel.name}</span>
				</button>
			{:else}
				<p class="px-3 py-2 text-sm text-base-content/70">No channels available</p>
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
			{#if workspace.permissions.includes('channels.manage')}
				<button
					type="button"
					class="btn btn-sm"
					aria-label="Channel settings"
					title="Channel settings"
					onclick={() => (openChannelSetting = true)}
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
			{#if hasMore}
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
				<article
					class="-mx-2 flex shrink-0 items-start gap-3 rounded-lg px-2 py-2.5 hover:bg-base-300/40"
				>
					<Avatar
						id={message.sender.id}
						name={message.sender.nickname}
						initials={message.sender.initials[0]}
						round="rounded-xl"
					/>
					<div class="min-w-0">
						<div class="flex flex-wrap items-baseline gap-x-2">
							<strong class="text-sm wrap-anywhere">{message.sender.nickname}</strong>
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
						<p class="mt-1 leading-relaxed wrap-anywhere whitespace-pre-wrap">{message.content}</p>
					</div>
				</article>
			{/each}
		</div>

		<div class="shrink-0 px-4 pb-4 md:px-6 md:pb-6">
			{#if error}<p role="alert" class="mb-2 text-sm whitespace-pre-line text-error">
					{error}
				</p>{/if}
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
		</div>
	</section>
</div>

<WorkspaceSettings bind:this={settings} {workspace} />
{#if activeChannel}
	{#key activeChannel.id}
		<ChannelSettings
			channel={activeChannel}
			workspaceId={workspace.id}
			token={pb.authStore.token}
			open={openChannelSetting}
			onClose={() => (openChannelSetting = false)}
		/>
	{/key}
{/if}
