export const prerender = false;
export const ssr = false;

import { apiErrorMessage } from '#lib/errors.ts';
import { browser } from '$app/env';
import type { LayoutLoad } from './$types';

export interface User {
	id: string;
	nickname: string;
	email: string;
	unverifiedEmail: string | null;
	initials: string;
}
export interface UserData {
	user?: User;
	token?: string;
}

export const load: LayoutLoad = async ({ fetch, depends }): Promise<UserData> => {
	if (!browser) return {};
	depends('app:profile');

	const raw = localStorage.getItem('pdnode_auth_user');

	if (!raw) {
		console.log('not login yet');
		return {};
	}

	let token: string | undefined;
	try {
		token = JSON.parse(raw)?.data?.token;
	} catch {
		localStorage.removeItem('pdnode_auth_user');
		console.log('token parse failed');
		return {};
	}

	if (!token) return {};

	try {
		const res = await fetch('/api/v1/account/profile', {
			headers: {
				Accept: 'application/json',
				Authorization: `Bearer ${token}`
			}
		});

		if (!res.ok) {
			if (res.status === 401) localStorage.removeItem('pdnode_auth_user');
			console.warn(await apiErrorMessage(res));

			return {};
		}

		const payload = await res.json();
		return { user: payload.data, token };
	} catch {
		console.log('request current user failed');
		return {};
	}
};
