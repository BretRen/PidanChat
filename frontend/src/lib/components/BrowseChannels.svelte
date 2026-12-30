<script lang="ts">
	import { Check, Hash, Lock, Search } from '@lucide/svelte';
	import type { ChatChannel } from '#lib/type.ts';
	import FormModal from './FormModal.svelte';

	let {
		open,
		channels,
		pendingId,
		errorMessage,
		onClose,
		onSelect,
		onDelete,
		onJoin
	}: {
		open: boolean;
		channels: ChatChannel[];
		pendingId: string;
		errorMessage: string;
		onClose: () => void;
		onSelect: (id: string) => void;
		onDelete?: (channel: ChatChannel) => void;
		onJoin: (id: string) => Promise<void>;
	} = $props();
	let query = $state('');
	const term = $derived(query.trim().toLowerCase());
	const results = $derived(
		channels.filter(
			(c) => c.name.toLowerCase().includes(term) || c.description?.toLowerCase().includes(term)
		)
	);
</script>

<FormModal
	{open}
	title="Browse Channels"
	cancelText="Close"
	submitting={!!pendingId}
	{errorMessage}
	onClose={() => {
		query = '';
		onClose();
	}}
	boxClass="h-[80dvh] max-h-125 w-[calc(100%-1.5rem)] max-w-2xl"
>
	<label class="input-bordered input w-full shrink-0">
		<Search size={16} class="opacity-60" />
		<input
			type="search"
			aria-label="Search channels"
			placeholder="Search names and descriptions"
			bind:value={query}
		/>
	</label>
	<ul class="min-h-0 flex-1 divide-y divide-base-300 overflow-y-auto">
		{#each results as channel (channel.id)}
			{@const Icon = channel.isPrivate ? Lock : Hash}
			<li class="flex items-center gap-3 py-2 pr-1">
				{#if channel.isPrivate && !channel.joined}
					<Lock size={17} class="ml-2 shrink-0 opacity-60" />
					<div class="min-w-0 flex-1">
						<div class="truncate font-semibold">{channel.name}</div>
						<p class="text-xs text-base-content/65">Private · Not a member</p>
					</div>
					{#if onDelete}<button
							type="button"
							class="btn btn-ghost btn-error btn-sm"
							disabled={!!pendingId}
							aria-label={'Delete private channel ' + channel.name}
							onclick={() => onDelete?.(channel)}
						>
							Delete
						</button>{/if}
				{:else}
					<button
						type="button"
						class="flex min-w-0 flex-1 items-start gap-3 rounded-lg p-2 text-left hover:bg-base-200"
						disabled={!!pendingId}
						onclick={() => {
							query = '';
							onSelect(channel.id);
						}}
						aria-label={(channel.joined ? 'Open' : 'Preview') + ' #' + channel.name}
					>
						<Icon size={17} class="mt-1 shrink-0 opacity-60" />
						<span class="min-w-0">
							<span class="block truncate font-semibold">
								{channel.name}
							</span>{#if channel.myRole === 'manager'}<span class="text-xs text-primary">
									Channel manager
								</span>{/if}
							{#if channel.description}<span
									class="line-clamp-2 text-sm wrap-anywhere text-base-content/65"
								>
									{channel.description}
								</span>{/if}
						</span>
					</button>
					{#if channel.joined}
						<span class="flex items-center gap-1 text-xs font-medium text-base-content/65">
							<Check size={14} />Joined
						</span>
					{:else}
						<button
							type="button"
							class="btn btn-soft btn-primary btn-sm"
							aria-label={'Join #' + channel.name}
							disabled={!!pendingId}
							onclick={() => onJoin(channel.id)}
						>
							{#if pendingId === channel.id}<span class="loading loading-xs loading-spinner"
								></span>{/if}Join
						</button>
					{/if}
				{/if}
			</li>
		{:else}
			<li class="py-10 text-center text-sm text-base-content/65">
				{term ? 'No matching channels.' : 'No channels available.'}
			</li>
		{/each}
	</ul>
</FormModal>
