<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ArrowLeft, ChevronDown, Compass, Hash, Lock, Plus } from '@lucide/svelte';
	import type { Workspace, User, ChatChannel } from '#lib/type.ts';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { pb } from '#lib/pb.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import Avatar from './Avatar.svelte';
	import WorkspaceSettings from './WorkspaceSettings.svelte';
	import FormModal from './FormModal.svelte';

	let {
		workspace,
		user,
		channels,
		activeChannel,
		changing,
		onSelect,
		onAllRead,
		onInvite,
		browse
	}: {
		workspace: Workspace;
		user?: User;
		channels: ChatChannel[];
		activeChannel?: ChatChannel;
		changing: boolean;
		onSelect: (id: string) => void;
		onAllRead: () => void;
		onInvite?: () => void;
		browse: () => void;
	} = $props();
	let settings = $state<ReturnType<typeof WorkspaceSettings>>();
	const joinedChannels = $derived(channels.filter((c) => c.joined));
	const canCreate = $derived(
		workspace.permissions.includes('channels.manage') ||
			workspace.permissions.includes('channels.private.create')
	);
	async function leaveWorkspace() {
		leaveWorkspaceSubmitting = true;
		leaveWorkspaceError = '';
		try {
			const response = await fetch(`/api/v1/workspaces/${workspace.id}/members/me`, {
				method: 'DELETE',
				headers: {
					Accept: 'application/json',
					Authorization: `Bearer ${pb.authStore.token}`
				}
			});
			if (!response.ok) {
				leaveWorkspaceError = await apiErrorMessage(response);
				return;
			}

			toast.info('Successfully left the workspace!');
			await goto(resolve('/dashboard'));
		} catch {
			leaveWorkspaceError = 'Could not leave the workspace.';
		} finally {
			leaveWorkspaceSubmitting = false;
		}
	}

	let markingAll = $state(false);
	async function markAllRead() {
		if (markingAll) return;
		markingAll = true;
		const id = workspace.id;
		const list = `/api/v1/workspaces/${id}/channels`;
		try {
			const res = await fetch(`${list}/read-all`, {
				method: 'POST',
				headers: { Authorization: `Bearer ${pb.authStore.token}` }
			});
			if (!res.ok) throw new Error(await apiErrorMessage(res));
			if (workspace.id === id) onAllRead();
			await invalidate(list);
		} catch (err) {
			toast.error(err instanceof Error ? err.message : 'Unable to mark all as read.');
		} finally {
			markingAll = false;
		}
	}

	// Leave workspace
	let leaveWorkspaceOpen = $state(false);
	let leaveWorkspaceSubmitting = $state(false);
	let leaveWorkspaceError = $state('');
</script>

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
			<li>
				<button
					popovertarget="workspace-menu"
					popovertargetaction="hide"
					disabled={markingAll || !joinedChannels.some((c) => c.unreadCount > 0)}
					onclick={markAllRead}
				>
					Mark all as read
				</button>
			</li>
			{#if canCreate}
				<li><button onclick={() => settings?.open('Channels')}>Create channel</button></li>
			{/if}
			{#if workspace.permissions.includes('members.invite')}
				<li><button onclick={onInvite}>Invite members</button></li>
			{/if}

			{#if workspace.ownerId !== pb.authStore.record?.id}
				<div class="divider my-1"></div>
				<li>
					<button class="text-error" onclick={() => (leaveWorkspaceOpen = true)}>
						Leave workspace
					</button>
				</li>
			{/if}
		</ul>
	</div>

	<div class="hidden items-center justify-between px-5 pt-4 md:flex">
		<h2 class="text-xs font-semibold tracking-widest text-base-content/70 uppercase">Channels</h2>
		{#if canCreate}<button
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
			disabled={changing}
		>
			<Compass size={16} /> Browse Channels
		</button>
		{#each joinedChannels as channel (channel.id)}
			{@const Icon = channel.isPrivate ? Lock : Hash}
			<button
				type="button"
				aria-current={activeChannel?.id === channel.id ? 'page' : undefined}
				class="flex shrink-0 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-base-content hover:bg-base-200 aria-[current=page]:bg-primary/10 aria-[current=page]:font-semibold aria-[current=page]:text-primary aria-[current=page]:hover:bg-primary/10 md:w-full"
				onclick={() => onSelect(channel.id)}
				disabled={changing}
			>
				<Icon size={16} class="shrink-0 opacity-80" />
				{#if channel.isPrivate}<span class="sr-only">Private channel</span>{/if}
				<span class="truncate" class:font-bold={channel.unreadCount > 0}>{channel.name}</span>
				{#if channel.unreadCount > 0}
					<span class="ml-auto badge shrink-0 badge-sm tabular-nums badge-primary">
						<span aria-hidden="true">{channel.unreadCount > 99 ? '99+' : channel.unreadCount}</span>
						<span class="sr-only">{channel.unreadCount} unread messages</span>
					</span>
				{/if}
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
<WorkspaceSettings bind:this={settings} {workspace} />
<FormModal
	open={leaveWorkspaceOpen}
	title="Leave Workspace"
	submitText="Leave Workspace"
	destructive
	submitting={leaveWorkspaceSubmitting}
	onSubmit={leaveWorkspace}
	errorMessage={leaveWorkspaceError}
	onClose={() => {
		leaveWorkspaceOpen = false;
		leaveWorkspaceError = '';
	}}
>
	<div role="alert" class="alert alert-soft alert-warning">
		<svg
			xmlns="http://www.w3.org/2000/svg"
			class="h-6 w-6 shrink-0 stroke-current"
			fill="none"
			viewBox="0 0 24 24"
		>
			<path
				stroke-linecap="round"
				stroke-linejoin="round"
				stroke-width="2"
				d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"
			/>
		</svg>
		<span>
			Are you sure you want to leave this workspace? You'll lose access to its channels and will
			need a new invitation to rejoin.
		</span>
	</div>
</FormModal>
