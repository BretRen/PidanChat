<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		open?: boolean;
		title: string;
		submitText?: string;
		destructive?: boolean;
		cancelText?: string;
		submitting?: boolean;
		submitDisabled?: boolean;
		errorMessage?: string;
		closeOnBackdrop?: boolean;
		onSubmit?: (event: SubmitEvent) => void | Promise<void>;
		onClose?: () => void;
		children: Snippet;
		boxClass?: string;
	}

	let {
		open = $bindable(false),
		title,
		submitText = 'Save',
		destructive = false,
		cancelText = 'Cancel',
		submitting = false,
		submitDisabled = false,
		errorMessage = '',
		closeOnBackdrop = true,
		onSubmit,
		onClose,
		boxClass = 'w-full max-w-md',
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
	<div class="modal-box flex flex-col overflow-hidden text-left {boxClass}">
		<div class="mb-4 flex items-center justify-between gap-2">
			<h3 class="text-lg font-bold">{title}</h3>
		</div>

		{#if errorMessage}
			<div role="alert" class="mb-4 alert alert-soft text-sm alert-error">
				<svg
					xmlns="http://www.w3.org/2000/svg"
					class="h-6 w-6 shrink-0 stroke-current"
					fill="none"
					viewBox="0 0 24 24"
				>
					<path
						stroke-linecap="round"
						stroke-linejoin="round"
						stroke-width="2"
						d="M10 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2m7-2a9 9 0 11-18 0 9 9 0 0118 0z"
					/>
				</svg>
				<span class="whitespace-pre-line">{errorMessage}</span>
			</div>
		{/if}

		<form
			class="flex min-h-0 flex-1 flex-col"
			onsubmit={async (e) => {
				e.preventDefault();
				if (submitting || submitDisabled) return;
				await onSubmit?.(e);
			}}
		>
			<div class="flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto overscroll-contain">
				{@render children()}
			</div>

			<div class="modal-action mt-4 shrink-0 border-t border-base-300 pt-4">
				<button
					type="button"
					class="btn btn-ghost"
					disabled={submitting}
					onclick={handleCloseButton}
				>
					{cancelText}
				</button>
				{#if onSubmit}
					<button
						type="submit"
						class="btn"
						class:btn-error={destructive}
						class:btn-primary={!destructive}
						disabled={submitting || submitDisabled}
					>
						{#if submitting}
							<span class="loading loading-sm"></span>
						{/if}
						{submitText}
					</button>
				{/if}
			</div>
		</form>
	</div>

	{#if closeOnBackdrop}
		<form method="dialog" class="modal-backdrop">
			<button type="submit" disabled={submitting}>close</button>
		</form>
	{/if}
</dialog>
