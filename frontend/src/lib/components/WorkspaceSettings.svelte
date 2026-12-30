<script lang="ts">
	import { onMount } from 'svelte';
	import { refreshAll } from '$app/navigation';
	import { pb, accountError } from '#lib/pb.ts';
	import type { Workspace, ApiResponse } from '#lib/type.ts';
	import Avatar from './Avatar.svelte';
	import { X } from '@lucide/svelte';

	let { workspace }: { workspace: Workspace } = $props();
	type Role = { id: string; name: string; isSystem: boolean; permissions: string[] };
	type Member = { id: string; nickname: string; userId: string; roles: string[] };
	type Invite = { id: string; email: string };
	const permissions = {
		'workspace.update': 'Rename workspace',
		'members.invite': 'Invite members',
		'members.remove': 'Remove members',
		'channels.manage': 'Manage public channels and their managers',
		'channels.members.manage': 'Add and remove public channel members',
		'channels.private.create': 'Create private channels',
		'channels.private.manage': 'Manage private channels (including deleting unjoined channels)',
		'messages.send': 'Send messages',
		'messages.manage': 'Manage messages'
	};
	let dialog: HTMLDialogElement;
	let members = $state<Member[]>([]);
	let roles = $state<Role[]>([]);
	let pending = $state<Invite[]>([]);
	let busy = $state(false);
	let error = $state('');
	let title = $state('');
	let selected = $state<string[]>([]);
	let editing = $state('');
	let channel = $state('');
	const canPublic = $derived(workspace.permissions.includes('channels.manage'));
	const canPrivate = $derived(workspace.permissions.includes('channels.private.create'));
	let privateSelected = $state(false);
	const isPrivate = $derived(canPrivate && (!canPublic || privateSelected));
	let owner = $derived(workspace.role === 'owner');
	type Tab = 'Members' | 'Roles' | 'Invitations' | 'Channels';
	type TabItem = {
		name: Tab;
		visible: boolean;
	};

	let tab = $state<Tab>('Members');

	// first time know $derived.by
	let tabs = $derived.by((): TabItem[] => {
		const items: TabItem[] = [
			{ name: 'Members', visible: true },
			{ name: 'Roles', visible: owner },
			{
				name: 'Invitations',
				visible: workspace.permissions.includes('members.invite')
			},
			{
				name: 'Channels',
				visible: canPublic || canPrivate
			}
		];

		return items.filter((item) => item.visible);
	});
	const dialogId = $props.id();
	let loaded = $state(false);
	let more = $state(false);

	async function api<T>(path: string, method = 'GET', body?: Record<string, unknown>) {
		const result = await pb.send<ApiResponse<T>>('/api/v1/workspaces/' + workspace.id + path, {
			method,
			body
		});
		return result?.data;
	}
	async function load() {
		roles = await api<Role[]>('/roles');
		members = await api<Member[]>('/members');
		more = members.length === 100;
		if (workspace.permissions.includes('members.invite'))
			pending = await api<Invite[]>('/invitations');
		loaded = true;
	}
	async function perform(work: () => Promise<void>, refresh = true) {
		if (busy) return;
		busy = true;
		error = '';
		try {
			await work();
			if (refresh) await load();
		} catch (err) {
			error = accountError(err);
		} finally {
			busy = false;
		}
	}
	function edit(role?: Role) {
		title = role?.name ?? '';
		selected = role ? [...role.permissions] : [];
		editing = role?.id ?? '';
	}
	export function open(target: Tab = 'Members') {
		setTab(target);

		if (dialog.open) return;

		dialog.showModal();
		loaded = false;
		void perform(load, false);
	}

	export function close() {
		dialog.close();
	}

	export function setTab(target: Tab) {
		if (!tabs.some((item) => item.name === target)) return;

		tab = target;
	}
	onMount(() => () => dialog?.close());

	async function loadMoreMembers() {
		await perform(async () => {
			// I don't really understand why prettier delete my `<Member[]>` again and again :((((((((
			const next = await api<Member[]>(
				'/members?after=' + encodeURIComponent(members[members.length - 1].id)
			);

			members.push(...next);
			more = next.length === 100;
		}, false);
	}
</script>

<dialog bind:this={dialog} class="modal" aria-labelledby={dialogId}>
	<div
		class="modal-box flex h-[80dvh] max-h-125 w-[calc(100%-1.5rem)] max-w-2xl flex-col overflow-hidden rounded-2xl border border-base-300 p-0 shadow-2xl"
	>
		<header class="flex items-center gap-3 px-4 pt-5 pb-4 sm:px-6">
			<div class="min-w-0 flex-1">
				<h2 id={dialogId} class="text-lg font-bold tracking-tight">Workspace settings</h2>
				<p class="truncate text-sm text-base-content/65">{workspace.name}</p>
			</div>
			<button
				class="btn btn-circle btn-ghost btn-sm"
				aria-label="Close"
				onclick={() => dialog.close()}
			>
				<X size={18} />
			</button>
		</header>
		<nav
			aria-label="Workspace settings sections"
			class="flex shrink-0 overflow-x-auto border-b border-base-300 px-3 sm:gap-2 sm:px-5"
		>
			{#each tabs as item (item.name)}
				<button
					class="flex shrink-0 items-center gap-2 border-b-2 border-transparent px-2 py-3 text-sm font-medium text-base-content/65 hover:text-base-content aria-pressed:border-primary aria-pressed:text-primary sm:px-3"
					aria-pressed={tab === item.name}
					onclick={() => (tab = item.name)}
				>
					{item.name}
				</button>
			{/each}
		</nav>
		<div class="min-h-0 overflow-y-auto overscroll-contain p-4 sm:p-6">
			{#if error}<p class="mb-3 alert alert-soft alert-error" role="alert">{error}</p>{/if}
			{#if busy}<progress class="progress mb-2 progress-primary"></progress>{/if}
			{#if loaded}
				<fieldset disabled={busy} class="flex min-w-0 flex-col gap-4 text-sm">
					{#if tab === 'Members'}
						<div>
							<h3 class="font-semibold">Workspace members</h3>
							{#if owner}<p class="mt-1 text-base-content/65">
									Select a role below a member’s name to assign or remove it.
								</p>{/if}
						</div>
						<div class="divide-y divide-base-200">
							{#each members as member (member.id)}
								<div class="flex items-start gap-3 py-4 first:pt-1 last:pb-1">
									<Avatar id={member.userId} name={member.nickname} sizeClass="w-9" />
									<div class="min-w-0 flex-1">
										<div class="flex min-h-9 items-center gap-2">
											<strong class="mr-auto truncate font-semibold" title={member.nickname}>
												{member.nickname}
												{#if member.id === workspace.membershipId}<span
														class="font-normal text-base-content/60"
													>
														(you)
													</span>{/if}
											</strong>
											{#if member.userId === workspace.ownerId}<span
													class="badge badge-soft badge-sm badge-primary"
												>
													Owner
												</span>
											{:else if workspace.permissions.includes('members.remove') && member.id !== workspace.membershipId}
												<button
													class="btn btn-ghost text-error btn-xs"
													onclick={() => {
														if (confirm('Remove this member?'))
															void perform(async () => {
																await api('/members/' + member.id, 'DELETE');
															});
													}}
												>
													Remove
												</button>
											{/if}
										</div>
										{#if member.userId !== workspace.ownerId}
											<div class="mt-2 flex flex-wrap gap-2">
												{#each roles as role (role.id)}
													{@const assigned = member.roles.includes(role.id)}
													{#if owner}
														<button
															class="badge cursor-pointer badge-soft badge-sm transition-colors hover:brightness-90"
															class:badge-primary={assigned}
															aria-pressed={assigned}
															onclick={() =>
																perform(async () => {
																	await api(
																		'/members/' + member.id + '/roles/' + role.id,
																		assigned ? 'DELETE' : 'PUT'
																	);
																})}
														>
															{assigned ? '✓' : '+'}
															{role.name}
														</button>
													{:else if assigned}
														<span class="badge badge-soft badge-sm">
															{role.name}
														</span>
													{/if}
												{/each}
											</div>
										{/if}
									</div>
								</div>{/each}
						</div>
						{#if more}<button class="btn" onclick={loadMoreMembers}> Load more </button>{/if}
					{:else if tab === 'Roles'}
						<div class="divide-y divide-base-200">
							{#each roles as role (role.id)}
								<div class="flex items-center gap-2 py-3 first:pt-0">
									<strong class="mr-auto truncate font-medium">{role.name}</strong>
									{#if role.isSystem}<span class="badge badge-soft badge-sm">System</span>{:else}
										<button class="btn btn-ghost btn-sm" onclick={() => edit(role)}>Edit</button>
										<button
											class="btn btn-ghost text-error btn-sm"
											onclick={() => {
												if (confirm('Delete this role and all its assignments?'))
													void perform(async () => {
														await api('/roles/' + role.id, 'DELETE');
														edit();
													});
											}}
										>
											Delete
										</button>
									{/if}
								</div>
							{/each}
						</div>
						<form
							class="grid gap-3 rounded-xl bg-base-200/60 p-4"
							onsubmit={(e) => {
								e.preventDefault();
								void perform(async () => {
									await api('/roles' + (editing ? '/' + editing : ''), editing ? 'PATCH' : 'POST', {
										name: title,
										permissions: selected
									});
									edit();
								});
							}}
						>
							<h3 class="font-semibold">{editing ? 'Edit role' : 'New role'}</h3>
							<input
								class="input w-full bg-base-100"
								aria-label="Role name"
								placeholder="Role name"
								required
								maxlength="64"
								bind:value={title}
							/>
							<div class="grid gap-1 sm:grid-cols-2">
								{#each Object.entries(permissions) as [key, label] (key)}
									<label
										class="flex cursor-pointer items-center gap-2 rounded-lg p-2 hover:bg-base-100"
										title={key}
									>
										<input
											type="checkbox"
											class="checkbox checkbox-sm checkbox-primary"
											bind:group={selected}
											value={key}
										/>{label}
									</label>
								{/each}
							</div>
							<div class="flex justify-end gap-2">
								{#if editing}<button class="btn btn-ghost" type="button" onclick={() => edit()}>
										Cancel
									</button>{/if}
								<button class="btn btn-primary" type="submit">
									{editing ? 'Save role' : 'Create role'}
								</button>
							</div>
						</form>
					{:else if tab === 'Invitations'}
						<h3 class="font-semibold">Pending invitations</h3>
						{#each pending as invite (invite.id)}
							<div class="flex items-center gap-2">
								<span class="mr-auto truncate" title={invite.email}>
									{invite.email}
								</span><button
									class="btn btn-sm"
									onclick={() =>
										perform(async () => {
											await api('/invitations/' + invite.id, 'DELETE');
										})}
								>
									Revoke
								</button>
							</div>
						{:else}
							<div class="grid justify-items-center gap-3 py-8 text-base-content/65">
								<p>No pending invitations</p>
							</div>{/each}
					{:else if tab === 'Channels'}
						<div>
							<h3 class="font-semibold">Create a {isPrivate ? 'private' : 'public'} channel</h3>
							{#if canPrivate && canPublic}
								<label class="mt-3 flex cursor-pointer items-center gap-3 font-medium">
									<input
										class="toggle toggle-primary"
										type="checkbox"
										bind:checked={privateSelected}
									/>Private channel
								</label>
							{/if}
							<p class="mt-1 text-base-content/65">
								{isPrivate
									? 'Only members can read messages. People with permission to manage private channels can see its name and delete it.'
									: 'Everyone in this workspace can read messages and join.'}
							</p>
						</div>
						<form
							class="flex flex-col gap-3 sm:flex-row"
							onsubmit={(e) => {
								e.preventDefault();
								void perform(async () => {
									await api('/channels', 'POST', { name: channel.trim(), isPrivate });
									privateSelected = false;
									channel = '';
									dialog.close();
									await refreshAll();
								}, false);
							}}
						>
							<label class="input w-full min-w-0 sm:flex-1">
								<input
									class="min-w-0"
									placeholder="Channel name"
									aria-label="Channel name"
									bind:value={channel}
									maxlength="80"
									required
								/>
							</label><button class="btn btn-primary" disabled={!channel.trim()} type="submit">
								Create channel
							</button>
						</form>
					{/if}
				</fieldset>
			{/if}
		</div>
	</div>
</dialog>
