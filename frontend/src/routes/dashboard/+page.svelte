<script lang="ts">
	import WorkspaceActions from '#lib/components/WorkspaceActions.svelte';
	import { goto, invalidate } from '$app/navigation';
	import FormModal from '#lib/components/FormModal.svelte';
	import ResendVerificationEmailAlert from '#lib/components/ResendVerificationEmailAlert.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import type { PageProps } from './$types';
	import { resolve } from '$app/paths';

	let { data }: PageProps = $props();
	const createdAtFormat = new Intl.DateTimeFormat(undefined, {
		dateStyle: 'medium',
		timeStyle: 'short'
	});

	let isVerified = $derived(data.user?.verified);

	// Workspace
	let modalOpen = $state(false);
	let workspaceName = $state('');
	let workspaceSlug = $state('');

	let submitting = $state(false);
	let errorMessage = $state('');

	async function handleCreateWorkspace() {
		submitting = true;
		errorMessage = '';

		try {
			const res = await fetch('/api/v1/workspaces', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
					Accept: 'application/json',
					Authorization: `Bearer ${data.token}`
				},
				body: JSON.stringify({ name: workspaceName.trim(), slug: workspaceSlug.trim() })
			});

			if (!res.ok) {
				errorMessage = await apiErrorMessage(res);
				return;
			}

			workspaceName = '';
			modalOpen = false;
			await invalidate('app:workspaces');
		} finally {
			submitting = false;
		}
	}

	let slugEdited = $state(false);

	// I was trying do that by myself and I did it! But AI give me a better version so.
	function toSlug(value: string): string {
		return value
			.trim()
			.toLowerCase()
			.replace(/[^a-z0-9]+/g, '-')
			.replace(/^-+|-+$/g, '');
	}

	function handleNameInput(e: Event & { currentTarget: HTMLInputElement }) {
		workspaceName = e.currentTarget.value;
		if (!slugEdited) {
			workspaceSlug = toSlug(workspaceName);
		}
	}

	function handleSlugInput(e: Event & { currentTarget: HTMLInputElement }) {
		workspaceSlug = toSlug(e.currentTarget.value);
		slugEdited = workspaceSlug.length > 0;
	}
</script>

<svelte:head>
	<title>Dashboard · PidanChat</title>
</svelte:head>

<div class="mx-auto w-full max-w-6xl p-4 sm:p-6">
	<div class="mb-6 flex items-center justify-between gap-4">
		<div>
			<h1 class="text-2xl font-bold text-base-content">Dashboard</h1>
			<p class="mt-1 text-sm text-base-content/70">View your workspaces</p>
		</div>

		<button class="btn btn-primary" disabled={!isVerified} onclick={() => (modalOpen = true)}>
			Create Workspace
		</button>
	</div>
	<ResendVerificationEmailAlert user={data.user} token={data.token!} />

	{#if data.listError}
		<p role="alert" class="alert alert-soft whitespace-pre-line alert-error">{data.listError}</p>
	{:else if data.workspaces}
		<div class="overflow-x-auto rounded-2xl border border-base-300 bg-base-100 shadow-sm">
			<table class="table" aria-label="Workspaces">
				<thead class="bg-base-200">
					<tr>
						<th scope="col">Name</th>
						<th scope="col">Slug</th>
						<th scope="col">Owner ID</th>
						<th scope="col">Created at</th>
						<th scope="col" class="text-right">Actions</th>
					</tr>
				</thead>
				<tbody>
					{#each data.workspaces as workspace (workspace.id)}
						<tr
							class="cursor-pointer transition-colors hover:bg-base-200 active:bg-base-300"
							onclick={() => goto(resolve('/workspaces/[id]', { id: workspace.id }))}
						>
							<th scope="row" class="min-w-40 font-medium wrap-anywhere">{workspace.name}</th>
							<td class="font-mono text-sm whitespace-nowrap">{workspace.slug}</td>

							<td class="font-mono text-sm whitespace-nowrap">
								{workspace.ownerId === data.user?.id ? 'You' : workspace.ownerId}
							</td>
							<td class="whitespace-nowrap">
								<time datetime={workspace.createdAt}>
									{createdAtFormat.format(new Date(workspace.createdAt))}
								</time>
							</td>
							<td class="text-right" onclick={(event) => event.stopPropagation()}>
								<WorkspaceActions token={data.token!} {workspace} />
							</td>
						</tr>
					{:else}
						<tr>
							<td colspan="5" class="py-10 text-center text-base-content/70">No workspaces yet.</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	{/if}
</div>

<FormModal
	bind:open={modalOpen}
	title="Create Workspace"
	submitText="Create"
	{submitting}
	{errorMessage}
	onSubmit={handleCreateWorkspace}
	onClose={() => {
		errorMessage = '';
	}}
>
	<fieldset class="fieldset">
		<legend class="fieldset-legend">Workspace Name</legend>
		<input
			type="text"
			class="input w-full"
			placeholder="e.g. Pdnode Team"
			oninput={handleNameInput}
			bind:value={workspaceName}
			minlength="3"
			maxlength="50"
			required
		/>
	</fieldset>
	<fieldset class="fieldset">
		<legend class="fieldset-legend">Workspace Slug</legend>
		<input
			type="text"
			class="validator input w-full"
			placeholder="e.g. pdnode-team"
			bind:value={workspaceSlug}
			oninput={handleSlugInput}
			required
			minlength="3"
			maxlength="48"
			pattern="^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$"
		/>
		<p class="validator-hint hidden">
			Slug must start with a letter and no two consecutive hyphens or other except letters without
			Cap and hyphens
		</p>
	</fieldset>
	<p class="text-sm text-gray-500">You won't be able to change slug later</p>
</FormModal>
