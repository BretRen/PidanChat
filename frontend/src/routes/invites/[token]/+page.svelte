<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { toast } from '#lib/toast.svelte.ts';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();
	let error = $state('');

	$effect(() => {
		const token = page.params.token ?? '';
		const credential = data.token;
		const controller = new AbortController();
		void accept(token, credential, controller.signal);
		return () => controller.abort();
	});

	async function accept(token: string, credential: string | undefined, signal: AbortSignal) {
		error = '';
		if (!/^[A-Za-z0-9_-]{32}$/.test(token)) {
			error = 'This invitation link is invalid.';
			return;
		}
		const returnTo = encodeURIComponent('/invites/' + token);
		if (!credential) {
			await goto(resolve(`/login?returnTo=${returnTo}`), { replaceState: true });
			return;
		}

		try {
			const res = await fetch(`/api/v1/invitations/${token}/accept`, {
				method: 'POST',
				signal,
				headers: { Accept: 'application/json', Authorization: `Bearer ${credential}` }
			});
			if (signal.aborted) return;
			if (res.status === 401) {
				await goto(resolve(`/login?returnTo=${returnTo}`), {
					replaceState: true,
					invalidateAll: true
				});
				return;
			}
			if (!res.ok) {
				const reason = await apiErrorMessage(res);
				if (signal.aborted) return;
				if (res.status === 400)
					error =
						'This invitation has expired, was already used, or belongs to a different email address.';
				else if (res.status === 403)
					error = 'Verify your email address, then reopen this invitation.';
				else error = reason;
				return;
			}
			const id = res.headers.get('X-Workspace-Id');
			toast.success('You joined the workspace.');
			if (id) await goto(resolve('/workspaces/[id]', { id }), { replaceState: true });
			else await goto(resolve('/dashboard'), { replaceState: true });
		} catch {
			if (!signal.aborted)
				error = 'Unable to confirm membership. Check your dashboard before trying again.';
		}
	}
</script>

<svelte:head>
	<title>Workspace invitation · PidanChat</title>
	<meta name="referrer" content="no-referrer" />
</svelte:head>

<section class="grid flex-1 place-items-center bg-base-200 p-4">
	<div class="card w-full max-w-md bg-base-100 shadow-md">
		<div class="card-body gap-4">
			<h1 class="text-xl font-bold">Workspace invitation</h1>
			{#if error}
				<p role="alert" class="alert alert-soft whitespace-pre-line alert-error">{error}</p>
				{#if data.user}<p class="text-sm wrap-anywhere">Signed in as {data.user.email}</p>{/if}
				<a class="btn btn-primary" href={resolve('/dashboard')}>Go to Dashboard</a>
			{:else}
				<p role="status" class="flex items-center gap-2">
					<span class="loading loading-sm loading-spinner"></span>Joining workspace…
				</p>
			{/if}
		</div>
	</div>
</section>
