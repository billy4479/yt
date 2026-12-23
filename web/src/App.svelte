<script lang="ts">
	import { Alert, Button, DarkMode, Input, Spinner } from 'flowbite-svelte';
	import { SearchOutline } from 'flowbite-svelte-icons';
	import PlaylistCard from './components/PlaylistCard.svelte';
	import VideoCard from './components/VideoCard.svelte';
	import { inspectUrl } from './lib/api';
	import type { InfoResponse } from './lib/types';

	let url = $state('');
	let loading = $state(false);
	let error = $state('');
	let info = $state.raw<InfoResponse | null>(null);
	let inspectAbort: AbortController | null = null;

	async function handleSubmit(e: SubmitEvent) {
		e.preventDefault();
		const trimmed = url.trim();
		if (!trimmed) return;

		inspectAbort?.abort();
		inspectAbort = new AbortController();

		loading = true;
		error = '';
		info = null;

		try {
			info = await inspectUrl(trimmed, inspectAbort.signal);
		} catch (err) {
			if (!(err instanceof DOMException && err.name === 'AbortError')) {
				error = err instanceof Error ? err.message : 'Failed to inspect URL';
			}
		} finally {
			loading = false;
		}
	}
</script>

<div class="min-h-svh bg-gray-50 dark:bg-gray-950">
	<header
		class="sticky top-0 z-10 border-b border-gray-200 bg-white/90 backdrop-blur dark:border-gray-800 dark:bg-gray-900/90"
	>
		<div class="mx-auto flex max-w-2xl items-center justify-between px-4 py-3">
			<div class="flex items-center gap-2">
				<span
					class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-primary-600 text-sm font-bold text-white"
				>
					yt
				</span>
				<h1 class="text-base font-semibold text-gray-900 dark:text-white">yt-dlp</h1>
			</div>
			<DarkMode
				class="rounded-lg p-2 text-gray-500 hover:bg-gray-100 dark:text-gray-400 dark:hover:bg-gray-800"
			/>
		</div>
	</header>

	<main class="mx-auto max-w-2xl space-y-5 px-4 py-5 sm:py-8">
		<form onsubmit={handleSubmit} class="flex flex-col gap-2 sm:flex-row">
			<Input
				type="url"
				inputmode="url"
				autocomplete="off"
				placeholder="Paste a video or playlist URL..."
				bind:value={url}
				disabled={loading}
				size="lg"
				class="min-w-0 flex-1"
				required
			/>
			<Button
				type="submit"
				color="primary"
				size="lg"
				class="w-full gap-2 sm:w-auto"
				disabled={loading}
			>
				{#if loading}
					<Spinner size="4" />
					<span>Inspecting...</span>
				{:else}
					<SearchOutline class="h-4 w-4" />
					<span>Inspect</span>
				{/if}
			</Button>
		</form>

		{#if error}
			<Alert color="red" class="break-words">{error}</Alert>
		{/if}

		{#if info}
			{#if info.type === 'playlist'}
				<PlaylistCard {info} />
			{:else}
				<VideoCard {info} />
			{/if}
		{:else if !loading && !error}
			<div
				class="rounded-xl border border-dashed border-gray-300 px-6 py-12 text-center text-sm text-gray-500 dark:border-gray-700 dark:text-gray-400"
			>
				Paste a YouTube or yt-dlp supported URL above to stream and mux directly in your browser.
			</div>
		{/if}
	</main>
</div>
