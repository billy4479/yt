import type { InfoResponse } from './types';

export interface StreamProgress {
	loaded: number;
	total?: number;
}

async function readErrorMessage(res: Response): Promise<string> {
	try {
		const data = (await res.json()) as { error?: string };
		if (data?.error) return data.error;
	} catch {
		// Fall through to status text.
	}
	return `Request failed (${res.status} ${res.statusText})`;
}

export async function inspectUrl(url: string, signal?: AbortSignal): Promise<InfoResponse> {
	const params = new URLSearchParams({ url: url.trim() });
	const res = await fetch(`/api/info?${params}`, { signal });
	if (!res.ok) {
		throw new Error(await readErrorMessage(res));
	}
	return (await res.json()) as InfoResponse;
}

async function readResponseBlob(
	res: Response,
	mimeType: string,
	onProgress?: (p: StreamProgress) => void
): Promise<Blob> {
	if (!res.ok) {
		throw new Error(await readErrorMessage(res));
	}
	if (!res.body) {
		return await res.blob();
	}

	const headerLen = res.headers.get('Content-Length');
	const total = headerLen ? Number.parseInt(headerLen, 10) : undefined;
	const reader = res.body.getReader();
	const chunks: Uint8Array<ArrayBuffer>[] = [];
	let loaded = 0;

	while (true) {
		const { done, value } = await reader.read();
		if (done) break;
		if (value) {
			const copy = new Uint8Array(value.byteLength);
			copy.set(value);
			chunks.push(copy);
			loaded += value.byteLength;
			onProgress?.({ loaded, total: Number.isFinite(total) ? total : undefined });
		}
	}

	return new Blob(chunks, { type: mimeType });
}

export async function fetchStreamBlob(
	url: string,
	formatId: string,
	onProgress?: (p: StreamProgress) => void,
	signal?: AbortSignal
): Promise<Blob> {
	const params = new URLSearchParams({ url, format: formatId });
	const res = await fetch(`/api/stream?${params}`, { signal });
	return readResponseBlob(res, 'application/octet-stream', onProgress);
}

export async function fetchAudioBlob(
	url: string,
	title: string,
	onProgress?: (p: StreamProgress) => void,
	signal?: AbortSignal
): Promise<Blob> {
	const params = new URLSearchParams({ url, title });
	const res = await fetch(`/api/audio?${params}`, { signal });
	return readResponseBlob(res, 'audio/mpeg', onProgress);
}
