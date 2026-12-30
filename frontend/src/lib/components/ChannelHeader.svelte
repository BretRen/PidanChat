<script lang="ts">
	import { Hash, Lock, Settings, UserPlus } from '@lucide/svelte';
	import type { ChatChannel } from '#lib/type.ts';
	let {
		activeChannel,
		changing,
		onInvite,
		onSettings
	}: {
		activeChannel?: ChatChannel;
		changing: boolean;
		onInvite?: () => void;
		onSettings: () => void;
	} = $props();
</script>

<header
	class="flex min-h-15 shrink-0 items-center gap-3 border-b border-base-300 bg-base-100 px-4 md:h-18 md:px-6"
>
	{#if activeChannel?.isPrivate}<Lock size={19} class="shrink-0 text-base-content/55" /><span
			class="sr-only"
		>
			Private channel
		</span>{:else}<Hash size={21} class="shrink-0 text-base-content/55" />{/if}
	<div class="min-w-0 flex-1">
		<h2 class="truncate font-bold">{activeChannel?.name ?? 'Select a channel'}</h2>
		{#if activeChannel?.description}
			<p class="truncate text-sm text-base-content/65">{activeChannel.description}</p>
		{/if}
	</div>

	{#if onInvite}
		<button type="button" class="btn btn-sm" onclick={onInvite}>
			<UserPlus size={16} /> Invite<span class="hidden sm:inline"> to workspace</span>
		</button>
	{/if}
	{#if activeChannel}
		<button
			disabled={changing}
			type="button"
			class="btn btn-sm"
			aria-label="Channel settings"
			title="Channel settings"
			onclick={onSettings}
		>
			<Settings size={16} />
		</button>
	{/if}
</header>
