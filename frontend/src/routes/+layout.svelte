<script lang="ts">
	import Footer from '#lib/components/Footer.svelte';
	import Header from '#lib/components/Header.svelte';
	import ToastHost from '#lib/components/ToastHost.svelte';
	import type { UserData } from './+layout.js';

	import './layout.css';

	let { data, children }: { data: UserData; children: any } = $props();
</script>

<svelte:head>
	<title>ChatRoom</title>
	<meta
		name="description"
		content="ChatRoom is a real-time workspace chat app with channels and optional topics."
	/>
</svelte:head>

<div class="flex min-h-screen min-w-full flex-col">
	<Header {data} />

	<main class="flex flex-1 flex-col">
		{@render children()}
	</main>

	<Footer />
</div>

<ToastHost />
