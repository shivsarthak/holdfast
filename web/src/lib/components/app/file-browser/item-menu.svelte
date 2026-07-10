<script lang="ts">
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import { cn } from '$lib/utils';
	import { Button } from '$lib/components/ui/button';
	import { api, type Folder, type ListedFile } from '$lib/api';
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
	import MoreHorizontalIcon from '@lucide/svelte/icons/more-horizontal';

	// Per-item actions kebab, shared by grid tiles and list rows. Menu choices
	// only *request* operations — the dialogs and API calls live at the page
	// level so one instance serves every item (and survives the row unmounting
	// after a successful operation, like the admin table's delete confirm).
	// Copy is deliberately file-only in the UI; folders move, files also copy.
	//
	// The kebab and the right-click menu (item-context-menu.svelte) are the same
	// menu with two triggers — on touch there is no right-click, so anything the
	// context menu offers must be reachable here too.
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
		class: className
	}: {
		item: { type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder };
		/** Primary action: open the folder, or open the file's preview. */
		onOpen?: () => void;
		/** Files only: open the details panel (secondary to Preview). */
		onDetails?: () => void;
		onShare?: () => void;
		onRename: () => void;
		onMove: () => void;
		onCopy?: () => void;
		onDuplicate?: () => void;
		onDelete: () => void;
		class?: string;
	} = $props();

	const name = $derived(item.type === 'file' ? item.file.name : item.folder.name);
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger>
		{#snippet child({ props })}
			<Button
				variant="ghost"
				size="icon-sm"
				class={cn('text-muted-foreground', className)}
				aria-label="Actions for {name}"
				{...props}
			>
				<MoreHorizontalIcon />
			</Button>
		{/snippet}
	</DropdownMenu.Trigger>
	<DropdownMenu.Content align="end" class="w-44 rounded-[11px] shadow-lg">
		{#if onOpen || (item.type === 'file' && onDetails)}
			<DropdownMenu.Group>
				{#if onOpen}
					<DropdownMenu.Item onSelect={onOpen}>
						{#if item.type === 'folder'}
							<FolderOpenIcon data-icon="inline-start" />
							Open
						{:else}
							<EyeIcon data-icon="inline-start" />
							Preview
						{/if}
					</DropdownMenu.Item>
				{/if}
				{#if item.type === 'file' && onDetails}
					<DropdownMenu.Item onSelect={onDetails}>
						<InfoIcon data-icon="inline-start" />
						Show details
					</DropdownMenu.Item>
				{/if}
			</DropdownMenu.Group>
			<DropdownMenu.Separator />
		{/if}
		{#if onShare}
			<DropdownMenu.Group>
				<DropdownMenu.Item onSelect={onShare}>
					<Link2Icon data-icon="inline-start" />
					Share link
				</DropdownMenu.Item>
			</DropdownMenu.Group>
			<DropdownMenu.Separator />
		{/if}
		<DropdownMenu.Group>
			<DropdownMenu.Item onSelect={onRename}>
				<PencilIcon data-icon="inline-start" />
				Rename
			</DropdownMenu.Item>
			<DropdownMenu.Item onSelect={onMove}>
				<FolderInputIcon data-icon="inline-start" />
				Move to…
			</DropdownMenu.Item>
			{#if item.type === 'file'}
				{#if onDuplicate}
					<DropdownMenu.Item onSelect={onDuplicate}>
						<CopyPlusIcon data-icon="inline-start" />
						Duplicate
					</DropdownMenu.Item>
				{/if}
				{#if onCopy}
					<DropdownMenu.Item onSelect={onCopy}>
						<CopyIcon data-icon="inline-start" />
						Copy to…
					</DropdownMenu.Item>
				{/if}
			{/if}
		</DropdownMenu.Group>
		{#if item.type === 'file'}
			{@const downloadHref = api.fileDownloadUrl(item.file.id)}
			<DropdownMenu.Separator />
			<DropdownMenu.Group>
				<DropdownMenu.Item>
					{#snippet child({ props })}
						<a href={downloadHref} download {...props}>
							<DownloadIcon data-icon="inline-start" />
							Download
						</a>
					{/snippet}
				</DropdownMenu.Item>
			</DropdownMenu.Group>
		{/if}
		<DropdownMenu.Separator />
		<DropdownMenu.Group>
			<!-- Not destructive-red: trashing is undoable (toast Undo + the Trash
			     page). Red stays reserved for permanent actions like Empty Trash. -->
			<DropdownMenu.Item onSelect={onDelete}>
				<Trash2Icon data-icon="inline-start" />
				Move to Trash
			</DropdownMenu.Item>
		</DropdownMenu.Group>
	</DropdownMenu.Content>
</DropdownMenu.Root>
