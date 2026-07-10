<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog';
	import * as Field from '$lib/components/ui/field';
	import { cn } from '$lib/utils';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, type Folder } from '$lib/api';
	import { toast } from 'svelte-sonner';
	import FolderPlusIcon from '@lucide/svelte/icons/folder-plus';

	// Create-folder affordance: the standard dialog (not a bespoke modal), with a
	// single validated field. On success it reports the new folder to the parent
	// so the listing can update, then closes and resets. The button is disabled
	// until there is a destination folder to create in.
	let {
		parentId,
		oncreated,
		label = 'responsive',
		class: className
	}: {
		parentId: string | null;
		oncreated: (folder: Folder) => void;
		/** 'responsive' collapses the label to the icon below `sm`; 'always' keeps it. */
		label?: 'responsive' | 'always';
		/** Extra classes for the trigger button (e.g. the empty state's taller size). */
		class?: string;
	} = $props();

	let open = $state(false);
	let name = $state('');
	let submitting = $state(false);
	let formError = $state<string | null>(null);

	function onOpenChange(next: boolean) {
		open = next;
		// Clear transient form state each time the dialog opens.
		if (next) {
			name = '';
			formError = null;
		}
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		const trimmed = name.trim();
		if (!trimmed || submitting || !parentId) return;

		submitting = true;
		formError = null;
		try {
			const { folder } = await api.createFolder(parentId, trimmed);
			oncreated(folder);
			toast.success(`Folder “${folder.name}” created.`);
			open = false;
		} catch (error) {
			formError = error instanceof Error ? error.message : 'Could not create the folder.';
		} finally {
			submitting = false;
		}
	}
</script>

<Dialog.Root bind:open {onOpenChange}>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button
				variant="outline"
				size="sm"
				class={cn('border-input bg-card h-8 gap-2 rounded-lg font-medium shadow-none', className)}
				disabled={!parentId}
				{...props}
			>
				<FolderPlusIcon data-icon="inline-start" class="size-[15px]" />
				<span class={label === 'always' ? undefined : 'sr-only sm:not-sr-only'}>New folder</span>
			</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content class="rounded-xl">
		<form onsubmit={submit}>
			<Dialog.Header>
				<Dialog.Title>New folder</Dialog.Title>
				<Dialog.Description>Create a folder in the current location.</Dialog.Description>
			</Dialog.Header>
			<Field.FieldGroup class="py-4">
				<Field.Field data-invalid={formError ? true : undefined}>
					<Field.FieldLabel for="new-folder-name">Name</Field.FieldLabel>
					<Input
						id="new-folder-name"
						name="name"
						bind:value={name}
						placeholder="Untitled folder"
						autocomplete="off"
						required
						aria-invalid={formError ? true : undefined}
						aria-describedby={formError ? 'new-folder-error' : undefined}
					/>
					{#if formError}
						<Field.FieldError id="new-folder-error">{formError}</Field.FieldError>
					{/if}
				</Field.Field>
			</Field.FieldGroup>
			<Dialog.Footer>
				<Button type="submit" disabled={submitting || !name.trim()}>
					{#if submitting}
						<Spinner data-icon="inline-start" />
					{/if}
					Create folder
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
