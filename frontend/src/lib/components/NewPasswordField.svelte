<script lang="ts">
	import { prefersReducedMotion } from 'svelte/motion';
	import { slide } from 'svelte/transition';
	import { checkPassword } from '@adonisplus/persona/password_policy';
	import type {
		PasswordPolicy,
		PasswordRequirement
	} from '@adonisplus/persona/password_policy/types';

	let { value = $bindable('') }: { value: string } = $props();
	const id = $props.id();
	let focused = $state(false);
	let pending = $state(false);
	let policy = $state<PasswordPolicy>();
	let checks = $derived(policy ? checkPassword(value, policy).requirements : []);
	let completed = $derived(checks.filter((item) => item.met).length);

	async function onFocus() {
		focused = true;
		if (policy || pending) return;
		pending = true;
		try {
			const response = await fetch('/api/v1/password-policy', {
				headers: { Accept: 'application/json' }
			});
			if (!response.ok) return;
			const { data } = await response.json();
			if (typeof data?.minLength === 'number') policy = data;
		} catch {
			// Registration still validates on the server. Retry on the next focus.
			return;
		} finally {
			pending = false;
		}
	}

	function label(item: PasswordRequirement) {
		switch (item.rule) {
			case 'minLength':
				return `At least ${item.min} characters`;
			case 'maxLength':
				return `No more than ${item.max} characters`;
			case 'letters':
				return 'At least one letter';
			case 'mixedCase':
				return 'Uppercase and lowercase letters';
			case 'numbers':
				return 'At least one number';
			case 'symbols':
				return 'At least one symbol';
			case 'minScore':
				return `Strength score of ${item.min}/4 or higher`;
		}
	}
</script>

<div class="fieldset">
	<label class="fieldset-legend" for={id}>Password</label>
	<input
		{id}
		type="password"
		autocomplete="new-password"
		bind:value
		placeholder="Create a password"
		class="input w-full"
		class:input-success={focused && checks.length > 0 && completed === checks.length}
		aria-describedby={focused ? `${id}-rules` : undefined}
		onfocus={onFocus}
		onblur={() => (focused = false)}
		required
	/>
	{#if focused}
		<div
			id="{id}-rules"
			transition:slide={{ duration: prefersReducedMotion.current ? 0 : 160 }}
			class="card w-full border border-base-300 bg-base-100 shadow-sm"
			aria-live="polite"
		>
			<div class="card-body gap-2 p-4 text-sm">
				{#if pending}
					<div class="flex items-center gap-2">
						<span class="loading loading-xs loading-spinner"></span>Loading password requirements…
					</div>
				{:else if !policy}
					<p>Requirements unavailable. Focus this field again to retry.</p>
				{:else}
					<div class="flex items-center justify-between gap-2">
						<strong>Password requirements</strong>
						<span
							class="badge badge-soft badge-sm"
							class:badge-success={completed === checks.length}
						>
							{completed} / {checks.length}
						</span>
					</div>
					<progress
						class="progress h-1 progress-success"
						aria-label="Requirements met"
						value={completed}
						max={checks.length}
					></progress>
					<ul class="space-y-1">
						{#each checks as item (item.rule)}
							<li class="flex items-center gap-2" class:text-success={item.met}>
								<span class="status" class:status-success={item.met} aria-hidden="true"></span>
								<span class="sr-only">{item.met ? 'Met' : 'Not met'}:</span>
								{label(item)}
								{#if item.met}<span class="ml-auto font-bold" aria-hidden="true">✓</span>{/if}
							</li>
						{/each}
					</ul>
				{/if}
			</div>
		</div>
	{/if}
</div>
