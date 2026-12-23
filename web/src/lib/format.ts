import type { VideoOption } from './types';

export function formatDuration(seconds?: number): string {
	if (!seconds || !Number.isFinite(seconds) || seconds <= 0) return '';
	const total = Math.floor(seconds);
	const h = Math.floor(total / 3600);
	const m = Math.floor((total % 3600) / 60);
	const s = total % 60;
	const pad = (n: number) => String(n).padStart(2, '0');
	return h > 0 ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`;
}

export function formatBytes(bytes?: number): string {
	if (!bytes || !Number.isFinite(bytes) || bytes <= 0) return '';
	const units = ['B', 'KB', 'MB', 'GB'];
	let value = bytes;
	let unit = 0;
	while (value >= 1024 && unit < units.length - 1) {
		value /= 1024;
		unit += 1;
	}
	return `${value >= 100 || unit === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[unit]}`;
}

export function formatSimpleQualityLabel(opt: VideoOption): string {
	let base: string;
	if (opt.height >= 2160) {
		base = '4K (2160p)';
	} else if (opt.height >= 1440) {
		base = '2K (1440p)';
	} else if (opt.height >= 1080) {
		base = 'Full HD (1080p)';
	} else if (opt.height >= 720) {
		base = 'HD (720p)';
	} else if (opt.height > 0) {
		base = `${opt.height}p`;
	} else {
		base = 'Best available';
	}
	const size = opt.filesizeApprox ? ` - ~${formatBytes(opt.filesizeApprox)}` : '';
	const rec = opt.recommended ? ' (Recommended)' : '';
	return `${base}${size}${rec}`;
}

export function formatAdvancedQualityLabel(opt: VideoOption): string {
	const size = opt.filesizeApprox ? ` - ~${formatBytes(opt.filesizeApprox)}` : '';
	const tag = opt.recommended ? ' [Recommended]' : '';
	return `${opt.label} [${opt.id}]${size}${tag}`;
}

/**
 * Picks the best matching VideoOption for a playlist entry given a max height target.
 * Prefers compatible (H.264 + AAC) streams when maxHeight <= 1080.
 */
export function pickPlaylistVideoOption(
	formats: VideoOption[],
	maxHeight: number
): VideoOption | undefined {
	if (formats.length === 0) return undefined;
	const preferCompat = maxHeight <= 1080;

	const within = formats.filter((f) => f.height <= maxHeight);
	if (within.length > 0) {
		if (preferCompat) {
			const compat = within.find((f) => f.compatible);
			if (compat) return compat;
		}
		return within[0];
	}
	return formats[formats.length - 1];
}

/**
 * Extracts unique http(s) URLs from a single-line or multi-line paste.
 */
export function extractUrls(input: string): string[] {
	const seen = new Set<string>();
	const urls: string[] = [];
	for (const token of input.split(/\s+/)) {
		const trimmed = token.trim();
		if (!trimmed) continue;
		try {
			const parsed = new URL(trimmed);
			if (parsed.protocol !== 'http:' && parsed.protocol !== 'https:') continue;
			if (!seen.has(trimmed)) {
				seen.add(trimmed);
				urls.push(trimmed);
			}
		} catch {
			// Ignore non-URL tokens (e.g. bullets or notes mixed into a paste).
		}
	}
	return urls;
}
