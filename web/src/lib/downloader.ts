import { fetchAudioBlob, fetchStreamBlob } from './api';
import { muxer } from './muxer';
import type { VideoOption } from './types';

export interface DownloadProgress {
	phase: 'downloading' | 'muxing';
	loadedBytes: number;
	totalBytes?: number;
	/** 0..100 overall progress estimate */
	percent: number;
}

export async function downloadAndMuxVideo(
	url: string,
	option: VideoOption,
	onProgress?: (p: DownloadProgress) => void,
	signal?: AbortSignal
): Promise<Blob> {
	let videoLoaded = 0;
	let audioLoaded = 0;
	let videoTotal = 0;
	let audioTotal = 0;
	const approxTotal = option.filesizeApprox ?? 0;

	const reportDownload = () => {
		const loadedBytes = videoLoaded + audioLoaded;
		const totalBytes =
			videoTotal + audioTotal > 0 ? videoTotal + audioTotal : approxTotal || undefined;
		// Reserve 0..85% for downloading and 85..100% for client-side muxing.
		const ratio = totalBytes ? Math.min(1, loadedBytes / totalBytes) : 0;
		onProgress?.({
			phase: 'downloading',
			loadedBytes,
			totalBytes,
			percent: totalBytes ? Math.round(ratio * 85) : 0
		});
	};

	const videoPromise = fetchStreamBlob(
		url,
		option.videoFormatId,
		(p) => {
			videoLoaded = p.loaded;
			if (p.total) videoTotal = p.total;
			reportDownload();
		},
		signal
	);

	const audioPromise = option.audioFormatId
		? fetchStreamBlob(
				url,
				option.audioFormatId,
				(p) => {
					audioLoaded = p.loaded;
					if (p.total) audioTotal = p.total;
					reportDownload();
				},
				signal
			)
		: Promise.resolve(undefined);

	const [videoBlob, audioBlob] = await Promise.all([videoPromise, audioPromise]);

	// Already a single progressive MP4 stream with audio: pass through directly if no separate audio.
	if (!audioBlob && option.compatible) {
		onProgress?.({
			phase: 'muxing',
			loadedBytes: videoLoaded,
			totalBytes: videoLoaded,
			percent: 100
		});
		return new Blob([videoBlob], { type: 'video/mp4' });
	}

	onProgress?.({
		phase: 'muxing',
		loadedBytes: videoLoaded + audioLoaded,
		totalBytes: videoLoaded + audioLoaded,
		percent: 85
	});

	return await muxer.muxToMp4(videoBlob, audioBlob, {
		signal,
		onProgress: (ratio) => {
			onProgress?.({
				phase: 'muxing',
				loadedBytes: videoLoaded + audioLoaded,
				totalBytes: videoLoaded + audioLoaded,
				percent: Math.min(100, Math.round(85 + ratio * 15))
			});
		}
	});
}

export async function downloadAudioMp3(
	url: string,
	title: string,
	onProgress?: (p: DownloadProgress) => void,
	signal?: AbortSignal
): Promise<Blob> {
	return await fetchAudioBlob(
		url,
		title,
		(p) => {
			const percent = p.total ? Math.min(99, Math.round((p.loaded / p.total) * 100)) : 0;
			onProgress?.({
				phase: 'downloading',
				loadedBytes: p.loaded,
				totalBytes: p.total,
				percent
			});
		},
		signal
	);
}
