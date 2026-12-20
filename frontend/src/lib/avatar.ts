const AVATAR_PALETTE = [
	'bg-rose-600 text-white',
	'bg-orange-600 text-white',
	'bg-amber-600 text-white',
	'bg-emerald-600 text-white',
	'bg-teal-600 text-white',
	'bg-cyan-700 text-white',
	'bg-sky-600 text-white',
	'bg-blue-600 text-white',
	'bg-indigo-600 text-white',
	'bg-violet-600 text-white',
	'bg-fuchsia-600 text-white',
	'bg-pink-600 text-white'
] as const;

export function hashString(input: string): number {
	let hash = 5381;
	for (let i = 0; i < input.length; i++) {
		hash = ((hash << 5) + hash + input.charCodeAt(i)) >>> 0;
	}
	return hash;
}

export function getAvatarColorClass(id: string): string {
	if (!id) return 'bg-neutral text-neutral-content';
	const idx = hashString(id) % AVATAR_PALETTE.length;
	return AVATAR_PALETTE[idx];
}

export function getFirstLetter(text?: string | null): string {
	const trimmed = text?.trim();
	if (!trimmed) return '?';
	// 兼容 Unicode 代理对（如部分 Emoji / 扩展汉字）
	const first = Array.from(trimmed)[0] ?? '?';
	return first.toUpperCase();
}
