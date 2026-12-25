<script lang="ts">
	import { resolve } from '$app/paths';
	import ArrowLeft from '@lucide/svelte/icons/arrow-left';
	import Hash from '@lucide/svelte/icons/hash';
	import SendHorizontal from '@lucide/svelte/icons/send-horizontal';
	import UserPlus from '@lucide/svelte/icons/user-plus';
	import WorkspaceSettings from './WorkspaceSettings.svelte';
	import Avatar from './Avatar.svelte';

	import type { ChatChannel, Message, User, Workspace } from '#lib/type.ts';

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
		error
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
</script>

<div
	class="workspace-chat grid min-h-0 flex-1 grid-rows-[auto_minmax(0,1fr)] bg-base-100 md:grid-cols-[16rem_minmax(0,1fr)] md:grid-rows-1"
>
	<aside class="flex min-h-0 min-w-0 flex-col bg-base-100 text-base-content">
		<div class="flex h-14 shrink-0 items-center gap-3 px-4 md:h-18">
			<a
				href={resolve('/dashboard')}
				aria-label="Back to dashboard"
				class="btn btn-square bg-base-100 btn-ghost text-base-content shadow-none btn-sm hover:bg-base-300"
			>
				<ArrowLeft size={17} />
			</a>
			<h1 class="truncate font-semibold" title={workspace.name}>{workspace.name}</h1>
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
			<WorkspaceSettings {workspace} />
			{#if onInvite}
				<button type="button" class="btn border-base-300 btn-outline btn-sm" onclick={onInvite}>
					<UserPlus size={16} /> Invite
				</button>
			{/if}
		</header>

		<div
			role="log"
			aria-label="Messages"
			class="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 py-5 md:px-6"
		>
			{#each messages as message (message.id)}
				<article class="-mx-2 flex items-start gap-3 rounded-lg px-2 py-2.5 hover:bg-base-300/40">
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
			{:else}
				{#if activeChannel && !error}
					<div class="flex min-h-full flex-col justify-end gap-2 pb-3">
						<h3 class="text-2xl font-bold tracking-tight wrap-anywhere">
							Welcome to #{activeChannel.name}
						</h3>
						<p class="text-sm text-base-content/65">Start the conversation with your team.</p>
					</div>
				{/if}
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
