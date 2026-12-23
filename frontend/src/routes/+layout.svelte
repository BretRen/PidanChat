<script lang="ts">
	import Footer from '#lib/components/Footer.svelte';
	import Header from '#lib/components/Header.svelte';
	import ToastHost from '#lib/components/ToastHost.svelte';
	import { page } from '$app/state';
	import type { LayoutProps } from './$types';

	import './layout.css';

	let { data, children }: LayoutProps = $props();

	let isWorkspace = $derived(page.url.pathname.startsWith('/workspaces/'));
</script>

<svelte:head>
	<title>PidanChat</title>
	<meta
		name="description"
		content="PidanChat is a real-time workspace chat app with channels and optional topics."
	/>
</svelte:head>

<div class="flex min-h-dvh flex-col">
	{#if !isWorkspace}
		<Header {data} />
	{/if}

	<main class="flex min-h-0 flex-1 flex-col">
		{@render children()}
	</main>

	{#if !isWorkspace}
		<Footer />
	{/if}
</div>

<ToastHost />
