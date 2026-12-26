import { responseErrorMessage } from './errors.ts';
import PocketBase, { ClientResponseError } from 'pocketbase';

export const pb = new PocketBase('/');
pb.autoCancellation(false);
export const users = pb.collection('users');
export function normalizeEmail(email: string) {
	return email.trim().toLowerCase();
}

export function accountError(err: unknown) {
	if (err instanceof ClientResponseError) {
		return responseErrorMessage(err.response) || 'Request failed.';
	}
	return 'Could not reach PidanChat.';
}
