<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		open?: boolean;
		title: string;
		submitText?: string;
		destructive?: boolean;
		cancelText?: string;
		submitting?: boolean;
		errorMessage?: string;
		closeOnBackdrop?: boolean;
		onSubmit?: (event: SubmitEvent) => void | Promise<void>;
		onClose?: () => void;
		children: Snippet;
	}

	let {
		open = $bindable(false),
		title,
		submitText = 'Save',
		destructive = false,
		cancelText = 'Cancel',
		submitting = false,
		errorMessage = '',
		closeOnBackdrop = true,
		onSubmit,
		onClose,
		children
	}: Props = $props();

	let dialogEl = $state<HTMLDialogElement | null>(null);

	$effect(() => {
		if (!dialogEl) return;
		if (open && !dialogEl.open) {
			dialogEl.showModal();
		} else if (!open && dialogEl.open) {
			dialogEl.close();
		}
	});

	function handleCancel(e: Event) {
		if (submitting) {
			e.preventDefault();
			return;
		}
		open = false;
		onClose?.();
	}

	function handleBackdropClick(e: MouseEvent) {
		if (!closeOnBackdrop || submitting) return;
		if (e.target === dialogEl) {
			open = false;
			onClose?.();
		}
	}

	function handleCloseButton() {
		if (submitting) return;
		open = false;
		onClose?.();
	}
</script>

<dialog
	bind:this={dialogEl}
	class="modal"
	oncancel={handleCancel}
	onclick={handleBackdropClick}
	onclose={() => {
		if (open) {
			open = false;
			onClose?.();
		}
	}}
>
	<div class="modal-box w-full max-w-md text-left">
		<div class="mb-4 flex items-center justify-between gap-2">
			<h3 class="text-lg font-bold">{title}</h3>
			<form method="dialog">
				<button
					type="submit"
					class="btn btn-circle btn-ghost btn-sm"
					aria-label="Close"
					disabled={submitting}
					onclick={handleCloseButton}
				>
					✕
				</button>
			</form>
		</div>

		{#if errorMessage}
			<div role="alert" class="mb-4 alert alert-soft text-sm alert-error">
				<span>{errorMessage}</span>
			</div>
		{/if}

		<form
			class="flex flex-col gap-4"
			onsubmit={async (e) => {
				e.preventDefault();
				await onSubmit?.(e);
			}}
		>
			{@render children()}

			<div class="modal-action mt-2">
				<button
					type="button"
					class="btn btn-ghost"
					disabled={submitting}
					onclick={handleCloseButton}
				>
					{cancelText}
				</button>
				<button
					type="submit"
					class="btn"
					class:btn-error={destructive}
					class:btn-primary={!destructive}
					disabled={submitting}
				>
					{#if submitting}
						<span class="loading loading-sm"></span>
					{/if}
					{submitText}
				</button>
			</div>
		</form>
	</div>

	{#if closeOnBackdrop}
		<form method="dialog" class="modal-backdrop">
			<button type="submit" disabled={submitting}>close</button>
		</form>
	{/if}
</dialog>
