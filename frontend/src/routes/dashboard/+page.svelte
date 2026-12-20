<script lang="ts">
	import ResendVerificationEmailAlert from '#lib/components/ResendVerificationEmailAlert.svelte';
	import type { PageProps } from './$types';

	let { data }: PageProps = $props();

	let isVerified = $derived(data.user?.unverifiedEmail === null);
	$effect(() => {
		if (!data.user || !data.token) {
			window.location.href = '/login';
			return;
		}
	});
</script>

<div class="mx-auto w-full max-w-6xl p-4 sm:p-6">
	<div class="mb-6 flex items-center justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-base-content">Dashboard</h1>
			<p class="mt-1 text-sm text-base-content/70">View your workspaces</p>
		</div>

		<button class="btn btn-primary" disabled={!isVerified}> Create Workspace </button>
	</div>
	<ResendVerificationEmailAlert user={data.user} token={data.token!} />

	<div class="min-h-40 overflow-x-auto rounded-2xl bg-base-200 shadow-sm"></div>
</div>
