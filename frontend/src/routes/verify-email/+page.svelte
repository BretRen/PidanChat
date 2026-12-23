<script lang="ts">
	import { apiErrorMessage } from '#lib/errors.ts';
	import { page } from '$app/state';
	import { invalidate } from '$app/navigation';

	let token = $derived(page.url.searchParams.get('token'));
	let errorMessage = $state('');
	let isSuccess = $state(false);

	$effect(() => {
		async function verify() {
			if (!token) {
				errorMessage = 'Missing verification token.';
				return;
			}
			const res = await fetch(`/api/v1/email-verifications/${encodeURIComponent(token)}`, {
				method: 'PUT',
				headers: {
					Accept: 'application/json'
				}
			});

			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}

			isSuccess = true;
			await invalidate('app:profile');
		}
		void verify();
	});
</script>

<svelte:head>
	<title>Verify Email · PidanChat</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
	<div class="w-full max-w-md bg-base-100">
		{#if isSuccess}
			<div
				role="alert"
				class="alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-success"
			>
				<span class="min-w-0 flex-1">Email verification successful</span>
			</div>
		{:else if errorMessage}
			<div
				role="alert"
				class="alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-error"
			>
				<span class="min-w-0 flex-1 whitespace-pre-line">{errorMessage}</span>
			</div>
		{:else}
			<div
				role="alert"
				class="alert flex w-full flex-row items-center justify-between gap-4 alert-soft alert-info"
			>
				<span class="loading"></span>
				<span class="min-w-0 flex-1"> Please wait, verifing... </span>
			</div>
		{/if}
	</div>
</div>
