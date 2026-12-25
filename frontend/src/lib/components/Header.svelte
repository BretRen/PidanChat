<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import type { MenuItem, UserData } from '#lib/type.ts';
	import AvatarDropdown from '#lib/components/AvatarDropdown.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { pb } from '#lib/pb.ts';
	import { toast } from '#lib/toast.svelte.ts';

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
		const res = await fetch('/api/v1/account/logout', {
			method: 'POST',
			headers: {
				Accept: 'application/json',
				Authorization: `Bearer ${data.token}`
			}
		});

		if (res.ok || res.status === 401) {
			pb.authStore.clear();
			await goto(resolve('/login'), { replaceState: true, invalidateAll: true });
			return;
		}

		toast.error(await apiErrorMessage(res));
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
					name={data.user?.nickname ?? 'unknown'}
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
