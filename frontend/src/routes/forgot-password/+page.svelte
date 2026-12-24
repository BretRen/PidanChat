<script lang="ts">
	import type { PageProps } from './$types';
	import { resolve } from '$app/paths';
	import { apiErrorMessage } from '#lib/errors.ts';

	let email = $state('');

	let isLoading = $state(false);
	let errorMessage = $state('');
	let isSuccess = $state(false);

	let { data }: PageProps = $props();

	async function handleForgotPassword(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';

		if (!email) {
			errorMessage = 'Please fill the email field.';
			return;
		}

		isLoading = true;

		try {
			const res = await fetch('/api/v1/auth/forgot-password', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					email
				})
			});

			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}
			isSuccess = true;
			errorMessage = '';
		} catch {
			errorMessage = 'Unable to complete the request. Please try again.';
		} finally {
			isLoading = false;
		}
	}
</script>

<svelte:head>
	<title>Forgot Password · PidanChat</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
	<div class="card w-full max-w-md border border-base-300 bg-base-100 shadow-xl lg:max-w-lg">
		<div class="card-body gap-4">
			<div class="text-center">
				<h1 class="text-2xl font-bold text-base-content">Forgot Password</h1>
				<p class="mt-1 text-sm text-base-content/70">Please remember your password!</p>
			</div>

			{#if data.user && data.token}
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
						You're already logged in. You can update your password in your
						<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -->
						<a class="link" href={`${resolve('profile')}?edit=1`}> profile </a>
						if you know your current one.
					</span>
				</div>
			{/if}

			{#if errorMessage}
				<div role="alert" class="alert alert-soft py-2.5 text-sm alert-error">
					<svg
						xmlns="http://www.w3.org/2000/svg"
						class="h-5 w-5 shrink-0 stroke-current"
						fill="none"
						viewBox="0 0 24 24"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"
						/>
					</svg>
					<span class="whitespace-pre-line">{errorMessage}</span>
				</div>
			{/if}

			{#if isSuccess}
				<div role="alert" class="alert alert-soft text-sm alert-success">
					<svg
						xmlns="http://www.w3.org/2000/svg"
						class="h-5 w-5 shrink-0 stroke-current"
						fill="none"
						viewBox="0 0 24 24"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"
						/>
					</svg>
					<span> If an account with that email exists, we've sent you a password reset link. </span>
				</div>
			{:else}
				<form onsubmit={handleForgotPassword} class="flex flex-col gap-3">
					<fieldset class="fieldset">
						<legend class="fieldset-legend">Email</legend>
						<input
							type="email"
							bind:value={email}
							placeholder="name@example.com"
							class="input-bordered input w-full"
							required
						/>
					</fieldset>

					<button type="submit" class="btn mt-2 w-full btn-primary" disabled={isLoading}>
						{#if isLoading}
							<span class="loading loading-sm loading-spinner"></span>
							Sending...
						{:else}
							Send Reset Email
						{/if}
					</button>
				</form>
			{/if}
		</div>
	</div>
</div>
