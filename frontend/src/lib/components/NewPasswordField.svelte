<script lang="ts">
	let { value = $bindable('') }: { value: string } = $props();
	const id = $props.id();
</script>

<label class="fieldset" for={id}>
	<span class="fieldset-legend">Password</span>
	<input
		{id}
		type="password"
		autocomplete="new-password"
		bind:value
		required
		minlength="8"
		maxlength="32"
		placeholder="Create a password"
		class="input w-full"
	/>
	<span class="label">Use 8–32 characters.</span>
</label>
