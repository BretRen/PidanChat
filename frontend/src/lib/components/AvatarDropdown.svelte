<script lang="ts">
	import { getAvatarColorClass, getFirstLetter } from '#lib/avatar.ts';

	export interface MenuItem {
		id: string;
		label: string;
		href?: string;
		danger?: boolean;
		disabled?: boolean;
		dividerBefore?: boolean;
		onclick?: () => void;
	}

	interface Props {
		id: string;
		name: string;
		subtitle?: string;
		avatarUrl?: string | null;
		items?: MenuItem[];
		align?: 'start' | 'end';
		sizeClass?: string;
		onLogout?: () => void;
	}

	let {
		id,
		name,
		subtitle,
		avatarUrl = null,
		items = [],
		align = 'end',
		sizeClass = 'w-10',
		onLogout
	}: Props = $props();

	let detailsEl = $state<HTMLDetailsElement | null>(null);
	let imgFailed = $state(false);

	let initial = $derived(getFirstLetter(name));
	let colorClass = $derived(getAvatarColorClass(id));
	let showImage = $derived(Boolean(avatarUrl) && !imgFailed);

	$effect(() => {
		avatarUrl;
		imgFailed = false;
	});

	function closeMenu() {
		if (detailsEl) detailsEl.open = false;
	}

	function handleWindowClick(e: MouseEvent) {
		if (!detailsEl?.open) return;
		const target = e.target as Node | null;
		if (target && !detailsEl.contains(target)) {
			closeMenu();
		}
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Escape' && detailsEl?.open) {
			closeMenu();
		}
	}

	function handleItemClick(item: MenuItem) {
		if (item.disabled) return;
		closeMenu();
		item.onclick?.();
	}

	function handleLogout() {
		closeMenu();
		onLogout?.();
	}
</script>

<svelte:window onclick={handleWindowClick} onkeydown={handleKeydown} />

<details bind:this={detailsEl} class="dropdown {align === 'end' ? 'dropdown-end' : ''}">
	<summary
		class="btn btn-circle cursor-pointer list-none border-0 bg-transparent p-0 shadow-none hover:bg-base-200/60"
		aria-label="User menu"
	>
		<div class="avatar {showImage ? '' : 'avatar-placeholder'}">
			<div class="{sizeClass} rounded-full {showImage ? '' : colorClass} ring-1 ring-base-300/60">
				{#if showImage}
					<img
						src={avatarUrl}
						alt={name}
						onerror={() => {
							imgFailed = true;
						}}
					/>
				{:else}
					<span class="text-sm font-semibold select-none">{initial}</span>
				{/if}
			</div>
		</div>
	</summary>

	<ul
		class="dropdown-content menu z-50 mt-2 w-60 rounded-box border border-base-300 bg-base-100 p-2 shadow-lg"
	>
		<li class="menu-title px-3 py-2">
			<div class="flex flex-col gap-0.5 text-left">
				<span class="truncate text-sm font-semibold text-base-content">{name}</span>
				{#if subtitle}
					<span class="truncate text-xs font-normal text-base-content/60">{subtitle}</span>
				{/if}
			</div>
		</li>

		{#each items as item (item.id)}
			{#if item.dividerBefore}
				<li class="my-1 border-t border-base-200"></li>
			{/if}
			<li>
				{#if item.href && !item.disabled}
					<a href={item.href} onclick={closeMenu} class={item.danger ? 'text-error' : ''}>
						{item.label}
					</a>
				{:else}
					<button
						type="button"
						disabled={item.disabled}
						onclick={() => handleItemClick(item)}
						class={item.danger ? 'text-error' : ''}
					>
						{item.label}
					</button>
				{/if}
			</li>
		{/each}

		{#if onLogout}
			<li class="my-1 border-t border-base-200"></li>
			<li>
				<button type="button" class="text-error" onclick={handleLogout}>Sign out</button>
			</li>
		{/if}
	</ul>
</details>
