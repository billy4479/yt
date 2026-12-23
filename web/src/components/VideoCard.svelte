<script lang="ts">
	import { Alert, Badge, Button, Card, Progressbar, Select, Spinner } from 'flowbite-svelte';
	import {
		CloseCircleOutline,
		DownloadOutline,
		MusicOutline,
		VideoCameraOutline
	} from 'flowbite-svelte-icons';
	import { downloadAndMuxVideo, downloadAudioMp3, type DownloadProgress } from '../lib/downloader';
	import {
		formatAdvancedQualityLabel,
		formatBytes,
		formatDuration,
		formatSimpleQualityLabel
	} from '../lib/format';
	import type { DownloadMode, InfoResponse } from '../lib/types';
	import { sanitizeFilename, triggerBrowserDownload } from '../lib/zip';

	let { info, advanced = false }: { info: InfoResponse; advanced?: boolean } = $props();

	let chosenMode = $state<DownloadMode | null>(null);
	let selectedFormatId = $state('');
	let busy = $state(false);
	let progress = $state<DownloadProgress | null>(null);
	let error = $state('');
	let abortController: AbortController | null = null;

	const formats = $derived(info.formats ?? []);
	const mode = $derived<DownloadMode>(chosenMode ?? (formats.length > 0 ? 'video' : 'audio'));

	const defaultFormatId = $derived.by(() => {
		const rec = formats.find((f) => f.recommended);
		return rec?.id ?? formats[0]?.id ?? '';
	});

	const activeFormatId = $derived(
		formats.some((f) => f.id === selectedFormatId) ? selectedFormatId : defaultFormatId
	);

	const selectedOption = $derived(formats.find((f) => f.id === activeFormatId));

	const selectItems = $derived(
		formats.map((f) => ({
			value: f.id,
			name: advanced ? formatAdvancedQualityLabel(f) : formatSimpleQualityLabel(f)
		}))
	);

	async function startDownload() {
		if (busy) return;
		error = '';
		busy = true;
		progress = { phase: 'downloading', loadedBytes: 0, percent: 0 };
		abortController = new AbortController();

		try {
			const baseName = sanitizeFilename(info.title || info.id);
			if (mode === 'audio') {
				const blob = await downloadAudioMp3(
					info.url,
					baseName,
					(p) => {
						progress = p;
					},
					abortController.signal
				);
				triggerBrowserDownload(blob, `${baseName}.mp3`);
			} else {
				const opt = selectedOption;
				if (!opt) {
					throw new Error('No video format available for this link');
				}
				const blob = await downloadAndMuxVideo(
					info.url,
					opt,
					(p) => {
						progress = p;
					},
					abortController.signal
				);
				triggerBrowserDownload(blob, `${baseName}.mp4`);
			}
		} catch (err) {
			if (err instanceof DOMException && err.name === 'AbortError') {
				error = '';
			} else {
				error = err instanceof Error ? err.message : 'Download failed';
			}
		} finally {
			busy = false;
			progress = null;
			abortController = null;
		}
	}

	function cancelDownload() {
		abortController?.abort();
	}
</script>

<Card class="w-full max-w-none p-4 sm:p-6">
	<div class="flex flex-col gap-4 sm:flex-row">
		{#if info.thumbnail}
			<div class="relative shrink-0 overflow-hidden rounded-lg bg-gray-900 sm:w-52">
				<img
					src={info.thumbnail}
					alt={info.title}
					class="aspect-video w-full object-cover"
					loading="lazy"
				/>
				{#if info.duration}
					<span
						class="absolute right-2 bottom-2 rounded bg-black/80 px-1.5 py-0.5 text-xs font-medium text-white"
					>
						{formatDuration(info.duration)}
					</span>
				{/if}
			</div>
		{/if}

		<div class="flex min-w-0 flex-1 flex-col justify-between gap-2">
			<div>
				<h2 class="text-lg font-semibold break-words text-gray-900 dark:text-white">
					{info.title}
				</h2>
				{#if info.uploader}
					<p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{info.uploader}</p>
				{/if}
			</div>

			{#if advanced}
				{#if mode === 'video' && selectedOption}
					<div class="flex flex-wrap items-center gap-2">
						{#if selectedOption.compatible}
							<Badge color="green">Compatible MP4 (H.264 + AAC)</Badge>
						{:else}
							<Badge color="yellow">
								{selectedOption.videoCodec.toUpperCase()}{selectedOption.audioCodec
									? ` + ${selectedOption.audioCodec.toUpperCase()}`
									: ''}
							</Badge>
						{/if}
						<Badge color="gray">{selectedOption.id}</Badge>
						{#if selectedOption.filesizeApprox}
							<Badge color="gray">~{formatBytes(selectedOption.filesizeApprox)}</Badge>
						{/if}
					</div>
				{:else if mode === 'audio'}
					<div class="flex flex-wrap items-center gap-2">
						<Badge color="purple">MP3 (Server Transcode)</Badge>
					</div>
				{/if}
			{/if}
		</div>
	</div>

	<div class="mt-5 space-y-4">
		<div class="grid grid-cols-2 gap-2">
			<Button
				color={mode === 'video' ? 'primary' : 'alternative'}
				class="w-full gap-2 py-2.5"
				disabled={busy}
				onclick={() => (chosenMode = 'video')}
			>
				<VideoCameraOutline class="h-4 w-4" />
				<span>{advanced ? 'Video (MP4)' : 'Video'}</span>
			</Button>
			<Button
				color={mode === 'audio' ? 'primary' : 'alternative'}
				class="w-full gap-2 py-2.5"
				disabled={busy}
				onclick={() => (chosenMode = 'audio')}
			>
				<MusicOutline class="h-4 w-4" />
				<span>{advanced ? 'Audio (MP3)' : 'Audio'}</span>
			</Button>
		</div>

		{#if mode === 'video'}
			{#if formats.length > 0}
				<div>
					<label
						for="quality-select"
						class="mb-1.5 block text-sm font-medium text-gray-700 dark:text-gray-300"
					>
						Quality
					</label>
					<Select
						id="quality-select"
						items={selectItems}
						value={activeFormatId}
						onchange={(e) => (selectedFormatId = (e.currentTarget as HTMLSelectElement).value)}
						disabled={busy}
					/>
				</div>
			{:else}
				<Alert color="yellow">Only audio is available for this link.</Alert>
			{/if}
		{/if}

		{#if error}
			<Alert color="red" class="break-words">{error}</Alert>
		{/if}

		{#if busy && progress}
			<div class="space-y-2 rounded-lg bg-gray-100 p-3 dark:bg-gray-800">
				<div class="flex items-center justify-between gap-2 text-sm">
					<span class="flex items-center gap-2 font-medium text-gray-800 dark:text-gray-200">
						<Spinner size="4" />
						{#if progress.phase === 'muxing'}
							{advanced ? 'Muxing MP4 in browser...' : 'Preparing file...'}
						{:else}
							Downloading...
							{#if progress.loadedBytes > 0}
								({formatBytes(progress.loadedBytes)}{progress.totalBytes
									? ` / ~${formatBytes(progress.totalBytes)}`
									: ''})
							{/if}
						{/if}
					</span>
					{#if progress.percent > 0}
						<span class="text-xs font-semibold text-gray-600 dark:text-gray-300">
							{progress.percent}%
						</span>
					{/if}
				</div>
				<Progressbar progress={progress.percent > 0 ? String(progress.percent) : '10'} />
			</div>
		{/if}

		<div class="flex flex-col gap-2 sm:flex-row">
			<Button
				color="primary"
				size="lg"
				class="w-full gap-2"
				disabled={busy || (mode === 'video' && !selectedOption)}
				onclick={startDownload}
			>
				<DownloadOutline class="h-5 w-5" />
				<span>
					{#if mode === 'audio'}
						{advanced ? 'Download MP3' : 'Download Audio'}
					{:else}
						{advanced ? 'Download MP4' : 'Download Video'}
					{/if}
				</span>
			</Button>

			{#if busy}
				<Button
					color="alternative"
					size="lg"
					class="w-full gap-2 sm:w-auto"
					onclick={cancelDownload}
				>
					<CloseCircleOutline class="h-5 w-5" />
					<span>Cancel</span>
				</Button>
			{/if}
		</div>
	</div>
</Card>
