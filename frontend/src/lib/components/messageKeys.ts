export function handleMessageKey(event: KeyboardEvent, submit: () => void, cancel?: () => void) {
	if (event.isComposing) return;
	if (event.key === 'Enter' && !event.shiftKey) {
		event.preventDefault();
		if (!event.repeat) submit();
	} else if (event.key === 'Escape' && cancel) {
		event.preventDefault();
		cancel();
	}
}
