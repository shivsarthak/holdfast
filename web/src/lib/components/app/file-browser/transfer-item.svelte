<script lang="ts">
	import type { UploadItem } from '$lib/stores/uploads.svelte';
	import { cn } from '$lib/utils';
	import { fileKind } from './file-kind';
	import { formatBytes } from '$lib/format';
	import { Button } from '$lib/components/ui/button';
	import { Progress } from '$lib/components/ui/progress';
	import { Spinner } from '$lib/components/ui/spinner';
	import PauseIcon from '@lucide/svelte/icons/pause';
	import PlayIcon from '@lucide/svelte/icons/play';
	import XIcon from '@lucide/svelte/icons/x';
	import RotateCwIcon from '@lucide/svelte/icons/rotate-cw';
	import CheckIcon from '@lucide/svelte/icons/check';
	import TriangleAlertIcon from '@lucide/svelte/icons/triangle-alert';

	// One row of the transfer tray: a genuinely stateful widget showing a single
	// upload's progress and the right control for its state. Purely presentational
	// — it takes an UploadItem and callbacks, holds no upload logic — so its every
	// state is directly testable (see transfer-item.test.ts).
	let {
		item,
		onpause,
		onresume,
		oncancel,
		onretry
	}: {
		item: UploadItem;
		onpause: (id: string) => void;
		onresume: (id: string) => void;
		oncancel: (id: string) => void;
		onretry: (id: string) => void;
	} = $props();

	const kind = $derived(fileKind(item.contentType));
	const Icon = $derived(kind.icon);

	// A zero-byte upload is 100% the instant it starts (there are no bytes to
	// send); otherwise it's the confirmed fraction, clamped so a late offset
	// correction can't overshoot.
	const percent = $derived(
		item.status === 'done'
			? 100
			: item.size === 0
				? item.status === 'queued'
					? 0
					: 100
				: Math.min(100, Math.round((item.uploaded / item.size) * 100))
	);

	// The status line pairs an icon/text with color so state never rests on hue
	// alone (PRODUCT.md: never rely on color alone).
	const statusLabel = $derived.by(() => {
		switch (item.status) {
			case 'queued':
				return 'Waiting…';
			case 'uploading':
				return `${formatBytes(item.uploaded)} of ${formatBytes(item.size)}`;
			case 'paused':
				return `Paused · ${percent}%`;
			case 'done':
				return 'Uploaded';
			case 'error':
				return item.error ?? 'Upload failed';
			case 'canceled':
				return 'Canceled';
		}
	});
</script>

<div class="flex items-center gap-3 px-3 py-2.5" data-status={item.status}>
	<span
		class={cn(
			'text-muted-foreground flex size-8 shrink-0 items-center justify-center',
			item.status === 'done' && 'text-primary',
			item.status === 'error' && 'text-destructive'
		)}
	>
		{#if item.status === 'done'}
			<CheckIcon class="size-4" />
		{:else if item.status === 'error'}
			<TriangleAlertIcon class="size-4" />
		{:else if item.status === 'queued'}
			<!-- A waiting upload reads as pending, not stalled. -->
			<Spinner class="size-4" />
		{:else}
			<Icon class="size-4" />
		{/if}
	</span>

	<div class="min-w-0 flex-1">
		<p class="truncate text-sm font-medium" title={item.name}>{item.name}</p>
		<p
			class={cn(
				'truncate font-mono text-[10.5px]',
				item.status === 'error' ? 'text-destructive' : 'text-muted-foreground'
			)}
		>
			{statusLabel}
		</p>

		{#if item.status !== 'done' && item.status !== 'error'}
			<Progress
				value={percent}
				class={cn(
					'mt-1.5 h-1',
					item.status === 'paused' && '**:data-[slot=progress-indicator]:bg-muted-foreground'
				)}
				aria-label="Upload progress for {item.name}"
			/>
		{/if}
	</div>

	<div class="flex shrink-0 items-center gap-0.5">
		{#if item.status === 'uploading' || item.status === 'queued'}
			<Button
				variant="ghost"
				size="icon-sm"
				onclick={() => onpause(item.id)}
				aria-label="Pause upload of {item.name}"
			>
				<PauseIcon />
			</Button>
		{:else if item.status === 'paused'}
			<Button
				variant="ghost"
				size="icon-sm"
				onclick={() => onresume(item.id)}
				aria-label="Resume upload of {item.name}"
			>
				<PlayIcon />
			</Button>
		{:else if item.status === 'error'}
			<Button
				variant="ghost"
				size="icon-sm"
				onclick={() => onretry(item.id)}
				aria-label="Retry upload of {item.name}"
			>
				<RotateCwIcon />
			</Button>
		{/if}

		{#if item.status !== 'done'}
			<Button
				variant="ghost"
				size="icon-sm"
				class="text-muted-foreground"
				onclick={() => oncancel(item.id)}
				aria-label="Cancel upload of {item.name}"
			>
				<XIcon />
			</Button>
		{/if}
	</div>
</div>
