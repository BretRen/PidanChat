<script lang="ts">
	import SendHorizontal from '@lucide/svelte/icons/send-horizontal';
	import type { ChatChannel } from '#lib/type.ts';
	import { handleMessageKey } from './messageKeys';
	let {
		activeChannel,
		onSend,
		sending,
		error,
		membershipError,
		pendingId,
		onJoin
	}: {
		activeChannel?: ChatChannel;
		onSend?: (event: SubmitEvent & { currentTarget: HTMLFormElement }) => void;
		sending?: boolean;
		error?: string;

		membershipError: string;
		pendingId: string;
		onJoin: (id: string) => Promise<void>;
	} = $props();
	let canSend = $derived(!!activeChannel?.joined && !!onSend && !sending);

	let placeholder = $derived(
		!activeChannel
			? 'Select a channel'
			: !onSend
				? 'You do not have permission to send messages in this channel.'
				: sending
					? 'Sending...'
					: `Message #${activeChannel.name}`
	);
</script>

<div class="shrink-0 px-4 pb-4 md:px-6 md:pb-6">
	{#if error}<p role="alert" class="mb-2 text-sm whitespace-pre-line text-error">
			{error}
		</p>{/if}
	{#if activeChannel && !activeChannel.joined}
		{#if membershipError}<p role="alert" class="mb-2 text-sm text-error">
				{membershipError}
			</p>{/if}
		<div
			class="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-base-300 bg-base-100 p-4"
		>
			<p class="min-w-0 text-sm wrap-anywhere">
				You're previewing <strong>#{activeChannel.name}</strong>
			</p>
			<button
				class="btn btn-primary btn-sm"
				disabled={!!pendingId}
				onclick={() => activeChannel && onJoin(activeChannel.id)}
			>
				{#if pendingId === activeChannel.id}<span class="loading loading-xs loading-spinner"
					></span>{/if}Join Channel
			</button>
		</div>
	{:else if activeChannel}
		{#key activeChannel.id}
			<form
				class="flex items-end gap-2 rounded-2xl border border-base-300 bg-base-100 p-2 shadow-sm focus-within:border-primary"
				onsubmit={(event) => {
					event.preventDefault();
					onSend?.(event);
				}}
			>
				<textarea
					name="content"
					aria-label="Message"
					onkeydown={(event) => {
						const form = event.currentTarget.form;
						handleMessageKey(event, () => form?.requestSubmit());
					}}
					rows="2"
					required
					maxlength="4000"
					disabled={!canSend}
					{placeholder}
					class="min-w-0 flex-1 resize-none bg-transparent px-2 py-1.5 text-base outline-none"
				></textarea>
				<button
					type="submit"
					class="btn rounded-xl btn-primary"
					aria-label="Send message"
					disabled={!canSend}
				>
					{#if sending}<span class="loading loading-sm loading-spinner"
						></span>{:else}<SendHorizontal size={17} />{/if}
					<span class="hidden sm:inline">Send</span>
				</button>
			</form>
		{/key}
	{/if}
</div>
