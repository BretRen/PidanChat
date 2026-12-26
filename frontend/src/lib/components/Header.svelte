<script lang="ts">
	import { goto, invalidate } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { MenuItem, UserData } from '#lib/type.ts';
	import AvatarDropdown from '#lib/components/AvatarDropdown.svelte';
	import { pb } from '#lib/pb.ts';

	let { data }: { data: UserData } = $props();

	const menuItems: MenuItem[] = [
		{ id: 'profile', label: 'Profile', onclick: () => goto(resolve('/profile')) },
		{
			id: 'copy-id',
			label: 'Copy User ID',
			dividerBefore: true,
			onclick: () => navigator.clipboard?.writeText(data.user?.id ?? 'unknown')
		}
	];

	async function logout() {
		pb.authStore.clear();
		await invalidate('app:profile');
	}
</script>

<header class="navbar bg-base-100 shadow-sm">
	<div class="flex-1">
		<a class="btn btn-ghost text-xl" href={resolve('/')}>PidanChat</a>
	</div>

	<!-- Replace these static links with auth-aware navigation once auth state exists. -->
	<nav class="flex-none" aria-label="Account">
		<ul class="menu menu-horizontal flex-row items-center gap-2 px-1">
			{#if data.user || data.token}
				<li><a class="btn btn-ghost" href={resolve('/dashboard')}>Dashboard</a></li>
				<AvatarDropdown
					id={data.user?.id ?? 'unknown'}
					name={data.user?.name ?? 'unknown'}
					subtitle={data.user?.email}
					items={menuItems}
					onLogout={logout}
				/>
			{:else}
				<li><a class="btn btn-ghost" href={resolve('/login')}>Login</a></li>
				<li><a class="btn btn-primary" href={resolve('/register')}>Register</a></li>
			{/if}
		</ul>
	</nav>
</header>
