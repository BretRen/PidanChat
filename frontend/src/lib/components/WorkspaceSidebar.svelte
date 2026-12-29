<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { ArrowLeft, ChevronDown, Compass, Hash, Plus } from '@lucide/svelte';
	import type { Workspace, User, ChatChannel } from '#lib/type.ts';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { pb } from '#lib/pb.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import Avatar from './Avatar.svelte';
	import WorkspaceSettings from './WorkspaceSettings.svelte';

	let {
		workspace,
		user,
		channels,
		activeChannel,
		changing,
		onSelect,
		onInvite,
		browse
	}: {
		workspace: Workspace;
		user?: User;
		channels: ChatChannel[];
		activeChannel?: ChatChannel;
		changing: boolean;
		onSelect: (id: string) => void;
		onInvite?: () => void;
		browse: () => void;
	} = $props();
	let settings = $state<ReturnType<typeof WorkspaceSettings>>();
	const joinedChannels = $derived(channels.filter((c) => c.joined));
	const canManage = $derived(workspace.permissions.includes('channels.manage'));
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
			await goto(resolve('/dashboard'));
		} catch {
			toast.error('Could not leave the workspace.');
		}
	}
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
			{#if canManage}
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
			disabled={changing}
		>
			<Compass size={16} /> Browse Channels
		</button>
		{#each joinedChannels as channel (channel.id)}
			<button
				type="button"
				aria-current={activeChannel?.id === channel.id ? 'page' : undefined}
				class="flex shrink-0 items-center gap-2 rounded-lg px-3 py-2 text-sm font-medium text-base-content hover:bg-base-200 aria-[current=page]:bg-primary/10 aria-[current=page]:font-semibold aria-[current=page]:text-primary aria-[current=page]:hover:bg-primary/10 md:w-full"
				onclick={() => onSelect(channel.id)}
				disabled={changing}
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
<WorkspaceSettings bind:this={settings} {workspace} />
