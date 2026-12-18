<script lang="ts">
	import type { ErrorData } from '#lib/errors.ts';
	import { resolve } from '$app/paths';

	let name = $state('');
	let email = $state('');
	let password = $state('');
	let confirmPassword = $state('');
	let agreeTerms = $state(false);

	let isLoading = $state(false);
	let errorMessage = $state('');
	let isSuccess = $state(false);

	let passwordsMatch = $derived(confirmPassword === '' || password === confirmPassword);

	let errorsData = $state<ErrorData[]>();

	let { data }: any = $props();

	$effect(() => {
		console.log('page data:', data);
		if (data.user && !isSuccess) {
			isLoading = true;
			errorMessage = 'You already logged!';
		}
	});

	async function handleRegister(event: SubmitEvent) {
		event.preventDefault();
		errorMessage = '';

		if (!name || !email || !password || !confirmPassword) {
			errorMessage = 'Please fill all fields.';
			return;
		} else if (!agreeTerms) {
			errorMessage = 'Agreeing to the terms is required for registration.';
			return;
		} else if (!passwordsMatch) {
			errorMessage = 'The two passwords entered do not match.';
			return;
		}

		isLoading = true;

		try {
			const res = await fetch('/api/v1/auth/signup', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json'
				},
				body: JSON.stringify({
					nickname: name,
					email,
					password,
					passwordConfirmation: confirmPassword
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
			errorMessage = '';
			errorsData = undefined;
		} catch (err: any) {
			errorMessage = 'Registration failed: Unknown Error';
		} finally {
			isLoading = false;
		}
	}
</script>

<svelte:head>
	<title>Register · ChatRoom</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
	<div class="card w-full max-w-md border border-base-300 bg-base-100 shadow-xl lg:max-w-lg">
		<div class="card-body gap-4">
			<div class="text-center">
				<h1 class="text-2xl font-bold text-base-content">Create a new account</h1>
				<p class="mt-1 text-sm text-base-content/70">
					Fill in the information below to complete your registration.
				</p>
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
						Welcome! You have successfully registered, please head to the <a
							href={resolve('/dashboard')}
							class="link"
						>
							Dashboard
						</a> to explore more.
					</span>
				</div>
			{:else}
				<form onsubmit={handleRegister} class="flex flex-col gap-3">
					<fieldset class="fieldset">
						<legend class="fieldset-legend">Display Name</legend>
						<input
							type="text"
							bind:value={name}
							placeholder="Display Name"
							class="input-bordered input w-full"
							required
							minlength="3"
						/>
					</fieldset>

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

					<fieldset class="fieldset">
						<legend class="fieldset-legend">Confirm Password</legend>
						<input
							type="password"
							bind:value={confirmPassword}
							placeholder="Enter password again"
							class="input w-full {passwordsMatch ? 'input-bordered' : 'input-error'}"
							required
						/>
						{#if !passwordsMatch}
							<p class="fieldset-label text-error">The two passwords entered do not match.</p>
						{/if}
					</fieldset>

					<div class="mt-1">
						<label class="label cursor-pointer justify-start gap-2.5">
							<input
								type="checkbox"
								bind:checked={agreeTerms}
								class="checkbox checkbox-sm checkbox-primary"
							/>
							<span class="label-text text-sm">
								I have read and agree to the
								<a href="https://pdnode.com/terms" class="link link-primary">Terms of Service</a>
								and
								<a href="https://pdnode.com/privacy" class="link link-primary">Privacy Policy</a>
							</span>
						</label>
					</div>

					<button type="submit" class="btn mt-2 w-full btn-primary" disabled={isLoading}>
						{#if isLoading}
							<span class="loading loading-sm loading-spinner"></span>
							Registering...
						{:else}
							Register
						{/if}
					</button>
				</form>
			{/if}

			<div class="divider my-1 text-xs text-base-content/50">OR</div>

			<p class="text-center text-sm text-base-content/80">
				Already have an account?
				<a href={resolve('/login')} class="link font-medium link-primary">Login</a>
			</p>
		</div>
	</div>
</div>
