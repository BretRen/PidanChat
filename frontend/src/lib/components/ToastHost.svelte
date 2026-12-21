<script lang="ts">
	import type { ToastVariant } from '#lib/type.ts';
	import { toast } from '#lib/toast.svelte.ts';

	const variantClass: Record<ToastVariant, string> = {
		info: 'alert-info',
		success: 'alert-success',
		warning: 'alert-warning',
		error: 'alert-error'
	};
</script>

{#if toast.items.length > 0}
	<div
		class="toast toast-center toast-top z-50 gap-2 sm:max-w-sm"
		aria-live="polite"
		aria-relevant="additions removals"
	>
		{#each toast.items as item (item.id)}
			<div
				role="status"
				class="alert flex w-full flex-row items-center justify-between gap-3 alert-soft shadow-md {variantClass[
					item.variant
				]}"
			>
				<span class="wrap-break-words min-w-0 flex-1 text-sm">{item.message}</span>
				<button
					type="button"
					class="btn shrink-0 btn-ghost btn-xs"
					aria-label="Close notification"
					onclick={() => toast.dismiss(item.id)}
				>
					✕
				</button>
			</div>
		{/each}
	</div>
{/if}
