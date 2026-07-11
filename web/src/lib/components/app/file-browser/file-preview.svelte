<script lang="ts">
	import { Dialog } from 'bits-ui';
	import { api, type ListedFile } from '$lib/api';
	import { cn } from '$lib/utils';
	import { fileKind } from './file-kind';
	import { formatBytes } from '$lib/format';
	import XIcon from '@lucide/svelte/icons/x';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import Link2Icon from '@lucide/svelte/icons/link-2';
	import ChevronLeftIcon from '@lucide/svelte/icons/chevron-left';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';

	// Full-screen file viewer — the file's primary "open". Images, video, audio,
	// and PDF render inline (the download endpoint serves them with an inline
	// disposition); every other kind gets the same shell with its type icon and
	// an honest "no preview" line, so the open gesture never dead-ends. ‹ › and
	// arrow keys walk the current folder's files in the page's sort order.
	// Built on the Dialog primitive for the focus trap, Escape, and aria wiring.
	let {
		file = $bindable(null),
		files = [],
		onShare,
		urls = {
			download: (f) => api.fileDownloadUrl(f.id),
			inline: (f) => api.fileInlineUrl(f.id)
		}
	}: {
		/** The file being viewed; null closes the viewer. */
		file: ListedFile | null;
		/** The viewer walks these (the folder's files, in view order). */
		files?: ListedFile[];
		onShare?: (file: ListedFile) => void;
		/** URL builders — default to the session-authenticated endpoints; the
		 * public share page swaps in its token-scoped ones. `inline` returning
		 * null disables in-place rendering for that file (it falls back to the
		 * download-to-open shell), matching what the backend will refuse to
		 * serve inline anyway (e.g. SVGs, which are never served inline). */
		urls?: {
			download: (file: ListedFile) => string;
			inline: (file: ListedFile) => string | null;
		};
	} = $props();

	const kind = $derived(file ? fileKind(file.content_type) : null);
	const inlineSrc = $derived(file ? urls.inline(file) : null);
	const media = $derived.by(() => {
		if (!file || inlineSrc === null) return 'other';
		const type = file.content_type.split(';', 1)[0].trim().toLowerCase();
		if (type.startsWith('image/')) return 'image';
		if (type.startsWith('video/')) return 'video';
		if (type.startsWith('audio/')) return 'audio';
		if (type === 'application/pdf') return 'pdf';
		return 'other';
	});

	const index = $derived.by(() => {
		const current = file;
		return current ? files.findIndex((f) => f.id === current.id) : -1;
	});
	const hasPrev = $derived(index > 0);
	const hasNext = $derived(index >= 0 && index < files.length - 1);

	function step(delta: number) {
		const target = files[index + delta];
		if (target) file = target;
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'ArrowLeft' && hasPrev) {
			event.preventDefault();
			step(-1);
		} else if (event.key === 'ArrowRight' && hasNext) {
			event.preventDefault();
			step(1);
		}
	}

	let imageLoaded = $state(false);

	const navBtnCls =
		'flex size-10 items-center justify-center rounded-full border border-white/15 bg-white/10 text-white/90 transition-colors hover:bg-white/20 focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none disabled:pointer-events-none disabled:opacity-30';
	const actionBtnCls =
		'flex h-9 items-center gap-2 rounded-lg border border-white/15 bg-white/10 px-3 text-[13px] font-medium text-white/90 transition-colors hover:bg-white/20 focus-visible:ring-2 focus-visible:ring-white/60 focus-visible:outline-none';
</script>

<Dialog.Root
	open={file !== null}
	onOpenChange={(open) => {
		if (!open) file = null;
	}}
>
	<Dialog.Portal>
		<Dialog.Overlay
			class="data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0 fixed inset-0 z-50 bg-black/85 duration-150 motion-reduce:animate-none"
		/>
		{#if file && kind}
			<Dialog.Content
				class="data-open:animate-in data-open:fade-in-0 data-closed:animate-out data-closed:fade-out-0 fixed inset-0 z-50 flex flex-col duration-150 outline-none motion-reduce:animate-none"
				onkeydown={onKeydown}
			>
				<!-- Header: identity on the left, actions on the right. -->
				<div class="flex shrink-0 items-center gap-3 p-4 md:px-6">
					<div class="flex min-w-0 flex-col gap-0.5">
						<Dialog.Title class="truncate text-[14px] font-semibold text-white" title={file.name}>
							{file.name}
						</Dialog.Title>
						<Dialog.Description class="font-mono text-[11.5px] text-white/60">
							{formatBytes(file.size_bytes)} · {kind.label}{#if files.length > 1}
								&nbsp;· {index + 1} of {files.length}{/if}
						</Dialog.Description>
					</div>
					<div class="ms-auto flex shrink-0 items-center gap-2">
						{#if onShare}
							<button type="button" class={actionBtnCls} onclick={() => file && onShare(file)}>
								<Link2Icon class="size-[15px]" />
								<span class="max-sm:sr-only">Share link</span>
							</button>
						{/if}
						<a href={urls.download(file)} download class={actionBtnCls}>
							<DownloadIcon class="size-[15px]" />
							<span class="max-sm:sr-only">Download</span>
						</a>
						<Dialog.Close class={cn(navBtnCls, 'size-9 rounded-lg')} aria-label="Close (Esc)">
							<XIcon class="size-[17px]" />
						</Dialog.Close>
					</div>
				</div>

				<!-- Stage: the file itself, centered. Keyed so per-file state resets. -->
				<div class="relative flex min-h-0 flex-1 items-center justify-center px-4 pb-4 md:px-20">
					{#key file.id}
						{#if media === 'image'}
							<img
								src={inlineSrc}
								alt={file.name}
								class={cn(
									'max-h-full max-w-full rounded-md object-contain transition-opacity duration-200 motion-reduce:transition-none',
									!imageLoaded && 'opacity-0'
								)}
								onload={() => (imageLoaded = true)}
								onloadstart={() => (imageLoaded = false)}
							/>
						{:else if media === 'video'}
							<!-- svelte-ignore a11y_media_has_caption -->
							<video src={inlineSrc} controls class="max-h-full max-w-full rounded-md"></video>
						{:else if media === 'audio'}
							<div class="flex w-full max-w-md flex-col items-center gap-6">
								<kind.icon class="size-12 text-white/70" />
								<audio src={inlineSrc} controls class="w-full"></audio>
							</div>
						{:else if media === 'pdf'}
							<iframe
								src={inlineSrc}
								title={file.name}
								class="h-full w-full rounded-md border border-white/10 bg-white"
							></iframe>
						{:else}
							<div class="flex flex-col items-center gap-4 text-center">
								<kind.icon class="size-12 text-white/70" />
								<div class="flex flex-col gap-1">
									<p class="text-[14px] font-medium text-white">
										No preview for {kind.label.toLowerCase()} files
									</p>
									<p class="text-[12.5px] text-white/60">Download it to open it on your machine.</p>
								</div>
								<a href={urls.download(file)} download class={actionBtnCls}>
									<DownloadIcon class="size-[15px]" />
									Download
								</a>
							</div>
						{/if}
					{/key}

					{#if files.length > 1}
						<div class="absolute inset-y-0 left-3 flex items-center md:left-5">
							<button
								type="button"
								class={navBtnCls}
								disabled={!hasPrev}
								aria-label="Previous file"
								onclick={() => step(-1)}
							>
								<ChevronLeftIcon class="size-5" />
							</button>
						</div>
						<div class="absolute inset-y-0 right-3 flex items-center md:right-5">
							<button
								type="button"
								class={navBtnCls}
								disabled={!hasNext}
								aria-label="Next file"
								onclick={() => step(1)}
							>
								<ChevronRightIcon class="size-5" />
							</button>
						</div>
					{/if}
				</div>
			</Dialog.Content>
		{/if}
	</Dialog.Portal>
</Dialog.Root>
