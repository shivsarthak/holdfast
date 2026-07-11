<script lang="ts">
	import * as Dialog from '$lib/components/ui/dialog';
	import * as Field from '$lib/components/ui/field';
	import { Button } from '$lib/components/ui/button';
	import { Input } from '$lib/components/ui/input';
	import { Spinner } from '$lib/components/ui/spinner';
	import { api, type Folder, type ListedFile } from '$lib/api';
	import { toast } from 'svelte-sonner';

	// Page-level rename dialog: opened by setting `target`, closed by clearing
	// it. Prefills the current name and, for files, pre-selects the basename so
	// typing replaces the name without clobbering the extension. A name
	// collision (409) stays inline as a field error — the user fixes it in
	// place rather than losing the dialog to a toast.
	export type RenameTarget =
		{ type: 'file'; file: ListedFile } | { type: 'folder'; folder: Folder };

	let {
		target = $bindable(null),
		onrenamed
	}: {
		target: RenameTarget | null;
		onrenamed: (target: RenameTarget, newName: string) => void;
	} = $props();

	let name = $state('');
	let submitting = $state(false);
	let formError = $state<string | null>(null);
	let inputRef = $state<HTMLInputElement | null>(null);
	// Identity of the target the field is currently seeded for. Guards the seed
	// effect so acquiring `inputRef` (or any other re-run) can't re-seed and
	// clobber what the user has already typed.
	let seededFor = $state<string | null>(null);

	const open = $derived(target !== null);
	const currentName = $derived(
		target === null ? '' : target.type === 'file' ? target.file.name : target.folder.name
	);
	const targetKey = $derived(
		target === null
			? null
			: target.type === 'file'
				? `file:${target.file.id}`
				: `folder:${target.folder.id}`
	);
	const unchanged = $derived(name.trim() === currentName);

	// Seed the field once each time a new target opens the dialog, then select
	// the editable part: the whole name for folders, the basename for files.
	// Keyed to the target's identity — not to `inputRef` — so the ref binding
	// landing after mount doesn't reset a value already typed into the field.
	$effect(() => {
		const item = target;
		const key = targetKey;
		// Reset the guard on close so reopening the same item re-seeds it.
		if (item === null || key === null) {
			seededFor = null;
			return;
		}
		if (key === seededFor) return;
		seededFor = key;
		name = currentName;
		formError = null;
		const input = inputRef;
		if (!input) return;
		const initial = currentName;
		requestAnimationFrame(() => {
			// The frame delay lets the dialog's own autofocus land first — but if
			// anything already changed the value (a very fast script or paste),
			// imposing a stale selection would corrupt the edit. Leave it be.
			if (input.value !== initial) return;
			const dot = item.type === 'file' ? initial.lastIndexOf('.') : -1;
			input.focus();
			input.setSelectionRange(0, dot > 0 ? dot : initial.length);
		});
	});

	function onOpenChange(next: boolean) {
		if (!next) target = null;
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		const item = target;
		const trimmed = name.trim();
		if (!item || !trimmed || submitting || unchanged) return;

		submitting = true;
		formError = null;
		try {
			if (item.type === 'file') await api.renameFile(item.file.id, trimmed);
			else await api.renameFolder(item.folder.id, trimmed);
			toast.success(`Renamed to “${trimmed}”.`);
			onrenamed(item, trimmed);
			target = null;
		} catch (error) {
			formError = error instanceof Error ? error.message : 'Could not rename this item.';
		} finally {
			submitting = false;
		}
	}
</script>

<Dialog.Root {open} {onOpenChange}>
	<Dialog.Content class="rounded-xl">
		<form onsubmit={submit}>
			<Dialog.Header>
				<Dialog.Title>Rename {target?.type === 'folder' ? 'folder' : 'file'}</Dialog.Title>
				<Dialog.Description>
					Give “{currentName}” a new name in its current location.
				</Dialog.Description>
			</Dialog.Header>
			<Field.FieldGroup class="py-4">
				<Field.Field data-invalid={formError ? true : undefined}>
					<Field.FieldLabel for="rename-name">Name</Field.FieldLabel>
					<Input
						id="rename-name"
						name="name"
						bind:value={name}
						bind:ref={inputRef}
						autocomplete="off"
						required
						aria-invalid={formError ? true : undefined}
						aria-describedby={formError ? 'rename-error' : undefined}
					/>
					{#if formError}
						<Field.FieldError id="rename-error">{formError}</Field.FieldError>
					{/if}
				</Field.Field>
			</Field.FieldGroup>
			<Dialog.Footer>
				<Button type="submit" disabled={submitting || !name.trim() || unchanged}>
					{#if submitting}
						<Spinner data-icon="inline-start" />
					{/if}
					Rename
				</Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
