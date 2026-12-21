import { apiErrorMessage } from '#lib/errors.ts';
import { redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';
import type { ApiResponse, Workspace } from '#lib/type.ts';

export const load: PageLoad = async ({ parent, fetch, depends }) => {
	const { user, token } = await parent();
	if (!token || !user) redirect(302, '/login');
	if (user.email === user.unverifiedEmail) return { workspaces: null };

	depends('app:workspaces');
	try {
		const response = await fetch('/api/v1/workspaces', {
			headers: { Accept: 'application/json', Authorization: `Bearer ${token}` }
		});
		if (!response.ok) return { listError: await apiErrorMessage(response) };

		const { data }: ApiResponse<Workspace[]> = await response.json();
		return { workspaces: data };
	} catch {
		return { listError: 'Unable to load workspaces. Please try again.' };
	}
};
