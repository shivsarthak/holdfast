<script lang="ts">
	import { api, type ListedFile } from '$lib/api';
	import { cn } from '$lib/utils';
	import { fileKind } from './file-kind';
	import ImageIcon from '@lucide/svelte/icons/image';
	import PlayIcon from '@lucide/svelte/icons/play';

	// The preview area of a grid tile. Previewable kinds (image, video, PDF —
	// `fileKind.previewable`) ask the backend for a real raster thumbnail; the
	// design's placeholder renders underneath as the loading and error state —
	// a blue gradient with a white glyph for images, the same gradient shifted
	// to hue 290 with a play glyph for video, and a quiet `bg-secondary` type
	// icon for PDFs and everything else. Non-previewable kinds never fetch
	// (the backend would only 404).
	// Parent grids key each tile by file id, so this component's state resets
	// when the tile is reused.
	// `src` overrides the session-authenticated preview URL — the public share
	// page passes its token-scoped preview endpoint instead.
	let { file, src }: { file: ListedFile; src?: string } = $props();

	const previewSrc = $derived(src ?? api.filePreviewUrl(file.id));
	const kind = $derived(fileKind(file.content_type));
	let failed = $state(false);
	let loaded = $state(false);

	const Icon = $derived(kind.icon);
	const media = $derived(
		file.content_type.startsWith('image/')
			? 'image'
			: file.content_type.startsWith('video/')
				? 'video'
				: 'other'
	);
</script>

<div
	class={cn(
		'relative flex h-full w-full items-center justify-center overflow-hidden',
		media === 'image' &&
			'[background:linear-gradient(140deg,oklch(.78_.08_250),oklch(.6_.12_250))]',
		media === 'video' &&
			'[background:linear-gradient(140deg,oklch(.78_.08_290),oklch(.6_.12_290))]',
		media === 'other' && 'bg-secondary'
	)}
>
	{#if kind.previewable && !failed}
		<img
			src={previewSrc}
			alt=""
			data-testid="file-thumbnail"
			loading="lazy"
			decoding="async"
			class="h-full w-full object-cover transition-opacity duration-300 ease-out motion-reduce:transition-none"
			class:opacity-0={!loaded}
			onload={() => (loaded = true)}
			onerror={() => (failed = true)}
		/>
	{/if}
	{#if !kind.previewable || failed || !loaded}
		<div class="absolute inset-0 flex items-center justify-center">
			{#if media === 'image'}
				<ImageIcon class="size-[26px] text-white/90" />
			{:else if media === 'video'}
				<PlayIcon class="size-[26px] fill-white/90 text-white/90" />
			{:else}
				<Icon class="text-muted-foreground size-[26px]" />
			{/if}
		</div>
	{/if}
</div>
