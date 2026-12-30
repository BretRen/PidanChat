<script lang="ts">
	import { channelPermissions } from '#lib/channelPermissions.ts';
	import { untrack } from 'svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import ChannelMembers from './ChannelMembers.svelte';
	import type { ChatChannel, Workspace } from '#lib/type.ts';
	import { invalidate } from '$app/navigation';
	import FormModal from './FormModal.svelte';
	import DeleteChannelModal from './DeleteChannelModal.svelte';

	let {
		channel,
		workspace,
		changing,
		membershipError,
		onMembership,
		token,
		currentUserId,
		onClose,
		open
	}: {
		channel: ChatChannel;
		workspace: Workspace;
		changing: boolean;
		membershipError: string;
		onMembership: (id: string, joined: boolean) => Promise<void>;
		currentUserId?: string;
		token: string;
		onClose: () => void;
		open: boolean;
	} = $props();
	const workspaceId = $derived(workspace.id);
	const permissions = $derived(channelPermissions(workspace, channel));
	const canManage = $derived(permissions.edit);
	let managingMembers = $state(false);
	let newChannelName = $state(untrack(() => channel.name));
	let newChannelDescription = $state(untrack(() => channel.description));

	const hasChanges = $derived(
		newChannelName !== channel.name || newChannelDescription !== channel.description
	);

	const canSubmit = $derived(hasChanges && newChannelName.trim().length > 0);
	let submitting = $state(false);
	let errorMessage = $state('');
	async function submit() {
		if (!canManage || changing || submitting || !canSubmit) return;
		errorMessage = '';

		submitting = true;
		try {
			const res = await fetch(`/api/v1/workspaces/${workspaceId}/channels/${channel.id}`, {
				method: 'PATCH',
				headers: {
					Accept: 'application/json',
					'Content-Type': 'application/json',
					Authorization: `Bearer ${token}`
				},
				body: JSON.stringify({
					...(newChannelName !== channel.name && { name: newChannelName }),
					...(newChannelDescription !== channel.description && {
						description: newChannelDescription
					})
				})
			});
			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}

			await invalidate(`/api/v1/workspaces/${workspaceId}/channels`);

			toast.success('Channel updated successfully.');
			onClose();
		} catch {
			errorMessage = 'Could not update the channel. Please try again.';
		} finally {
			submitting = false;
		}
	}

	type Tab = 'About' | 'Members' | 'Settings';

	const tabs: Tab[] = $derived(canManage ? ['About', 'Members', 'Settings'] : ['About', 'Members']);
	let tab = $state<Tab>('About');

	$effect(() => {
		if (open) {
			untrack(() => {
				tab = 'About';
				newChannelName = channel.name;
				newChannelDescription = channel.description;
				errorMessage = '';
			});
		}
	});

	let openDelete = $state(false);
</script>

<FormModal
	{open}
	title="Channel Settings"
	submitText="Save"
	cancelText={canManage && tab === 'Settings' ? 'Cancel' : 'Close'}
	{onClose}
	submitting={submitting || changing || managingMembers}
	submitDisabled={!canSubmit}
	errorMessage={tab === 'About' ? membershipError : tab === 'Settings' ? errorMessage : ''}
	onSubmit={canManage && tab === 'Settings' ? submit : undefined}
	boxClass="h-[80dvh] max-h-125 w-[calc(100%-1.5rem)] max-w-2xl"
>
	<nav
		aria-label="Channel settings sections"
		class="flex shrink-0 overflow-x-auto border-b border-base-300 px-3 sm:gap-2 sm:px-5"
	>
		{#each tabs as item (item)}
			<button
				type="button"
				class="flex shrink-0 items-center gap-2 border-b-2 border-transparent px-2 py-3 text-sm font-medium text-base-content/65 hover:text-base-content aria-pressed:border-primary aria-pressed:text-primary sm:px-3"
				disabled={submitting || changing || managingMembers}
				aria-pressed={tab === item}
				onclick={() => (tab = item)}
			>
				{item}
			</button>
		{/each}
	</nav>

	{#if tab === 'About'}
		<div class="space-y-2 px-1">
			<div class="flex flex-wrap items-center gap-2">
				<h4 class="text-lg font-semibold wrap-anywhere">{channel.name}</h4>
				<span class="badge badge-soft badge-sm">
					{channel.isPrivate ? 'Private' : 'Public'}
				</span>{#if channel.myRole === 'manager'}<span
						class="badge badge-soft badge-sm badge-primary"
					>
						Channel manager
					</span>{/if}
			</div>
			<p class="text-sm wrap-anywhere whitespace-pre-wrap text-base-content/70">
				{channel.description || 'No description yet.'}
			</p>
		</div>
		<div
			class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-base-300 p-4"
		>
			<p class="text-sm">
				{channel.isPrivate
					? 'If you leave, another member with permission must add you back.'
					: channel.joined
						? 'You’re a member of this channel.'
						: 'You’re previewing this channel.'}
			</p>
			<button
				type="button"
				class="btn btn-soft btn-sm"
				class:btn-error={channel.joined}
				class:btn-primary={!channel.joined}
				disabled={changing || submitting}
				onclick={() => onMembership(channel.id, !channel.joined)}
			>
				{#if changing}<span class="loading loading-xs loading-spinner"></span>{/if}
				{channel.joined ? 'Leave Channel' : 'Join Channel'}
			</button>
		</div>
	{:else if tab === 'Members'}
		{#if open}
			<ChannelMembers {workspace} {channel} {currentUserId} {token} bind:busy={managingMembers} />
		{/if}
	{:else if canManage}
		<label class="fieldset">
			<span class="fieldset-legend">Channel Name</span>
			<input
				class="input w-full"
				type="text"
				required
				maxlength="80"
				disabled={submitting || channel.name === 'general'}
				bind:value={newChannelName}
				placeholder="Example"
			/>
		</label>

		<fieldset class="fieldset">
			<legend class="fieldset-legend">Channel Description</legend>
			<textarea
				class="textarea h-28 w-full"
				placeholder="What is this channel about?"
				disabled={submitting}
				maxlength="2000"
				bind:value={newChannelDescription}></textarea>
			<p class="label">Max 2000 characters</p>
		</fieldset>
		{#if permissions.delete}<section class="mt-6 space-y-3">
				<h3 class="text-sm font-semibold text-error">Danger Zone</h3>

				<div
					class="flex flex-col gap-4 rounded-xl border border-error/30 p-4 sm:flex-row sm:items-center"
				>
					<div class="min-w-0 flex-1">
						<h4 class="text-sm font-semibold">Delete this channel</h4>
						<p class="mt-1 text-xs text-base-content/60">
							Permanently delete this channel and all its messages. This action cannot be undone.
						</p>
					</div>

					<button
						type="button"
						class="btn shrink-0 btn-soft btn-error btn-sm"
						disabled={submitting}
						onclick={() => (openDelete = true)}
					>
						Delete Channel
					</button>
				</div>
			</section>{/if}
	{/if}
</FormModal>
{#if permissions.delete}
	<DeleteChannelModal
		open={openDelete}
		onClose={(finished?) => {
			openDelete = false;
			if (finished) onClose();
		}}
		{channel}
		{token}
		{workspaceId}
	/>
{/if}
