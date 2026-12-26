<script lang="ts">
	import EllipsisVertical from '@lucide/svelte/icons/ellipsis-vertical';
	import ExternalLink from '@lucide/svelte/icons/external-link';
	import { toast } from '#lib/toast.svelte.ts';
	import FormModal from './FormModal.svelte';
	import { apiErrorMessage } from '#lib/errors.ts';
	import { resolve } from '$app/paths';
	import { invalidate } from '$app/navigation';

	import type { Workspace } from '#lib/type.ts';

	interface Props {
		workspace: Pick<Workspace, 'id' | 'name' | 'role' | 'permissions'>;
		token: string;
	}

	const color = 'var(--color-base-content)';

	let { workspace, token }: Props = $props();
	const menuId = $derived(`workspace-actions-${workspace.id}`);

	// Rename
	let renameModalOpen = $state(false);
	let workspaceNewName = $state('');

	let renameSubmitting = $state(false);
	let renameErrorMessage = $state('');

	async function handleUpdateWorkspace() {
		renameSubmitting = true;
		renameErrorMessage = '';

		try {
			const res = await fetch(`/api/v1/workspaces/${workspace.id}`, {
				method: 'PATCH',
				headers: {
					'Content-Type': 'application/json',
					Accept: 'application/json',
					Authorization: `Bearer ${token}`
				},
				body: JSON.stringify({ name: workspaceNewName.trim() })
			});

			if (!res.ok) {
				renameErrorMessage = await apiErrorMessage(res);
				return;
			}

			workspaceNewName = '';
			renameModalOpen = false;
			await invalidate('app:workspaces');
		} catch {
			renameErrorMessage = 'Unable to rename the workspace. Please try again.';
		} finally {
			renameSubmitting = false;
		}
	}

	// Delete
	let deleteModalOpen = $state(false);
	let deleteSubmitting = $state(false);
	let deleteErrorMessage = $state('');

	async function handleDeleteWorkspace() {
		if (deleteSubmitting || workspace.role !== 'owner') return;
		deleteSubmitting = true;
		deleteErrorMessage = '';

		try {
			const res = await fetch(`/api/v1/workspaces/${workspace.id}`, {
				method: 'DELETE',
				headers: {
					Accept: 'application/json',
					Authorization: `Bearer ${token}`
				}
			});
			if (!res.ok) {
				deleteErrorMessage = await apiErrorMessage(res);
				return;
			}
		} catch {
			deleteErrorMessage = 'Unable to confirm deletion. Refresh the workspace list and try again.';
			return;
		} finally {
			deleteSubmitting = false;
		}

		deleteModalOpen = false;
		toast.success(`Deleted workspace “${workspace.name}”.`);
		await invalidate('app:workspaces');
	}
</script>

<button
	type="button"
	class="btn btn-circle btn-ghost text-xl btn-sm"
	aria-label={`Actions for ${workspace.name}`}
	popovertarget={menuId}
>
	<span aria-hidden="true">
		<EllipsisVertical {color} size={18} />
	</span>
</button>

<ul
	id={menuId}
	popover="auto"
	class="menu w-44 rounded-box border border-base-300 bg-base-100 text-left shadow-lg"
>
	<li>
		<a
			class="flex items-center"
			href={resolve('/workspaces/[id]', { id: workspace.id })}
			target="_blank"
			rel="noopener noreferrer"
		>
			Open <ExternalLink {color} size={16} />
		</a>
	</li>
	{#if workspace.permissions.includes('workspace.update')}
		<li>
			<button
				type="button"
				onclick={() => {
					workspaceNewName = workspace.name;
					renameModalOpen = true;
				}}
			>
				Rename
			</button>
		</li>
	{/if}
	{#if workspace.role === 'owner'}
		<li class="mt-1 border-t border-base-300 pt-1">
			<button type="button" class="text-error" onclick={() => (deleteModalOpen = true)}>
				Delete
			</button>
		</li>
	{/if}
</ul>

<FormModal
	bind:open={renameModalOpen}
	title="Update Workspace"
	submitText="Update"
	submitting={renameSubmitting}
	errorMessage={renameErrorMessage}
	onSubmit={handleUpdateWorkspace}
	onClose={() => {
		renameErrorMessage = '';
	}}
>
	<fieldset class="fieldset">
		<legend class="fieldset-legend">Workspace Name</legend>
		<input
			type="text"
			class="input w-full"
			placeholder="e.g. Pdnode Team"
			bind:value={workspaceNewName}
			required
		/>
	</fieldset>
</FormModal>

{#if workspace.role === 'owner'}
	<FormModal
		bind:open={deleteModalOpen}
		title="Delete workspace?"
		submitText="Delete workspace"
		destructive
		submitting={deleteSubmitting}
		errorMessage={deleteErrorMessage}
		onSubmit={handleDeleteWorkspace}
		onClose={() => (deleteErrorMessage = '')}
	>
		<p class="wrap-anywhere">
			This permanently deletes <strong>{workspace.name}</strong> and its channels and messages for all
			members. This action cannot be undone.
		</p>
	</FormModal>
{/if}

<style>
	ul:not(:popover-open) {
		display: none;
	}

	@supports (position-area: bottom) {
		ul {
			inset: auto;
			margin: 0.25rem 0;
			position-area: bottom span-left;
			position-try-fallbacks: flip-block;
		}
	}
</style>
