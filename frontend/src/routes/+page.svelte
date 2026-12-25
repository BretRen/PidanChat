<script lang="ts">
	import { resolve } from '$app/paths';
	import type { PageProps } from './$types';
	let { data }: PageProps = $props();
</script>

<svelte:head><title>PidanChat · Team chat</title></svelte:head>
<section class="hero flex-1 bg-base-200 px-6 py-20">
	<div class="hero-content flex-col text-center">
		<div class="badge gap-2 badge-outline">
			<span class="status status-success"></span>Self-hosted team chat
		</div>
		<h1 class="text-5xl font-black tracking-tight sm:text-7xl">PidanChat</h1>
		<p class="max-w-md leading-relaxed text-base-content/75">
			Bring your team together in shared channels. Invite people by email and choose what each role
			can do.
		</p>
		<a class="btn mt-3 btn-primary" href={data.user ? resolve('/dashboard') : resolve('/register')}>
			{data.user ? 'Open workspaces' : 'Create an account'}
		</a>
	</div>
</section>
