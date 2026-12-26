<script lang="ts">
	import { untrack } from 'svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import type { ChatChannel } from '#lib/type.ts';
	import { invalidate } from '$app/navigation';
	import FormModal from './FormModal.svelte';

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
	let submitting = $state(false);
	let errorMessage = $state('');
	async function submit() {
		if (submitting || !hasChanges) return;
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
</script>

<FormModal
	{open}
	title="Update Channel"
	submitText="Update"
	cancelText="Cancel"
	{onClose}
	{submitting}
	submitDisabled={!hasChanges}
	{errorMessage}
	onSubmit={submit}
>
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
</FormModal>
