<script lang="ts">
	import { onDestroy } from 'svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { pb } from '#lib/pb.ts';
	import type { Message } from '#lib/type.ts';
	import FormModal from './FormModal.svelte';

	let {
		workspaceId,
		message,
		onClose,
		onDeleted
	}: {
		workspaceId: string;
		message: Message;
		onClose: () => void;
		onDeleted: (id: string) => void;
	} = $props();

	let submitting = $state(false);
	let errorMessage = $state('');
	const controller = new AbortController();
	onDestroy(() => controller.abort());

	async function remove() {
		if (submitting || message.deletedAt) return;
		const { id, channelId } = message;
		submitting = true;
		errorMessage = '';
		try {
			const response = await fetch(
				`/api/v1/workspaces/${workspaceId}/channels/${channelId}/messages/${id}`,
				{
					method: 'DELETE',
					signal: controller.signal,
					headers: { Accept: 'application/json', Authorization: `Bearer ${pb.authStore.token}` }
				}
			);
			if (!response.ok) {
				errorMessage = await apiErrorMessage(response);
				return;
			}
			if (!controller.signal.aborted) onDeleted(id);
		} catch {
			if (!controller.signal.aborted)
				errorMessage = 'Could not delete the message. Please try again.';
		} finally {
			submitting = false;
		}
	}
</script>

<FormModal
	open
	title="Delete message?"
	destructive
	submitText="Delete message"
	{submitting}
	{errorMessage}
	{onClose}
	onSubmit={remove}
>
	<p class="text-sm text-base-content/75">
		This message will be replaced with a deletion notice for everyone. You cannot undo this.
	</p>
	<blockquote class="rounded-xl border border-base-300 bg-base-200/60 p-3">
		<div class="flex flex-wrap items-baseline gap-x-2">
			<strong class="text-sm wrap-anywhere">{message.sender.nickname}</strong>
			<time class="text-xs text-base-content/60" datetime={message.createdAt}>
				{new Date(message.createdAt).toLocaleString()}
			</time>
		</div>
		<p class="mt-1 max-h-36 overflow-y-auto text-sm wrap-anywhere whitespace-pre-wrap">
			{message.content}
		</p>
	</blockquote>
</FormModal>
