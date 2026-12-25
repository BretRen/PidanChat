<script lang="ts">
	import { resolve } from '$app/paths';
	import { normalizeEmail, pb } from '#lib/pb.ts';
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { ApiResponse, Workspace } from '#lib/type.ts';
	import FormModal from './FormModal.svelte';

	let { workspace, token, onClose }: { workspace: Workspace; token: string; onClose: () => void } =
		$props();
	let email = $state('');
	let link = $state('');
	let submitting = $state(false);
	let errorMessage = $state('');
	let copied = $state(false);

	async function submit() {
		if (submitting) return;
		errorMessage = '';

		if (email === pb.authStore.record?.email) {
			errorMessage = "You can't invite yourself";
			return;
		}
		if (link) {
			try {
				await navigator.clipboard.writeText(link);
				copied = true;
			} catch {
				errorMessage = 'Select the link below and copy it manually.';
			}
			return;
		}

		submitting = true;
		try {
			const res = await fetch(`/api/v1/workspaces/${workspace.id}/invitations`, {
				method: 'POST',
				headers: {
					Accept: 'application/json',
					'Content-Type': 'application/json',
					Authorization: `Bearer ${token}`
				},
				body: JSON.stringify({ email: normalizeEmail(email) })
			});
			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}
			const { data }: ApiResponse<{ email: string; token: string }> = await res.json();
			email = data.email;
			link = new URL(resolve('/invites/[token]', { token: data.token }), window.location.origin)
				.href;
		} catch {
			errorMessage = 'Could not create an invitation. Please try again.';
		} finally {
			submitting = false;
		}
	}
</script>

<FormModal
	open
	title="Invite a member"
	submitText={link ? (copied ? 'Copied!' : 'Copy link') : 'Create link'}
	cancelText={link ? 'Done' : 'Cancel'}
	{onClose}
	{submitting}
	{errorMessage}
	onSubmit={submit}
>
	{#if link}
		<p class="text-sm wrap-anywhere">
			Share this one-time link with <strong>{email}</strong>. It expires in 7 days and won't be
			shown again after you close this window.
		</p>
		<label class="fieldset">
			<span class="fieldset-legend">Invitation link</span>
			<input class="input w-full" readonly value={link} onfocus={(e) => e.currentTarget.select()} />
		</label>
	{:else}
		<p class="text-sm wrap-anywhere">
			Invite someone to <strong>{workspace.name}</strong> as a member. They must sign in with this verified
			email address.
		</p>
		<label class="fieldset">
			<span class="fieldset-legend">Email address</span>
			<input
				class="input w-full"
				type="email"
				required
				maxlength="254"
				placeholder="teammate@example.com"
				disabled={submitting}
				bind:value={email}
			/>
		</label>
		<p class="text-sm text-base-content/70">
			Copy and share the link yourself. No email will be sent.
		</p>
	{/if}
</FormModal>
