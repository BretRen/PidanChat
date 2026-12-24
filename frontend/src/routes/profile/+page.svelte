<script lang="ts">
	import type { ApiResponse, User, UserData } from '#lib/type.ts';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import Avatar from '#lib/components/Avatar.svelte';
	import FormModal from '#lib/components/FormModal.svelte';
	import ResendVerificationEmailAlert from '#lib/components/ResendVerificationEmailAlert.svelte';
	import { toast } from '#lib/toast.svelte.ts';
	import NewPasswordField from '#lib/components/NewPasswordField.svelte';
	import { page } from '$app/state';

	let isLoading = $state(true);
	let errorMessage = $state('');

	let editModalOpen = $state(false);
	let editNickname = $state('');
	let editEmail = $state('');
	let editSubmitting = $state(false);
	let editErrorMessage = $state('');

	let { data }: { data: UserData } = $props();

	// There are only two hard things in Computer Science: cache invalidation and naming things.
	// -- Phil Karlton
	let isPageEdit = $derived(page.url.searchParams.get('edit'));

	async function handleUpdateProfile(event: SubmitEvent) {
		event.preventDefault();
		try {
			editSubmitting = true;
			const res = await fetch('/api/v1/account/profile', {
				method: 'PUT',
				headers: {
					Accept: 'application/json',
					'Content-Type': 'application/json',
					Authorization: `Bearer ${data.token}`
				},
				body: JSON.stringify({
					nickname: editNickname,
					email: editEmail
				})
			});
			if (!res.ok) {
				editErrorMessage = await apiErrorMessage(res);
				return;
			}

			await invalidate('app:profile');
			await loadProfile();
			editErrorMessage = '';
			editModalOpen = false;
		} catch {
			editErrorMessage = 'Unable to update profile. Please try again.';
		} finally {
			editSubmitting = false;
		}
	}
	let user = $state<User>();

	let emailStatus = $derived<'verified' | 'unactivated' | 'pending-change' | undefined>(
		!user
			? undefined
			: user.unverifiedEmail === null
				? 'verified'
				: user.unverifiedEmail === user.email
					? 'unactivated'
					: 'pending-change'
	);

	$effect(() => {
		if (!data.user) {
			goto(resolve('/login'));
			return;
		}

		void loadProfile();

		// I use == not === because I'm not sure if it counts string or number
		if (isPageEdit == '1') editModalOpen = true;
	});

	async function loadProfile() {
		try {
			const res = await fetch('/api/v1/account/profile', {
				headers: {
					Accept: 'application/json',
					'Content-Type': 'application/json',
					Authorization: `Bearer ${data.token}`
				}
			});

			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}
			const payload: ApiResponse<User> = await res.json();

			errorMessage = '';

			user = payload.data;
		} catch {
			errorMessage = 'Unable to complete the request. Please try again.';
		} finally {
			isLoading = false;
		}
	}

	let passwordModalOpen = $state(false);
	let newPassword = $state('');
	let currentPassword = $state('');
	let confirmPassword = $state('');
	let passwordSubmitting = $state(false);
	let passwordErrorMessage = $state('');

	let passwordsMatch = $derived(newPassword === confirmPassword);

	async function handleChangePassword(event: SubmitEvent) {
		event.preventDefault();
		if (!passwordsMatch) {
			passwordErrorMessage = 'The two passwords entered do not match.';
			return;
		}
		try {
			passwordSubmitting = true;
			const res = await fetch('/api/v1/account/password', {
				method: 'PUT',
				headers: {
					Accept: 'application/json',
					'Content-Type': 'application/json',
					Authorization: `Bearer ${data.token}`
				},
				body: JSON.stringify({
					currentPassword,
					password: newPassword,
					passwordConfirmation: confirmPassword
				})
			});
			if (!res.ok) {
				passwordErrorMessage = await apiErrorMessage(res);
				return;
			}

			passwordErrorMessage = '';
			passwordModalOpen = false;
			await invalidate('app:profile');
			toast.info('Updated! Please log in again', 7000);
			await goto(resolve('/login'));
		} catch {
			passwordErrorMessage = 'Unable to change password. Please try again.';
		} finally {
			passwordSubmitting = false;
		}
	}
</script>

<svelte:head>
	<title>Profile · PidanChat</title>
</svelte:head>

<div class="flex flex-1 items-center justify-center bg-base-200 p-4">
	<div class="card w-full max-w-md border border-base-300 bg-base-100 shadow-xl lg:max-w-lg">
		<button
			type="button"
			class="btn absolute top-2 right-2 btn-ghost"
			aria-label="Edit"
			onclick={() => {
				editNickname = user?.nickname ?? '';
				editEmail = user?.email ?? '';
				editErrorMessage = '';
				editModalOpen = true;
			}}
			disabled={isLoading}
		>
			Edit
		</button>
		<div class="card-body gap-4">
			<div class="text-center">
				<h1 class="text-2xl font-bold text-base-content">Profile</h1>
			</div>

			{#if isLoading}
				<div class="flex w-full items-center justify-center">
					<span class="loading"></span>
				</div>
			{:else if errorMessage}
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

			{#if (!errorMessage || !isLoading) && user}
				<div class="flex flex-col items-center gap-2 text-center">
					<Avatar
						id={user.id}
						name={user.nickname}
						initials={user.initials[0]}
						sizeClass="size-16 text-xl"
					/>
					<h2 class="text-lg font-semibold text-base-content">{user.nickname || 'Unnamed'}</h2>
					{#if emailStatus === 'unactivated'}
						<span class="badge badge-soft badge-warning">Account not activated</span>
					{:else if emailStatus === 'pending-change'}
						<span class="badge badge-soft badge-info">Email change pending</span>
					{:else}
						<span class="badge badge-soft badge-success">Verified</span>
					{/if}
				</div>

				<div class="divider my-0 text-xs text-base-content/50">Account details</div>

				<dl class="flex flex-col gap-2 text-sm">
					<div class="flex items-center justify-between gap-4">
						<dt class="shrink-0 text-base-content/60">Email</dt>
						<dd class="min-w-0 flex-1 truncate text-right font-medium text-base-content">
							{user.email}
						</dd>
					</div>

					{#if user.unverifiedEmail}
						<div class="flex items-center justify-between gap-4">
							<dt class="shrink-0 text-base-content/60">Pending email</dt>
							<dd class="min-w-0 flex-1 truncate text-right font-medium text-warning">
								{user.unverifiedEmail}
							</dd>
						</div>
					{/if}

					<div class="flex items-center justify-between gap-4">
						<dt class="shrink-0 text-base-content/60">User ID</dt>
						<dd
							class="min-w-0 flex-1 truncate text-right font-mono text-xs leading-6 text-base-content"
						>
							{user.id}
						</dd>
					</div>

					<div class="flex items-center justify-between gap-4">
						<dt class="shrink-0 text-base-content/60">Member since</dt>
						<dd class="shrink-0 text-right font-medium text-base-content">
							{new Date(user.createdAt).toLocaleDateString(undefined, {
								year: 'numeric',
								month: 'long',
								day: 'numeric'
							})}
						</dd>
					</div>

					{#if user.updatedAt}
						<div class="flex items-center justify-between gap-4">
							<dt class="shrink-0 text-base-content/60">Last updated</dt>
							<dd class="shrink-0 text-right font-medium text-base-content">
								{new Date(user.updatedAt).toLocaleDateString(undefined, {
									year: 'numeric',
									month: 'long',
									day: 'numeric'
								})}
							</dd>
						</div>
					{/if}
				</dl>

				{#if emailStatus === 'pending-change' || emailStatus === 'unactivated'}
					<div class="text-center">
						<ResendVerificationEmailAlert onlyButton {user} token={data.token!} />
					</div>
				{/if}
			{/if}
		</div>
	</div>
</div>

<FormModal
	bind:open={editModalOpen}
	title="Edit Profile"
	submitText="Save changes"
	submitting={editSubmitting}
	errorMessage={editErrorMessage}
	onSubmit={handleUpdateProfile}
	onClose={() => {
		editErrorMessage = '';
	}}
>
	<fieldset class="fieldset">
		<legend class="fieldset-legend">Display Name</legend>
		<input
			type="text"
			bind:value={editNickname}
			placeholder="Display Name"
			class="input-bordered input w-full"
			minlength="3"
			maxlength="64"
		/>
	</fieldset>

	<fieldset class="fieldset">
		<legend class="fieldset-legend">Email</legend>
		<input
			type="email"
			bind:value={editEmail}
			placeholder="name@example.com"
			class="input-bordered input w-full"
			required
		/>
		<p class="fieldset-label">Changing this address requires confirming the new one by email.</p>
	</fieldset>
	<button
		class="btn"
		type="button"
		onclick={() => {
			passwordErrorMessage = '';
			editModalOpen = false;
			passwordModalOpen = true;
		}}
	>
		Change password
	</button>
</FormModal>

<FormModal
	closeOnBackdrop={false}
	bind:open={passwordModalOpen}
	title="Change password"
	submitText="Change"
	submitting={passwordSubmitting}
	errorMessage={passwordErrorMessage}
	onSubmit={handleChangePassword}
	onClose={() => {
		passwordErrorMessage = '';
	}}
>
	<fieldset class="fieldset">
		<legend class="fieldset-legend">Current password</legend>
		<input
			type="password"
			bind:value={currentPassword}
			placeholder="Current password"
			class="input-bordered input w-full"
		/>
	</fieldset>

	<NewPasswordField bind:value={newPassword} />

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
		<span>After changing your password, you will be signed out of all your sessions.</span>
	</div>
</FormModal>
