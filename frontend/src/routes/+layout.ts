import { ClientResponseError } from 'pocketbase';
import { pb, users } from '#lib/pb.ts';
import type { User, UserData } from '#lib/type.ts';
import type { LayoutLoad } from './$types';
export const prerender = false;
export const ssr = false;

export const load: LayoutLoad = async ({ depends }): Promise<UserData> => {
	depends('app:profile');
	if (!pb.authStore.isValid) return {};
	try {
		const { record, token } = await users.authRefresh<User>();
		return { user: record, token };
	} catch (err) {
		if (!(err instanceof ClientResponseError) || err.status !== 401) throw err;
		pb.authStore.clear();
		return {};
	}
};
