<script lang="ts">
	import type { ErrorData } from '#lib/errors.ts';

	let email = $state('');
	let password = $state('');

	let isLoading = $state(false);
	let errorMessage = $state('');
	let isSuccess = $state(false);

	let errorsData = $state<ErrorData[]>();

	let { data }: any = $props();

	$effect(() => {
		console.log('page data:', data);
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
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					email,
					password
				})
			});

			const data = await res.json();

			if (!res.ok) {
				const errors = data.errors as ErrorData[];
				console.log(errors);

				errorsData = errors;
				return;
			}
			localStorage.setItem('pdnode_auth_user', JSON.stringify(data));
			isSuccess = true;
			errorsData = undefined;
			errorMessage = '';
		} catch (err: any) {
			errorMessage = 'Registration failed: Unknown Error';
		} finally {
			isLoading = false;
		}
	}
</script>

<svelte:head>
	<title>Login · ChatRoom</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
	<div class="card w-full max-w-md border border-base-300 bg-base-100 shadow-xl lg:max-w-lg">
		<div class="card-body gap-4">
			<div class="text-center">
				<h1 class="text-2xl font-bold text-base-content">Login</h1>
				<p class="mt-1 text-sm text-base-content/70">Sign in to continue to ChatRooM.</p>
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
					<span>{errorMessage}</span>
				</div>
			{/if}

			{#if errorsData}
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
					<span>
						{#each errorsData.filter((t) => t.field !== 'passwordConfirmation') as e}
							<p>{e.message}</p>
						{/each}
					</span>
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
							href="/dashboard"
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
						<legend class="fieldset-legend">Password</legend>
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
				<a href="/register" class="link font-medium link-primary"> Register</a>
			</p>
		</div>
	</div>
</div>
