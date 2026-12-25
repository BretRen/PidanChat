export const prerender = false;
export const ssr = false;
import { pb } from '#lib/pb.ts';
import type { ApiResponse, User, UserData } from '#lib/type.ts';
import type { LayoutLoad } from './$types';

export const load: LayoutLoad = async ({ fetch, depends }): Promise<UserData> => {
	depends('app:profile');
	const token = pb.authStore.token;
	if (!token) return {};
	const res = await fetch('/api/v1/account/profile', { headers: { Authorization: token } });
	if (res.status === 401) {
		pb.authStore.clear();
		return {};
	}
	if (!res.ok) throw new Error('Could not load your profile');
	const payload: ApiResponse<User> = await res.json();
	return { user: payload.data, token };
};
