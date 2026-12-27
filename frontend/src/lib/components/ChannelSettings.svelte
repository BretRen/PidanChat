<script lang="ts">
	import { untrack } from 'svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import type { ChatChannel } from '#lib/type.ts';
	import { invalidate } from '$app/navigation';
	import FormModal from './FormModal.svelte';
	import DeleteChannelModal from './DeleteChannelModal.svelte';

	let {
		channel,
		token,
		workspaceId,
		onClose,
		open
	}: {
		channel: ChatChannel;
		workspaceId: string;
		token: string;
		onClose: () => void;
		open: boolean;
	} = $props();
	let newChannelName = $state(untrack(() => channel.name));
	let newChannelDescription = $state(untrack(() => channel.description));

	const hasChanges = $derived(
		newChannelName !== channel.name || newChannelDescription !== channel.description
	);

	const canSubmit = $derived(hasChanges && newChannelName.trim().length > 0);
	let submitting = $state(false);
	let errorMessage = $state('');
	async function submit() {
		if (submitting || !canSubmit) return;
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

	type Tab = 'About' | 'Settings';

	const tabs: Tab[] = ['About', 'Settings'];
	let tab = $state<Tab>('About');

	$effect(() => {
		if (open) {
			untrack(() => {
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
	cancelText="Cancel"
	{onClose}
	{submitting}
	submitDisabled={!canSubmit}
	{errorMessage}
	onSubmit={submit}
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
				aria-pressed={tab === item}
				onclick={() => (tab = item)}
			>
				{item}
			</button>
		{/each}
	</nav>

	{#if tab === 'About'}
		<fieldset class="fieldset">
			<legend class="fieldset-legend">Channel Name</legend>
			<p class="input w-full">{newChannelName}</p>
		</fieldset>

		<fieldset class="fieldset min-w-0">
			<legend class="fieldset-legend">Channel Description</legend>
			<p class="textarea h-28 w-full min-w-0 overflow-y-auto wrap-anywhere whitespace-pre-wrap">
				{newChannelDescription}
			</p>
		</fieldset>
	{/if}
	{#if tab === 'Settings'}
		<label class="fieldset">
			<span class="fieldset-legend">Channel Name</span>
			<input
				class="input w-full"
				type="text"
				required
				maxlength="80"
				disabled={submitting}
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
		<section class="mt-6 space-y-3">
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
		</section>
	{/if}
</FormModal>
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
