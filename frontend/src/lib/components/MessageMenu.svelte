<script lang="ts">
	import { Ellipsis, Copy, Pencil, Trash, Mail } from '@lucide/svelte';
	import type { Message } from '#lib/type.ts';
	let {
		message,
		canEdit,
		canDelete,
		editing,
		saving,
		onEdit,
		onUnread,
		onDelete
	}: {
		message: Message;
		canEdit: boolean;
		canDelete: boolean;
		editing: boolean;
		saving: boolean;
		onEdit: () => void;
		onUnread?: () => void;
		onDelete: () => void;
	} = $props();
	const menuId = $derived(`message-actions-${message.id}`);
</script>

<button
	type="button"
	class="message-trigger btn btn-square shrink-0 btn-ghost text-base-content/65 btn-sm hover:bg-base-100 hover:text-base-content"
	style:anchor-name={`--${menuId}`}
	aria-label={`Message actions for ${message.sender.nickname}`}
	popovertarget={menuId}
>
	<Ellipsis size={18} />
</button>
<div
	id={menuId}
	style:position-anchor={`--${menuId}`}
	popover="auto"
	class="message-actions w-48 rounded-xl border border-base-300 bg-base-100 p-1.5 text-sm font-medium text-base-content shadow-xl"
>
	<button
		type="button"
		popovertarget={menuId}
		popovertargetaction="hide"
		onclick={() => navigator.clipboard.writeText(message.content)}
	>
		<Copy size={16} /> Copy message
	</button>
	{#if onUnread}
		<button type="button" popovertarget={menuId} popovertargetaction="hide" onclick={onUnread}>
			<Mail size={16} /> Mark as unread
		</button>
	{/if}
	{#if canEdit}
		<button
			disabled={saving || editing}
			type="button"
			popovertarget={menuId}
			popovertargetaction="hide"
			onclick={onEdit}
		>
			<Pencil size={16} /> Edit message
		</button>
	{/if}

	{#if canDelete}
		<hr class="mx-2 my-1 border-base-300" />
		<button
			type="button"
			popovertarget={menuId}
			popovertargetaction="hide"
			disabled={saving}
			onclick={onDelete}
			class="text-error"
		>
			<Trash size={16} /> Delete message
		</button>
	{/if}
</div>

<style>
	@media (hover: hover) and (pointer: fine) {
		:global(.message-row:not(:hover, :focus-within, :has(:popover-open))) .message-trigger {
			opacity: 0;
		}
	}
	:global(.message-row:has(:popover-open)) .message-trigger {
		background: var(--color-base-100);
		color: var(--color-primary);
	}
	.message-actions {
		max-width: calc(100vw - 1rem);
		max-height: calc(100dvh - 1rem);
		overflow-y: auto;
	}
	@supports (top: anchor(bottom)) and (position-try-fallbacks: flip-block) {
		.message-actions {
			position: fixed;
			inset: auto;
			top: anchor(bottom);
			right: anchor(right);
			margin: 0.25rem 0;
			position-try-fallbacks: flip-block;
			position-visibility: anchors-visible;
		}
	}
	.message-actions button {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		width: 100%;
		min-height: 2.5rem;
		padding: 0.5rem 0.75rem;
		border-radius: 0.5rem;
		cursor: pointer;
	}
	.message-actions button:is(:hover, :focus-visible) {
		background: var(--color-base-200);
	}
	.message-actions button.text-error:is(:hover, :focus-visible) {
		background: color-mix(in srgb, var(--color-error) 10%, transparent);
	}
</style>
