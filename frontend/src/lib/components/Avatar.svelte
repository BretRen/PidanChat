<script lang="ts">
	import { getAvatarColorClass, getFirstLetter } from '#lib/avatar.ts';

	interface Props {
		id: string;
		name: string;
		initials?: string;
		avatarUrl?: string | null;
		sizeClass?: string;
		round?: string;
	}

	let {
		id,
		name,
		initials,
		avatarUrl,
		sizeClass = 'w-10',
		round = 'rounded-full'
	}: Props = $props();
	let failedUrl = $state<string | null>(null);
	let showImage = $derived(avatarUrl && avatarUrl !== failedUrl);
</script>

<div class="avatar shrink-0 {showImage ? '' : 'avatar-placeholder'}">
	<div
		class="{sizeClass} {round} {showImage ? '' : getAvatarColorClass(id)} ring-1 ring-base-300/60"
	>
		{#if avatarUrl && showImage}
			<img src={avatarUrl} alt={name} onerror={() => (failedUrl = avatarUrl)} />
		{:else}
			<span class="text-sm font-semibold select-none">{initials || getFirstLetter(name)}</span>
		{/if}
	</div>
</div>
