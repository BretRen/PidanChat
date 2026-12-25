function messageOf(value: unknown): string {
	if (!value || typeof value !== 'object' || !('message' in value)) return '';
	return typeof value.message === 'string' ? value.message.trim() : '';
}

export function responseErrorMessage(body: unknown): string {
	if (
		body &&
		typeof body === 'object' &&
		'data' in body &&
		body.data &&
		typeof body.data === 'object'
	) {
		const errors = Object.entries(body.data)
			.map(([key, value]) => {
				const message = messageOf(value);
				if (message) {
					if (key === 'email' && value.code === 'validation_not_unique') {
						return 'The email already registered, please login';
					}
					return `${key.charAt(0).toUpperCase() + key.slice(1)}: ${message}`;
				} else {
					return '';
				}
			})
			.filter(Boolean);

		if (errors.length) return errors.join('\n');
	}

	return messageOf(body);
}

export async function apiErrorMessage(response: Response): Promise<string> {
	const body: unknown = await response.json().catch(() => null);

	return responseErrorMessage(body) || `Request failed (HTTP ${response.status}).`;
}
