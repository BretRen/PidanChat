function messageOf(value: unknown): string {
	if (!value || typeof value !== 'object' || !('message' in value)) return '';
	return typeof value.message === 'string' ? value.message.trim() : '';
}

export async function apiErrorMessage(response: Response): Promise<string> {
	const body: unknown = await response.json().catch(() => null);
	if (body && typeof body === 'object' && 'errors' in body && Array.isArray(body.errors)) {
		const messages = body.errors.map(messageOf).filter(Boolean);
		if (messages.length) return messages.join('\n');
	}
	return messageOf(body) || `Request failed (HTTP ${response.status}).`;
}
