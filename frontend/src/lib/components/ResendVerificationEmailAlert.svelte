<script lang="ts">
	import { onDestroy } from 'svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { User } from '#lib/type.ts';

	let { user, token, onlyButton }: { user?: User; token: string; onlyButton?: boolean } = $props();

	let isVerified = $derived(user?.unverifiedEmail === null);

	let disabled = $state(false);
	let loading = $state(false);
	let cooldownRemaining = $state(0);
	let errorMessage = $state('');

	let cooldownTimer: ReturnType<typeof setInterval> | undefined;

	onDestroy(() => {
		if (cooldownTimer) clearInterval(cooldownTimer);
	});

	// The server always answers 204 and enforces its own one-minute cooldown,
	// so the client tracks the same window to re-enable the button.
	function startCooldown() {
		disabled = true;
		cooldownRemaining = 60;
		if (cooldownTimer) clearInterval(cooldownTimer);
		cooldownTimer = setInterval(() => {
			cooldownRemaining -= 1;
			if (cooldownRemaining <= 0) {
				clearInterval(cooldownTimer);
				cooldownTimer = undefined;
				disabled = false;
			}
		}, 1000);
	}

	async function handleResend() {
		loading = true;
		errorMessage = '';

		try {
			const res = await fetch('/api/v1/account/email-verifications', {
				method: 'POST',
				headers: {
					Accept: 'application/json',
					Authorization: `Bearer ${token}`
				}
			});

			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}

			startCooldown();
		} catch {
			errorMessage = 'Unable to send the email. Please check your connection and try again.';
		} finally {
			loading = false;
		}
	}
</script>

{#if !isVerified}
	{#if onlyButton}
		<button
			type="button"
			class="btn shrink-0 btn-ghost whitespace-nowrap btn-sm btn-warning"
			disabled={disabled || loading}
			onclick={handleResend}
		>
			{#if loading}
				<span class="loading loading-sm"></span>Sending...
			{:else if disabled}
				Sent! Resend in {cooldownRemaining}s
			{:else}
				Resend verification email
			{/if}
		</button>
	{:else}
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
				onclick={handleResend}
			>
				{#if loading}
					<span class="loading loading-sm"></span>Sending...
				{:else if disabled}
					Sent! Resend in {cooldownRemaining}s
				{:else}
					Resend verification email
				{/if}
			</button>
		</div>
	{/if}
	{#if errorMessage}
		<div
			role="alert"
			class="mb-4 alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-error"
		>
			<span class="min-w-0 flex-1 whitespace-pre-line">
				{errorMessage}
			</span>
		</div>
	{/if}
{/if}
