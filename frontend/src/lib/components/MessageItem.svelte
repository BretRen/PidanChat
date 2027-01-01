<script lang="ts">
	import Avatar from './Avatar.svelte';
	import MessageEditor from './MessageEditor.svelte';
	import MessageMenu from './MessageMenu.svelte';
	import type { Message } from '#lib/type.ts';
	let {
		message,
		canEdit,
		canDelete,
		editing,
		saving,
		onEdit,
		onUnread,
		onDelete,
		onSave,
		onCancel
	}: {
		message: Message;
		canEdit: boolean;
		canDelete: boolean;
		editing: boolean;
		saving: boolean;
		onEdit: () => void;
		onUnread?: () => void;
		onDelete: () => void;
		onSave: (content: string) => void;
		onCancel: () => void;
	} = $props();
</script>

<article
	class="message-row -mx-2 flex shrink-0 items-start gap-3 rounded-lg px-2 py-2.5 hover:bg-base-300/40 has-[:popover-open]:bg-base-300/40"
>
	<Avatar
		id={message.sender.id}
		name={message.sender.nickname}
		initials={message.sender.initials[0]}
		round="rounded-xl"
	/>

	<div class="min-w-0 flex-1">
		<div class="flex flex-wrap items-baseline gap-x-2">
			<strong class="text-sm wrap-anywhere">
				{message.sender.nickname}
			</strong>
			<time
				class="text-xs text-base-content/60"
				datetime={message.createdAt}
				title={new Date(message.createdAt).toLocaleString()}
			>
				{new Date(message.createdAt).toLocaleTimeString([], {
					hour: '2-digit',
					minute: '2-digit'
				})}
			</time>
		</div>

		{#if message.deletedAt}
			<p class="mt-1 text-sm text-base-content/60 italic">{message.content}</p>
		{:else if editing && canEdit}
			<MessageEditor original={message.content} {saving} {onSave} {onCancel} />
		{:else}
			<p class="mt-1 leading-relaxed wrap-anywhere whitespace-pre-wrap">
				{message.content}
				{#if message.editedAt}
					<time
						class="text-xs text-base-content/60"
						datetime={message.editedAt}
						title={new Date(message.editedAt).toLocaleString()}
					>
						(edited)
					</time>
				{/if}
			</p>
		{/if}
	</div>

	{#if !message.deletedAt}
		<MessageMenu
			{message}
			{canEdit}
			{canDelete}
			{editing}
			{saving}
			{onEdit}
			{onDelete}
			{onUnread}
		/>
	{/if}
</article>
