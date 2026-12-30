<script lang="ts">
	import { channelPermissions } from '#lib/channelPermissions.ts';
	import { invalidate } from '$app/navigation';
	import { onMount } from 'svelte';
	import { ArrowLeft, UserPlus } from '@lucide/svelte';
	import type { ApiResponse, ChatChannel, ChannelRole, Workspace } from '#lib/type.ts';
	import { apiErrorMessage } from '#lib/errors.ts';
	import Avatar from './Avatar.svelte';

	type Member = { id: string; userId: string; nickname: string; role?: ChannelRole };
	let {
		workspace,
		channel,
		currentUserId,
		token,
		busy = $bindable(false)
	}: {
		workspace: Workspace;
		channel: ChatChannel;
		currentUserId?: string;
		token: string;
		busy?: boolean;
	} = $props();

	const permissions = $derived(channelPermissions(workspace, channel));
	const canManage = $derived(permissions.members);
	let roleTarget = $state('');
	const base = $derived('/api/v1/workspaces/' + workspace.id);
	const url = $derived(base + '/channels/' + channel.id + '/members');
	const controller = new AbortController();
	let members = $state<Member[]>([]);
	let candidates = $state<Member[]>([]);
	let offset = 0;
	let moreMembers = $state(true);
	let moreCandidates = $state(true);
	let adding = $state(false);
	let removing = $state('');
	let loading = $state(false);
	let loadError = $state('');
	let error = $state('');
	let notice = $state('');
	const joined = $derived(new Set(members.map((m) => m.userId)));
	const more = $derived(adding ? moreCandidates : moreMembers);

	onMount(() => {
		void load();
		return () => controller.abort();
	});

	async function request(path: string, options: RequestInit = {}) {
		const response = await fetch(path, {
			...options,
			headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' },
			signal: controller.signal
		});
		if (!response.ok) throw new Error(await apiErrorMessage(response));
		return response;
	}

	async function loadChannelPage() {
		const response = await request(url + '?offset=' + offset);
		const { data }: ApiResponse<Member[]> = await response.json();
		// Offset pages can overlap when someone joins between requests.
		members = [...members, ...data.filter((m) => !joined.has(m.userId))];
		offset += data.length;
		moreMembers = data.length === 50;
	}

	async function load() {
		if (loading) return;
		loading = true;
		loadError = '';
		try {
			if (!adding) {
				if (moreMembers) await loadChannelPage();
				return;
			}
			// The workspace directory does not include channel membership.
			while (moreMembers) await loadChannelPage();
			const after = candidates.at(-1)?.id ?? '';
			const response = await request(base + '/members?after=' + encodeURIComponent(after));
			const { data }: ApiResponse<Member[]> = await response.json();
			candidates = [...candidates, ...data];
			moreCandidates = data.length === 100;
		} catch (err) {
			loadError = err instanceof Error ? err.message : 'Could not load members.';
		} finally {
			loading = false;
		}
	}

	function switchList() {
		adding = !adding;
		roleTarget = '';
		removing = '';
		error = '';
		notice = '';
		loadError = '';
		if (adding) {
			candidates = [];
			moreCandidates = true;
			void load();
		} else if (!members.length) void load();
	}

	async function changeRole(member: Member) {
		if (busy || loading || !permissions.edit) return;
		const role = member.role === 'manager' ? 'member' : 'manager';
		busy = true;
		error = '';
		notice = '';
		try {
			await request(url + '/' + member.id, { method: 'PATCH', body: JSON.stringify({ role }) });
			member.role = role;
			notice = `${member.nickname} is now a channel ${role}.`;
			await invalidate(base + '/channels');
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not update channel role.';
		} finally {
			roleTarget = '';
			busy = false;
		}
	}

	async function change(member: Member) {
		if (busy || loading || !canManage) return;
		busy = true;
		error = '';
		notice = '';
		try {
			if (adding) {
				await request(url, { method: 'POST', body: JSON.stringify({ userId: member.userId }) });
				notice = 'Added ' + member.nickname + ' to #' + channel.name + '.';
				adding = false;
				// POST returns 204. Fetch the new membership ID and reset offset pagination.
				members = [];
				offset = 0;
				moreMembers = true;
				await load();
			} else {
				await request(url + '/' + member.id, { method: 'DELETE' });
				members = members.filter((m) => m.id !== member.id);
				offset--;
				notice = 'Removed ' + member.nickname + ' from #' + channel.name + '.';
			}
		} catch (err) {
			error = err instanceof Error ? err.message : 'Could not update channel members.';
		} finally {
			removing = '';
			busy = false;
		}
	}
</script>

<div class="flex min-h-0 flex-1 flex-col gap-3">
	<div class="flex items-center justify-between gap-2">
		<h3 class="min-w-0 truncate font-semibold">
			{adding ? 'Workspace members' : '#' + channel.name}
		</h3>
		{#if canManage}
			<button
				type="button"
				class="btn shrink-0 btn-sm"
				class:btn-primary={!adding}
				disabled={busy || loading}
				onclick={switchList}
			>
				{#if adding}<ArrowLeft size={15} /> Back{:else}<UserPlus size={15} /> Add members{/if}
			</button>
		{/if}
	</div>
	{#if error}<p role="alert" class="text-sm text-error">{error}</p>
	{:else if notice}<p role="status" class="text-sm text-success">{notice}</p>{/if}
	<div class="min-h-0 overflow-y-auto overscroll-contain" aria-busy={loading || busy}>
		{#key adding}
			<ul class="divide-y divide-base-200">
				{#each adding ? candidates : members as member (member.id)}
					{@const self = member.userId === currentUserId}
					{@const owner = member.userId === workspace.ownerId}
					<li class="flex flex-wrap items-center gap-2 py-2.5">
						<Avatar id={member.userId} name={member.nickname} sizeClass="w-9" />
						<span class="min-w-0 flex-1 truncate text-sm font-medium" title={member.nickname}>
							{member.nickname}{self ? ' (you)' : ''}
						</span>
						{#if owner}<span class="badge badge-soft badge-sm badge-primary">Owner</span>{/if}
						{#if !adding && member.role === 'manager'}<span class="badge badge-soft badge-sm">
								Manager
							</span>{/if}
						{#if !adding && permissions.edit && removing !== member.id}
							{@const demoting = member.role === 'manager'}
							{#if roleTarget === member.id}
								<div class="flex w-full flex-wrap items-center justify-end gap-2">
									<span class="mr-auto text-sm wrap-anywhere">
										{demoting
											? self
												? 'Step down as channel manager?'
												: `Remove manager rights from ${member.nickname}?`
											: `Let ${member.nickname} edit this channel and manage its members and managers?`}
									</span>
									<button
										type="button"
										class="btn btn-ghost btn-sm"
										disabled={busy}
										onclick={() => (roleTarget = '')}
									>
										Cancel
									</button>
									<button
										type="button"
										class="btn btn-primary btn-sm"
										disabled={busy || loading}
										onclick={() => changeRole(member)}
									>
										Confirm
									</button>
								</div>
							{:else}
								<button
									type="button"
									class="btn btn-ghost btn-sm"
									disabled={busy || loading}
									onclick={() => {
										removing = '';
										roleTarget = member.id;
									}}
								>
									{demoting ? (self ? 'Step down' : 'Demote') : 'Make manager'}
								</button>
							{/if}
						{/if}
						{#if adding}
							{#if joined.has(member.userId) || (self && channel.joined)}
								<span class="text-xs text-base-content/60">Joined</span>
							{:else if !self && canManage}
								<button
									type="button"
									class="btn btn-soft btn-primary btn-sm"
									disabled={busy || loading}
									onclick={() => change(member)}
								>
									Add
								</button>
							{/if}
						{:else if canManage && !self && !owner && roleTarget !== member.id}
							{#if removing === member.id}
								<div class="flex w-full flex-wrap items-center justify-end gap-2">
									<span class="mr-auto text-sm">Remove from this channel?</span>
									<button
										type="button"
										class="btn btn-ghost btn-sm"
										disabled={busy}
										onclick={() => (removing = '')}
									>
										Cancel
									</button>
									<button
										type="button"
										class="btn btn-error btn-sm"
										disabled={busy || loading}
										onclick={() => change(member)}
									>
										Confirm
									</button>
								</div>
							{:else}
								<button
									type="button"
									class="btn btn-ghost text-error btn-sm"
									disabled={busy || loading}
									onclick={() => {
										roleTarget = '';
										removing = member.id;
									}}
								>
									Remove
								</button>
							{/if}
						{/if}
					</li>
				{:else}
					{#if !loading && !loadError}<li class="py-6 text-center text-sm text-base-content/60">
							No members yet.
						</li>{/if}
				{/each}
			</ul>
		{/key}
		{#if loadError}<p role="alert" class="text-sm text-error">{loadError}</p>{/if}
		{#if loading}<div class="flex justify-center p-3">
				<span aria-label="Loading members" class="loading loading-sm loading-spinner"></span>
			</div>
		{:else if more}<button
				type="button"
				disabled={busy}
				class="btn w-full btn-ghost btn-sm"
				onclick={load}
			>
				{loadError ? 'Retry' : 'Load more'}
			</button>{/if}
	</div>
</div>
