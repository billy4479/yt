<script lang="ts">
	import { Alert, Button, Spinner, Textarea } from 'flowbite-svelte';
	import { SearchOutline } from 'flowbite-svelte-icons';
	import PlaylistCard from './components/PlaylistCard.svelte';
	import VideoCard from './components/VideoCard.svelte';
	import { inspectUrl } from './lib/api';
	import { extractUrls } from './lib/format';
	import type { InfoResponse, PlaylistEntry } from './lib/types';

	let input = $state('');
	let loading = $state(false);
	let resolvingBulk = $state(false);
	let error = $state('');
	let info = $state.raw<InfoResponse | null>(null);
	let inspectAbort: AbortController | null = null;

	const parsedUrls = $derived(extractUrls(input));

	async function resolveBulkMetadata(urls: string[], signal: AbortSignal) {
		resolvingBulk = true;
		const concurrency = 3;
		let cursor = 0;

		const worker = async () => {
			while (cursor < urls.length) {
				if (signal.aborted) return;
				const targetUrl = urls[cursor++];
				try {
					const itemInfo = await inspectUrl(targetUrl, signal);
					if (signal.aborted || !info || info.id !== 'bulk') return;

					const currentEntries = info.entries ?? [];
					let nextEntries: PlaylistEntry[];

					if (itemInfo.type === 'playlist' && (itemInfo.entries?.length ?? 0) > 0) {
						// Expand playlist URL inline, deduplicating by entry id.
						const existingIds = new Set(currentEntries.map((e) => e.id));
						const expanded = (itemInfo.entries ?? []).filter((e) => !existingIds.has(e.id));
						nextEntries = currentEntries.flatMap((e) => (e.id === targetUrl ? expanded : [e]));
					} else {
						nextEntries = currentEntries.map((e) =>
							e.id === targetUrl
								? {
										...e,
										title: itemInfo.title || e.title,
										duration: itemInfo.duration,
										thumbnail: itemInfo.thumbnail,
										url: itemInfo.url || e.url
									}
								: e
						);
					}

					info = { ...info, entries: nextEntries };
				} catch {
					// Keep the raw URL entry so the user can still try or uncheck it.
				}
			}
		};

		try {
			await Promise.all(Array.from({ length: Math.min(concurrency, urls.length) }, worker));
		} finally {
			if (!signal.aborted) {
				resolvingBulk = false;
			}
		}
	}

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		const urls = parsedUrls;
		if (urls.length === 0) {
			error = 'Paste one or more valid http(s) URLs.';
			return;
		}

		inspectAbort?.abort();
		const controller = new AbortController();
		inspectAbort = controller;

		error = '';
		resolvingBulk = false;

		if (urls.length === 1) {
			loading = true;
			info = null;
			try {
				info = await inspectUrl(urls[0], controller.signal);
			} catch (err) {
				if (!(err instanceof DOMException && err.name === 'AbortError')) {
					error = err instanceof Error ? err.message : 'Failed to inspect URL';
				}
			} finally {
				loading = false;
			}
			return;
		}

		// Multiple URLs: show the batch queue immediately and resolve titles in the background.
		info = {
			type: 'playlist',
			id: 'bulk',
			title: `Bulk Download (${urls.length} URLs)`,
			url: urls[0],
			entries: urls.map((u) => ({
				id: u,
				title: u,
				url: u
			}))
		};
		void resolveBulkMetadata(urls, controller.signal);
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey && parsedUrls.length <= 1 && !input.includes('\n')) {
			e.preventDefault();
			const form = (e.currentTarget as HTMLElement).closest('form');
			form?.requestSubmit();
		}
	}
</script>

<div class="min-h-svh bg-gray-50 dark:bg-gray-950">
	<main class="mx-auto max-w-2xl space-y-5 px-4 py-5 sm:py-10">
		<form onsubmit={handleSubmit} class="space-y-2.5">
			<Textarea
				rows={parsedUrls.length > 1 || input.includes('\n') ? 4 : 2}
				placeholder="Paste a video, playlist, or multiple URLs (one per line)..."
				bind:value={input}
				disabled={loading}
				onkeydown={handleKeydown}
				class="w-full text-base"
			/>
			<div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
				<p class="text-xs text-gray-500 dark:text-gray-400">
					{#if parsedUrls.length > 1}
						{parsedUrls.length} URLs detected, will download as a single ZIP.
					{:else}
						Supports single videos, playlists, or multiple pasted URLs.
					{/if}
				</p>
				<Button
					type="submit"
					color="primary"
					size="lg"
					class="w-full gap-2 sm:w-auto"
					disabled={loading || parsedUrls.length === 0}
				>
					{#if loading}
						<Spinner size="4" />
						<span>Inspecting...</span>
					{:else}
						<SearchOutline class="h-4 w-4" />
						<span>{parsedUrls.length > 1 ? `Load ${parsedUrls.length} URLs` : 'Inspect'}</span>
					{/if}
				</Button>
			</div>
		</form>

		{#if error}
			<Alert color="red" class="break-words">{error}</Alert>
		{/if}

		{#if info}
			{#if info.type === 'playlist'}
				<PlaylistCard {info} resolving={resolvingBulk} />
			{:else}
				<VideoCard {info} />
			{/if}
		{:else if !loading && !error}
			<div
				class="rounded-xl border border-dashed border-gray-300 px-6 py-12 text-center text-sm text-gray-500 dark:border-gray-700 dark:text-gray-400"
			>
				Paste one or more YouTube or yt-dlp supported URLs above to stream and mux directly in your
				browser.
			</div>
		{/if}
	</main>
</div>
