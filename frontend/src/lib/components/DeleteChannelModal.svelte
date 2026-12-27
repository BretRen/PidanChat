<script lang="ts">
	import type { ChatChannel } from '#lib/type.ts';
	import FormModal from './FormModal.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { invalidate } from '$app/navigation';
	import { toast } from '#lib/toast.svelte.ts';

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
		onClose: (finished?: boolean) => void;
		open: boolean;
	} = $props();

	let submitting = $state(false);
	let errorMessage = $state('');

	let count = $state(3);
	let disabled = $derived(count > 0);

	let buttonMessage = $derived(count > 0 ? `Are you sure? (${count})` : 'Delete');

	$effect(() => {
		if (!open) return;

		errorMessage = '';
		count = 3;
		const timer = setInterval(() => {
			count -= 1;

			if (count <= 0) {
				clearInterval(timer);
			}
		}, 1000);

		return () => clearInterval(timer);
	});

	async function submit() {
		if (submitting) return;
		errorMessage = '';

		submitting = true;
		try {
			const res = await fetch(`/api/v1/workspaces/${workspaceId}/channels/${channel.id}`, {
				method: 'DELETE',
				headers: {
					Accept: 'application/json',
					Authorization: `Bearer ${token}`
				}
			});
			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}

			onClose(true);
			await invalidate(`/api/v1/workspaces/${workspaceId}/channels`);
			toast.success('Channel deleted successfully.');
		} catch {
			errorMessage = 'Could not delete the channel. Please try again.';
		} finally {
			submitting = false;
		}
	}
</script>

<FormModal
	{open}
	destructive
	title="Delete Channel"
	submitText={buttonMessage}
	cancelText="Cancel"
	{onClose}
	{submitting}
	submitDisabled={disabled}
	{errorMessage}
	onSubmit={submit}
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
			Permanently delete <strong>#{channel.name}</strong>
			and all its messages. This action cannot be undone.
		</span>
	</div>
</FormModal>
