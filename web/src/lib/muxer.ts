import {
	ALL_FORMATS,
	BlobSource,
	BufferTarget,
	EncodedAudioPacketSource,
	EncodedPacketSink,
	EncodedVideoPacketSource,
	Input,
	Mp4OutputFormat,
	Output
} from 'mediabunny';

export interface MuxOptions {
	signal?: AbortSignal;
	onProgress?: (ratio: number) => void;
}

export interface Muxer {
	muxToMp4(videoBlob: Blob, audioBlob?: Blob, opts?: MuxOptions): Promise<Blob>;
}

function checkAborted(signal?: AbortSignal): void {
	if (signal?.aborted) {
		throw new DOMException('Download canceled', 'AbortError');
	}
}

/**
 * Pure-JS packet-copy remuxer powered by Mediabunny.
 * Produces a standard faststart MP4 without re-encoding video or audio.
 */
export class MediabunnyMuxer implements Muxer {
	async muxToMp4(videoBlob: Blob, audioBlob?: Blob, opts: MuxOptions = {}): Promise<Blob> {
		const { signal, onProgress } = opts;
		checkAborted(signal);

		const videoInput = new Input({
			source: new BlobSource(videoBlob),
			formats: ALL_FORMATS
		});
		const audioInput = audioBlob
			? new Input({
					source: new BlobSource(audioBlob),
					formats: ALL_FORMATS
				})
			: null;

		const target = new BufferTarget();
		const output = new Output({
			format: new Mp4OutputFormat({ fastStart: 'in-memory' }),
			target
		});

		try {
			const videoTrack = await videoInput.getPrimaryVideoTrack();
			if (!videoTrack) {
				throw new Error('No video track found in stream');
			}
			const videoCodec = await videoTrack.getCodec();
			if (!videoCodec) {
				throw new Error('Unsupported or unknown video codec');
			}
			const videoDecoderConfig = await videoTrack.getDecoderConfig();
			const rotation = await videoTrack.getRotation();
			const duration = (await videoInput.computeDuration()) || 0;

			const videoSource = new EncodedVideoPacketSource(videoCodec);
			output.addVideoTrack(videoSource, { rotation });

			// Use separate audio stream if provided, otherwise keep embedded audio from videoBlob.
			const audioTrack = audioInput
				? await audioInput.getPrimaryAudioTrack()
				: await videoInput.getPrimaryAudioTrack();

			let audioSource: EncodedAudioPacketSource | null = null;
			let audioDecoderConfig: AudioDecoderConfig | null = null;

			if (audioTrack) {
				const audioCodec = await audioTrack.getCodec();
				if (audioCodec) {
					audioDecoderConfig = await audioTrack.getDecoderConfig();
					audioSource = new EncodedAudioPacketSource(audioCodec);
					output.addAudioTrack(audioSource);
				}
			}

			await output.start();
			onProgress?.(0.05);

			const copyVideo = async () => {
				const sink = new EncodedPacketSink(videoTrack);
				let first = true;
				for await (const packet of sink.packets()) {
					checkAborted(signal);
					if (first && videoDecoderConfig) {
						await videoSource.add(packet, { decoderConfig: videoDecoderConfig });
						first = false;
					} else {
						await videoSource.add(packet);
					}
					if (duration > 0) {
						const pct = Math.min(0.9, 0.05 + (packet.timestamp / duration) * 0.85);
						onProgress?.(pct);
					}
				}
			};

			const copyAudio = async () => {
				if (!audioTrack || !audioSource) return;
				const sink = new EncodedPacketSink(audioTrack);
				let first = true;
				for await (const packet of sink.packets()) {
					checkAborted(signal);
					if (first && audioDecoderConfig) {
						await audioSource.add(packet, { decoderConfig: audioDecoderConfig });
						first = false;
					} else {
						await audioSource.add(packet);
					}
				}
			};

			await Promise.all([copyVideo(), copyAudio()]);
			checkAborted(signal);

			onProgress?.(0.95);
			await output.finalize();
			onProgress?.(1);

			if (!target.buffer) {
				throw new Error('Muxer produced an empty MP4 buffer');
			}
			return new Blob([target.buffer], { type: 'video/mp4' });
		} catch (err) {
			if (output.state === 'started') {
				await output.cancel().catch(() => {});
			}
			throw err;
		} finally {
			videoInput.dispose();
			audioInput?.dispose();
		}
	}
}

export const muxer: Muxer = new MediabunnyMuxer();
