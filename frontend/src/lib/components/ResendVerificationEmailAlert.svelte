<script lang="ts">
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { User } from '../../routes/+layout';

	let { user, token }: { user?: User; token: string } = $props();

	let isVerified = $derived(user?.unverifiedEmail === null);

	let disabled = $state(false);
	let loading = $state(false);

	let errorMessage = $state('');
</script>

{#if !isVerified}
	<div
		role="alert"
		class="mb-4 alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-warning"
	>
		<span class="min-w-0 flex-1">
			Your email has not been verified yet and you cannot perform any changes including creating.
		</span>
		<button
			type="button"
			class="btn shrink-0 btn-ghost whitespace-nowrap btn-sm btn-warning"
			disabled={disabled || loading}
			onclick={async () => {
				loading = true;
				const res = await fetch('/api/v1/account/email-verifications', {
					method: 'POST',
					headers: {
						Accept: 'application/json',
						Authorization: `Bearer ${token}`
					}
				});

				if (!res.ok) {
					errorMessage = await apiErrorMessage(res);
					loading = false;
					return;
				}
				loading = false;
				disabled = true;
			}}
		>
			{#if loading}
				<span class="loading loading-sm"></span>Sending...
			{:else if disabled}
				Sent!
			{:else}
				Resend verification email
			{/if}
		</button>
	</div>
	{#if errorMessage}
		<div
			role="alert"
			class="mb-4 alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-error"
		>
			<span class="min-w-0 flex-1">
				{errorMessage}
			</span>
		</div>
	{/if}
{/if}
