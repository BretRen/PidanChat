<script lang="ts">
	import type { ApiResponse, AuthData } from '#lib/type.ts';
	import type { PageProps } from './$types';
	import { resolve } from '$app/paths';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';

	let email = $state('');
	let password = $state('');

	let isLoading = $state(false);
	let errorMessage = $state('');
	let isSuccess = $state(false);

	let { data }: PageProps = $props();

	$effect(() => {
		if (data.user && !isSuccess) {
			isLoading = true;
			errorMessage = 'You already logged!';
		}
	});

	async function handleLogin(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';

		if (!email || !password) {
			errorMessage = 'Please fill all fields.';
			return;
		}

		isLoading = true;

		try {
			const res = await fetch('/api/v1/auth/login', {
				method: 'POST',
				headers: {
					Accept: 'application/json',
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					email,
					password
				})
			});

			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}
			const data: ApiResponse<AuthData> = await res.json();
			localStorage.setItem('pdnode_auth_user', JSON.stringify(data));
			isSuccess = true;
			errorMessage = '';

			const invite = /^\/invites\/([A-Za-z0-9_-]{32})$/.exec(
				page.url.searchParams.get('returnTo') ?? ''
			);
			if (invite) {
				await goto(resolve('/invites/[token]', { token: invite[1] }), {
					replace: true,
					refreshAll: true
				});
			} else {
				await goto(resolve('/dashboard'), { replace: true, refreshAll: true });
			}
		} catch {
			errorMessage = 'Unable to complete the request. Please try again.';
		} finally {
			isLoading = false;
		}
	}
</script>

<svelte:head>
	<title>Login · PidanChat</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
	<div class="card w-full max-w-md border border-base-300 bg-base-100 shadow-xl lg:max-w-lg">
		<div class="card-body gap-4">
			<div class="text-center">
				<h1 class="text-2xl font-bold text-base-content">Login</h1>
				<p class="mt-1 text-sm text-base-content/70">Sign in to continue to PidanChat.</p>
			</div>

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
					<span>
						Welcome! You have successfully login, please head to the <a
							href={resolve('/dashboard')}
							class="link"
						>
							Dashboard
						</a> to explore more.
					</span>
				</div>
			{:else}
				<form onsubmit={handleLogin} class="flex flex-col gap-3">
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

					<fieldset class="fieldset">
						<legend class="fieldset-legend flex w-full justify-between">
							<span>Password</span><a
								href={resolve('/forgot-password')}
								class="link link-primary no-underline"
							>
								Forgot password?
							</a>
						</legend>
						<input
							type="password"
							bind:value={password}
							placeholder="At least 8 characters"
							class="input-bordered input w-full"
							required
							minlength="8"
						/>
					</fieldset>

					<div class="mt-1 text-center text-sm text-gray-400">
						By logging in, you agree to our
						<a href="https://pdnode.com/terms" class="link link-primary">Terms of Service</a>
						and
						<a href="https://pdnode.com/privacy" class="link link-primary">Privacy Policy</a>
					</div>

					<button type="submit" class="btn mt-2 w-full btn-primary" disabled={isLoading}>
						{#if isLoading}
							<span class="loading loading-sm loading-spinner"></span>
							Login...
						{:else}
							Login
						{/if}
					</button>
				</form>
			{/if}

			<div class="divider my-1 text-xs text-base-content/50">OR</div>

			<p class="text-center text-sm text-base-content/80">
				Don't have an account yet?
				<a href={resolve('/register')} class="link font-medium link-primary"> Register</a>
			</p>
		</div>
	</div>
</div>
