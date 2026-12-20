export type ToastVariant = 'info' | 'success' | 'warning' | 'error';

export interface ToastItem {
	id: string;
	message: string;
	variant: ToastVariant;
	duration: number;
}

class ToastStore {
	items = $state<ToastItem[]>([]);
	private timers = new Map<string, ReturnType<typeof setTimeout>>();

	show(message: string, variant: ToastVariant = 'info', duration = 3500) {
		const id = crypto.randomUUID?.() ?? `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
		this.items = [...this.items, { id, message, variant, duration }];

		if (duration > 0) {
			const timer = setTimeout(() => this.dismiss(id), duration);
			this.timers.set(id, timer);
		}
		return id;
	}

	info = (msg: string, duration?: number) => this.show(msg, 'info', duration);
	success = (msg: string, duration?: number) => this.show(msg, 'success', duration);
	warning = (msg: string, duration?: number) => this.show(msg, 'warning', duration);
	error = (msg: string, duration?: number) => this.show(msg, 'error', duration ?? 5000);

	dismiss(id: string) {
		const timer = this.timers.get(id);
		if (timer) {
			clearTimeout(timer);
			this.timers.delete(id);
		}
		this.items = this.items.filter((item) => item.id !== id);
	}

	clear() {
		for (const timer of this.timers.values()) clearTimeout(timer);
		this.timers.clear();
		this.items = [];
	}
}

export const toast = new ToastStore();
