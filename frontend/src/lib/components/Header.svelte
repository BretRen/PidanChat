<script lang="ts">
	import { resolve } from '$app/paths';
	import type { UserData } from '../../routes/+layout';

	let { data }: { data: UserData } = $props();
</script>

<header class="navbar bg-base-100 shadow-sm">
	<div class="flex-1">
		<a class="btn btn-ghost text-xl" href={resolve('/')}>ChatRoom</a>
	</div>

	<!-- Replace these static links with auth-aware navigation once auth state exists. -->
	<nav class="flex-none" aria-label="Account">
		<ul class="menu menu-horizontal flex-row items-center gap-2 px-1">
			{#if data.user || data.token}
				<li><a class="btn btn-ghost" href={resolve('/dashboard')}>Dashboard</a></li>
			{:else}
				<li><a class="btn btn-ghost" href={resolve('/login')}>Login</a></li>
				<li><a class="btn btn-primary" href={resolve('/register')}>Register</a></li>
			{/if}
		</ul>
	</nav>
</header>
