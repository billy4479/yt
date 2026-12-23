<script lang="ts">
	import {
		Alert,
		Badge,
		Button,
		Card,
		Checkbox,
		Progressbar,
		Select,
		Spinner
	} from 'flowbite-svelte';
	import {
		CloseCircleOutline,
		DownloadOutline,
		MusicOutline,
		VideoCameraOutline
	} from 'flowbite-svelte-icons';
	import { inspectUrl } from '../lib/api';
	import { downloadAndMuxVideo, downloadAudioMp3 } from '../lib/downloader';
	import { formatDuration, pickPlaylistVideoOption } from '../lib/format';
	import type { DownloadMode, InfoResponse } from '../lib/types';
	import {
		buildStoreZip,
		sanitizeFilename,
		triggerBrowserDownload,
		uniqueFilename
	} from '../lib/zip';

	type ItemStatus = 'idle' | 'queued' | 'inspecting' | 'downloading' | 'muxing' | 'done' | 'error';

	let {
		info,
		resolving = false,
		advanced = false
	}: { info: InfoResponse; resolving?: boolean; advanced?: boolean } = $props();

	const entries = $derived(info.entries ?? []);

	let mode = $state<DownloadMode>('video');
	let maxHeight = $state('1080');
	let deselectedIds = $state<Set<string>>(new Set());
	let statuses = $state<Record<string, ItemStatus>>({});
	let busy = $state(false);
	let currentIndex = $state(0);
	let totalSelected = $state(0);
	let statusText = $state('');
	let error = $state('');
	let abortController: AbortController | null = null;

	const qualityOptions = $derived(
		advanced
			? [
					{ value: '1080', name: '1080p Compatible MP4 (H.264 + AAC)' },
					{ value: '720', name: '720p Compatible MP4 (H.264 + AAC)' },
					{ value: '480', name: '480p Compatible MP4 (H.264 + AAC)' },
					{ value: '2160', name: 'Best Available (up to 4K VP9/AV1)' }
				]
			: [
					{ value: '1080', name: 'Full HD (1080p)' },
					{ value: '720', name: 'HD (720p)' },
					{ value: '480', name: 'Standard (480p)' },
					{ value: '2160', name: 'Highest available (up to 4K)' }
				]
	);

	const selectedEntries = $derived(entries.filter((e) => !deselectedIds.has(e.id)));

	function toggleEntry(id: string) {
		const next = new Set(deselectedIds);
		if (next.has(id)) {
			next.delete(id);
		} else {
			next.add(id);
		}
		deselectedIds = next;
	}

	function selectAll() {
		deselectedIds = new Set();
	}

	function selectNone() {
		deselectedIds = new Set(entries.map((e) => e.id));
	}

	function setItemStatus(id: string, st: ItemStatus) {
		statuses = { ...statuses, [id]: st };
	}

	function statusLabel(st: ItemStatus): string {
		if (advanced) return st;
		switch (st) {
			case 'queued':
				return 'Waiting';
			case 'inspecting':
				return 'Checking';
			case 'downloading':
				return 'Downloading';
			case 'muxing':
				return 'Preparing';
			case 'done':
				return 'Done';
			case 'error':
				return 'Failed';
			default:
				return '';
		}
	}

	function badgeColor(st: ItemStatus): 'gray' | 'blue' | 'indigo' | 'green' | 'red' {
		switch (st) {
			case 'inspecting':
			case 'downloading':
				return 'blue';
			case 'muxing':
				return 'indigo';
			case 'done':
				return 'green';
			case 'error':
				return 'red';
			default:
				return 'gray';
		}
	}

	async function startZipDownload() {
		const items = selectedEntries;
		if (busy || items.length === 0) return;

		busy = true;
		error = '';
		currentIndex = 0;
		totalSelected = items.length;
		statusText = 'Starting download...';
		abortController = new AbortController();

		const initialStatuses: Record<string, ItemStatus> = {};
		for (const item of items) {
			initialStatuses[item.id] = 'queued';
		}
		statuses = initialStatuses;

		const zipFiles: Record<string, Uint8Array> = {};
		const usedNames = new Set<string>();
		let failedCount = 0;

		try {
			const targetHeight = Number.parseInt(maxHeight, 10) || 1080;

			for (let i = 0; i < items.length; i++) {
				if (abortController.signal.aborted) {
					throw new DOMException('Download canceled', 'AbortError');
				}
				const entry = items[i];
				currentIndex = i + 1;

				try {
					let blob: Blob;
					let ext: string;

					if (mode === 'audio') {
						setItemStatus(entry.id, 'downloading');
						statusText = `Downloading (${currentIndex}/${items.length}): ${entry.title}`;
						blob = await downloadAudioMp3(
							entry.url,
							entry.title,
							undefined,
							abortController.signal
						);
						ext = 'mp3';
					} else {
						setItemStatus(entry.id, 'inspecting');
						statusText = `${advanced ? 'Inspecting' : 'Checking'} (${currentIndex}/${items.length}): ${entry.title}`;
						const videoInfo = await inspectUrl(entry.url, abortController.signal);
						const opt = pickPlaylistVideoOption(videoInfo.formats ?? [], targetHeight);
						if (!opt) {
							throw new Error('No playable format found');
						}

						setItemStatus(entry.id, 'downloading');
						statusText = `Downloading (${currentIndex}/${items.length}): ${entry.title}`;
						blob = await downloadAndMuxVideo(
							videoInfo.url,
							opt,
							(p) => {
								if (p.phase === 'muxing') {
									setItemStatus(entry.id, 'muxing');
									statusText = `${advanced ? 'Muxing MP4' : 'Preparing'} (${currentIndex}/${items.length}): ${entry.title}`;
								}
							},
							abortController.signal
						);
						ext = 'mp4';
					}

					const filename = uniqueFilename(entry.title || entry.id, ext, usedNames);
					zipFiles[filename] = new Uint8Array(await blob.arrayBuffer());
					setItemStatus(entry.id, 'done');
				} catch (itemErr) {
					if (itemErr instanceof DOMException && itemErr.name === 'AbortError') {
						throw itemErr;
					}
					failedCount += 1;
					setItemStatus(entry.id, 'error');
				}
			}

			const packedCount = Object.keys(zipFiles).length;
			if (packedCount === 0) {
				throw new Error('All selected items failed to download');
			}

			statusText = `Creating ZIP (${packedCount} files)...`;
			const zipBlob = buildStoreZip(zipFiles);
			const zipName = `${sanitizeFilename(info.title || 'downloads')}.zip`;
			triggerBrowserDownload(zipBlob, zipName);

			if (failedCount > 0) {
				error = `Saved ${packedCount} items into ZIP, but ${failedCount} item(s) could not be downloaded.`;
			}
		} catch (err) {
			if (err instanceof DOMException && err.name === 'AbortError') {
				error = '';
			} else {
				error = err instanceof Error ? err.message : 'Download failed';
			}
		} finally {
			busy = false;
			statusText = '';
			abortController = null;
		}
	}

	function cancelDownload() {
		abortController?.abort();
	}

	const overallPercent = $derived(
		totalSelected > 0 ? Math.min(100, Math.round((currentIndex / totalSelected) * 100)) : 0
	);
</script>

<Card class="w-full max-w-none p-4 sm:p-6">
	<div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
		<div class="min-w-0">
			<div class="flex flex-wrap items-center gap-2">
				<Badge color="blue">{info.id === 'bulk' ? 'Multiple links' : 'Playlist'}</Badge>
				<Badge color="gray">{entries.length} {entries.length === 1 ? 'video' : 'videos'}</Badge>
				{#if resolving}
					<Badge color="indigo" class="gap-1">
						<Spinner size="4" />
						<span>Loading titles...</span>
					</Badge>
				{/if}
			</div>
			<h2 class="mt-1.5 text-lg font-semibold break-words text-gray-900 dark:text-white">
				{info.title || 'Untitled Playlist'}
			</h2>
			{#if info.uploader}
				<p class="mt-0.5 text-sm text-gray-500 dark:text-gray-400">{info.uploader}</p>
			{/if}
		</div>

		<div class="flex shrink-0 gap-2">
			<Button size="xs" color="alternative" disabled={busy} onclick={selectAll}>Select all</Button>
			<Button size="xs" color="alternative" disabled={busy} onclick={selectNone}>
				Select none
			</Button>
		</div>
	</div>

	<div class="mt-4 space-y-4">
		<div class="grid grid-cols-2 gap-2">
			<Button
				color={mode === 'video' ? 'primary' : 'alternative'}
				class="w-full gap-2 py-2.5"
				disabled={busy}
				onclick={() => (mode = 'video')}
			>
				<VideoCameraOutline class="h-4 w-4" />
				<span>{advanced ? 'Video (MP4)' : 'Video'}</span>
			</Button>
			<Button
				color={mode === 'audio' ? 'primary' : 'alternative'}
				class="w-full gap-2 py-2.5"
				disabled={busy}
				onclick={() => (mode = 'audio')}
			>
				<MusicOutline class="h-4 w-4" />
				<span>{advanced ? 'Audio (MP3)' : 'Audio'}</span>
			</Button>
		</div>

		{#if mode === 'video'}
			<div>
				<label
					for="playlist-quality"
					class="mb-1.5 block text-sm font-medium text-gray-700 dark:text-gray-300"
				>
					Quality
				</label>
				<Select
					id="playlist-quality"
					items={qualityOptions}
					bind:value={maxHeight}
					disabled={busy}
				/>
			</div>
		{/if}

		<div
			class="max-h-[48vh] divide-y divide-gray-200 overflow-y-auto rounded-lg border border-gray-200 dark:divide-gray-700 dark:border-gray-700"
		>
			{#each entries as entry (entry.id)}
				<label
					class="flex cursor-pointer items-center gap-3 p-3 transition-colors hover:bg-gray-50 dark:hover:bg-gray-800/60"
				>
					<Checkbox
						checked={!deselectedIds.has(entry.id)}
						disabled={busy}
						onchange={() => toggleEntry(entry.id)}
					/>
					{#if entry.thumbnail}
						<img
							src={entry.thumbnail}
							alt=""
							class="hidden aspect-video w-16 shrink-0 rounded object-cover sm:block"
							loading="lazy"
						/>
					{/if}
					<div class="min-w-0 flex-1">
						<p class="truncate text-sm font-medium text-gray-900 dark:text-white">
							{entry.title}
						</p>
						{#if entry.duration}
							<p class="text-xs text-gray-500 dark:text-gray-400">
								{formatDuration(entry.duration)}
							</p>
						{/if}
					</div>
					{#if (statuses[entry.id] ?? 'idle') !== 'idle'}
						<Badge color={badgeColor(statuses[entry.id] ?? 'idle')} class="shrink-0 capitalize">
							{statusLabel(statuses[entry.id] ?? 'idle')}
						</Badge>
					{/if}
				</label>
			{/each}
		</div>

		{#if error}
			<Alert color="red" class="break-words">{error}</Alert>
		{/if}

		{#if busy}
			<div class="space-y-2 rounded-lg bg-gray-100 p-3 dark:bg-gray-800">
				<div class="flex items-center justify-between gap-2 text-sm">
					<span class="flex min-w-0 items-center gap-2 truncate text-gray-800 dark:text-gray-200">
						<Spinner size="4" class="shrink-0" />
						<span class="truncate">{statusText}</span>
					</span>
					<span class="shrink-0 text-xs font-semibold text-gray-600 dark:text-gray-300">
						{currentIndex}/{totalSelected}
					</span>
				</div>
				<Progressbar progress={String(overallPercent)} />
			</div>
		{/if}

		<div class="flex flex-col gap-2 sm:flex-row">
			<Button
				color="primary"
				size="lg"
				class="w-full gap-2"
				disabled={busy || selectedEntries.length === 0}
				onclick={startZipDownload}
			>
				<DownloadOutline class="h-5 w-5" />
				<span>
					Download {selectedEntries.length}
					{selectedEntries.length === 1 ? 'file' : 'files'} (ZIP)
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
