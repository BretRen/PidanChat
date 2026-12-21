import type { ApiResponse, Channel, Workspace } from '#lib/type.ts';
import { isRedirect, redirect } from '@sveltejs/kit';
import type { PageLoad } from './$types';
import { apiErrorMessage } from '#lib/errors.ts';

export const load: PageLoad = async ({ parent, fetch, params }) => {
	const { user, token } = await parent();
	if (!token || !user) redirect(302, '/login');

	const workspaceId = params.id;

	const authHeaders = { Accept: 'application/json', Authorization: `Bearer ${token}` };

	try {
		const [workspaceRes, channelsRes] = await Promise.all([
			fetch(`/api/v1/workspaces/${workspaceId}`, { headers: authHeaders }),
			fetch(`/api/v1/workspaces/${workspaceId}/channels`, { headers: authHeaders })
		]);

		if (!workspaceRes.ok) {
			if (workspaceRes.status === 404) redirect(302, '/dashboard');
			if (workspaceRes.status === 401) redirect(302, '/login');
			return { loadError: await apiErrorMessage(workspaceRes) };
		}
		if (!channelsRes.ok) return { loadError: await apiErrorMessage(channelsRes) };

		const { data: workspace }: ApiResponse<Workspace> = await workspaceRes.json();
		const { data: channels }: ApiResponse<Channel[]> = await channelsRes.json();

		return { workspace, channels, user };
	} catch (e) {
		if (isRedirect(e)) throw e;
		return { loadError: 'Unable to load workspace. Please try again.' };
	}
};
