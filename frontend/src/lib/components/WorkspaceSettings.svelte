<script lang="ts">
	import { onMount } from 'svelte';
	import { invalidateAll } from '$app/navigation';
	import { pb, accountError } from '#lib/pb.ts';
	import type { Workspace, ApiResponse } from '#lib/type.ts';
	import Settings from '@lucide/svelte/icons/settings';

	let { workspace }: { workspace: Workspace } = $props();
	type Role = { id: string; name: string; isSystem: boolean; permissions: string[] };
	type Member = { id: string; nickname: string; userId: string; roles: string[] };
	type Invite = { id: string; email: string };
	const keys = [
		'workspace.update',
		'members.invite',
		'members.remove',
		'channels.manage',
		'messages.send',
		'messages.manage'
	];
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
	let owner = $derived(workspace.role === 'owner');
	let tab = $state('Members');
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
	function open() {
		dialog.showModal();
		loaded = false;
		void perform(load, false);
	}
	onMount(() => () => dialog?.close());
</script>

<button class="btn btn-square btn-ghost btn-sm" aria-label="Workspace settings" onclick={open}>
	<Settings size={18} />
</button>
<dialog bind:this={dialog} class="modal">
	<div class="modal-box max-w-2xl">
		<div class="flex items-center gap-3">
			<h2 class="flex-1 truncate text-xl font-bold">{workspace.name}</h2>
			<button
				class="btn btn-circle btn-ghost btn-sm"
				aria-label="Close"
				onclick={() => dialog.close()}
			>
				✕
			</button>
		</div>
		<div class="tabs-border my-4 tabs">
			{#each ['Members', ...(owner ? ['Roles'] : []), ...(workspace.permissions.includes('members.invite') ? ['Invitations'] : []), ...(workspace.permissions.includes('channels.manage') ? ['Channels'] : [])] as item (item)}
				<button class="tab" class:tab-active={tab === item} onclick={() => (tab = item)}>
					{item}
				</button>
			{/each}
		</div>
		{#if error}<p class="mb-3 alert alert-error" role="alert">{error}</p>{/if}
		{#if busy}<progress class="progress mb-2 progress-primary"></progress>{/if}
		{#if loaded}
			<fieldset disabled={busy} class="flex min-w-0 flex-col gap-3">
				{#if tab === 'Members'}
					{#each members as member (member.id)}
						<div class="rounded-box border border-base-300 p-3">
							<div class="flex items-center gap-2">
								<strong class="mr-auto truncate">{member.nickname}</strong>
								{#if member.userId === workspace.ownerId}<span class="badge badge-primary">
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
												class="btn btn-xs"
												class:btn-primary={assigned}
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
										{:else if assigned}<span class="badge">{role.name}</span>{/if}
									{/each}
								</div>
							{/if}
						</div>
					{/each}
					{#if more}<button
							class="btn"
							onclick={() =>
								perform(async () => {
									const next = await api<Member[]>(
										'/members?after=' + encodeURIComponent(members[members.length - 1].id)
									);
									members.push(...next);
									more = next.length === 100;
								}, false)}
						>
							Load more
						</button>{/if}
				{:else if tab === 'Roles'}
					{#each roles as role (role.id)}
						<div class="flex items-center gap-2">
							<strong class="mr-auto truncate">{role.name}</strong>
							{#if role.isSystem}<span class="badge">System</span>{:else}
								<button class="btn btn-sm" onclick={() => edit(role)}>Edit</button>
								<button
									class="btn text-error btn-sm"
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
					<form
						class="mt-2 grid gap-3 border-t border-base-300 pt-4"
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
						<input
							class="input w-full"
							aria-label="Role name"
							placeholder="Role name"
							required
							maxlength="64"
							bind:value={title}
						/>
						{#each keys as key (key)}<label class="flex items-center gap-2">
								<input
									type="checkbox"
									class="checkbox checkbox-sm"
									bind:group={selected}
									value={key}
								/>{key}
							</label>{/each}
						<button class="btn btn-primary" type="submit">
							{editing ? 'Save role' : 'Create role'}
						</button>
						{#if editing}<button class="btn" type="button" onclick={() => edit()}>
								Cancel
							</button>{/if}
					</form>
				{:else if tab === 'Invitations'}
					{#each pending as invite (invite.id)}
						<div class="flex items-center gap-2">
							<span class="mr-auto truncate">{invite.email}</span><button
								class="btn btn-sm"
								onclick={() =>
									perform(async () => {
										await api('/invitations/' + invite.id, 'DELETE');
									})}
							>
								Revoke
							</button>
						</div>
					{:else}<p>No pending invitations</p>{/each}
				{:else}
					<form
						class="flex gap-2"
						onsubmit={(e) => {
							e.preventDefault();
							void perform(async () => {
								await api('/channels', 'POST', { name: channel });
								channel = '';
								dialog.close();
								await invalidateAll();
							}, false);
						}}
					>
						<input
							class="input flex-1"
							placeholder="Public channel name"
							aria-label="Public channel name"
							bind:value={channel}
							maxlength="80"
							required
						/>
						<button class="btn btn-primary" type="submit">Create channel</button>
					</form>
				{/if}
			</fieldset>
		{/if}
	</div>
</dialog>
