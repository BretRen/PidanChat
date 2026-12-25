import PocketBase, { ClientResponseError } from 'pocketbase';

export const pb = new PocketBase('/');
pb.autoCancellation(false);
export const users = pb.collection('users');
export function accountError(err: unknown) {
	if (err instanceof ClientResponseError) {
		const fields = Object.values(err.response.data ?? {}) as { message?: string }[];
		return (
			fields
				.map((f) => f.message)
				.filter(Boolean)
				.join(' ') ||
			err.response.message ||
			'Request failed.'
		);
	}
	return 'Could not reach PidanChat.';
}
