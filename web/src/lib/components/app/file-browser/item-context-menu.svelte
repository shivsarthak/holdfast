<script lang="ts">
	import * as ContextMenu from '$lib/components/ui/context-menu';
	import { api, type Folder, type ListedFile } from '$lib/api';
	import type { Snippet } from 'svelte';
	import PencilIcon from '@lucide/svelte/icons/pencil';
	import Link2Icon from '@lucide/svelte/icons/link-2';
	import FolderInputIcon from '@lucide/svelte/icons/folder-input';
	import FolderOpenIcon from '@lucide/svelte/icons/folder-open';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import InfoIcon from '@lucide/svelte/icons/info';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import CopyPlusIcon from '@lucide/svelte/icons/copy-plus';
	import DownloadIcon from '@lucide/svelte/icons/download';
	import Trash2Icon from '@lucide/svelte/icons/trash-2';

	// Right-click menu for a file or folder, wrapping whatever element the caller
	// renders as the trigger (the `children` snippet receives the trigger props to
	// spread on its root element). Mirrors the kebab menu (item-menu.svelte): the
	// choices only *request* operations — dialogs and API calls live at the page
	// level. `onOpen` is the item's primary action (open folder / preview file)
	// so the menu always leads with it.
	let {
		item,
		onOpen,
		onDetails,
		onShare,
		onRename,
		onMove,
		onCopy,
		onDuplicate,
		onDelete,
		children
	}: {
		item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder };
		/** Primary action: open the folder, or open the file's preview. */
		onOpen?: () => void;
		/** Files only: open the details panel (secondary to Preview). */
		onDetails?: () => void;
		onShare?: () => void;
		onRename?: () => void;
		onMove?: () => void;
		onCopy?: () => void;
		onDuplicate?: () => void;
		onDelete?: () => void;
		children: Snippet<[Record<string, unknown>]>;
	} = $props();
</script>

<ContextMenu.Root>
	<ContextMenu.Trigger>
		{#snippet child({ props })}
			{@render children(props)}
		{/snippet}
	</ContextMenu.Trigger>
	<ContextMenu.Content class="w-48 rounded-[11px] shadow-lg">
		{#if onOpen || (item.type === 'file' && onDetails)}
			<ContextMenu.Group>
				{#if onOpen}
					<ContextMenu.Item onSelect={onOpen}>
						{#if item.type === 'folder'}
							<FolderOpenIcon data-icon="inline-start" />
							Open
						{:else}
							<EyeIcon data-icon="inline-start" />
							Preview
						{/if}
					</ContextMenu.Item>
				{/if}
				{#if item.type === 'file' && onDetails}
					<ContextMenu.Item onSelect={onDetails}>
						<InfoIcon data-icon="inline-start" />
						Show details
					</ContextMenu.Item>
				{/if}
			</ContextMenu.Group>
			<ContextMenu.Separator />
		{/if}
		{#if onShare}
			<ContextMenu.Group>
				<ContextMenu.Item onSelect={onShare}>
					<Link2Icon data-icon="inline-start" />
					Share link
				</ContextMenu.Item>
			</ContextMenu.Group>
			<ContextMenu.Separator />
		{/if}
		{#if onRename || onMove}
			<ContextMenu.Group>
				{#if onRename}
					<ContextMenu.Item onSelect={onRename}>
						<PencilIcon data-icon="inline-start" />
						Rename
					</ContextMenu.Item>
				{/if}
				{#if onMove}
					<ContextMenu.Item onSelect={onMove}>
						<FolderInputIcon data-icon="inline-start" />
						Move to…
					</ContextMenu.Item>
				{/if}
				{#if item.type === 'file'}
					{#if onDuplicate}
						<ContextMenu.Item onSelect={onDuplicate}>
							<CopyPlusIcon data-icon="inline-start" />
							Duplicate
						</ContextMenu.Item>
					{/if}
					{#if onCopy}
						<ContextMenu.Item onSelect={onCopy}>
							<CopyIcon data-icon="inline-start" />
							Copy to…
						</ContextMenu.Item>
					{/if}
				{/if}
			</ContextMenu.Group>
		{/if}
		{#if item.type === 'file'}
			{@const downloadHref = api.fileDownloadUrl(item.file.id)}
			<ContextMenu.Separator />
			<ContextMenu.Group>
				<ContextMenu.Item>
					{#snippet child({ props })}
						<a href={downloadHref} download {...props}>
							<DownloadIcon data-icon="inline-start" />
							Download
						</a>
					{/snippet}
				</ContextMenu.Item>
			</ContextMenu.Group>
		{/if}
		{#if onDelete}
			<ContextMenu.Separator />
			<ContextMenu.Group>
				<!-- Not destructive-red: trashing is undoable (toast Undo + the Trash
				     page). Red stays reserved for permanent actions like Empty Trash. -->
				<ContextMenu.Item onSelect={onDelete}>
					<Trash2Icon data-icon="inline-start" />
					Move to Trash
				</ContextMenu.Item>
			</ContextMenu.Group>
		{/if}
	</ContextMenu.Content>
</ContextMenu.Root>
