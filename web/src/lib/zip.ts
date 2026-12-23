import { zipSync } from 'fflate';

export function sanitizeFilename(name: string): string {
	const cleaned = name
		.trim()
		.replace(/[<>:"/\\|?*\x00-\x1f]+/g, ' ')
		.replace(/\s+/g, ' ')
		.replace(/^\.+|\.+$/g, '')
		.trim();
	if (!cleaned) return 'download';
	return cleaned.slice(0, 120).trim() || 'download';
}

export function uniqueFilename(base: string, ext: string, used: Set<string>): string {
	const safe = sanitizeFilename(base);
	let candidate = `${safe}.${ext}`;
	let i = 2;
	while (used.has(candidate.toLowerCase())) {
		candidate = `${safe} (${i}).${ext}`;
		i += 1;
	}
	used.add(candidate.toLowerCase());
	return candidate;
}

/**
 * Packs already-compressed media files into a ZIP using STORE mode (level 0)
 * so zipping is instant and avoids wasting CPU.
 */
export function buildStoreZip(files: Record<string, Uint8Array>): Blob {
	const zipped = zipSync(files, { level: 0 });
	const copy = new Uint8Array(zipped.byteLength);
	copy.set(zipped);
	return new Blob([copy], { type: 'application/zip' });
}

export function triggerBrowserDownload(blob: Blob, filename: string): void {
	const objectUrl = URL.createObjectURL(blob);
	const a = document.createElement('a');
	a.href = objectUrl;
	a.download = filename;
	a.style.display = 'none';
	document.body.appendChild(a);
	a.click();
	a.remove();
	setTimeout(() => URL.revokeObjectURL(objectUrl), 10_000);
}
