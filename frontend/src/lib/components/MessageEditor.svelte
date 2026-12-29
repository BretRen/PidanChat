<script lang="ts">
	import { untrack } from 'svelte';
	import { handleMessageKey } from './messageKeys';
	let {
		original,
		saving,
		onSave,
		onCancel
	}: {
		original: string;
		saving: boolean;
		onSave: (content: string) => void;
		onCancel: () => void;
	} = $props();
	let draft = $state(untrack(() => original));
	const content = $derived(draft.trim());
	const canSave = $derived(!saving && !!content && content !== original);
	function save() {
		if (canSave) onSave(content);
	}
	function focusEditor(node: HTMLTextAreaElement) {
		node.focus();
		node.setSelectionRange(node.value.length, node.value.length);
	}
</script>

<div class="mt-2 flex flex-col gap-2">
	<textarea
		class="textarea-bordered textarea min-h-20 w-full resize-y textarea-sm"
		bind:value={draft}
		use:focusEditor
		maxlength="4000"
		disabled={saving}
		onkeydown={(event) => handleMessageKey(event, save, onCancel)}
		placeholder="Edit message..."
		aria-label="Edit message"></textarea>

	<div class="flex flex-wrap items-center justify-end gap-2">
		<span class="mr-auto hidden text-xs text-base-content/60 sm:inline">
			Esc to cancel · Enter to save · Shift + Enter for a new line
		</span>
		<button type="button" class="btn btn-ghost btn-sm" disabled={saving} onclick={onCancel}>
			Cancel
		</button>

		<button type="button" class="btn btn-primary btn-sm" disabled={!canSave} onclick={save}>
			{#if saving}<span class="loading loading-xs loading-spinner"></span>{/if}Save Changes
		</button>
	</div>
</div>
