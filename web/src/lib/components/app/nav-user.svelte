<script lang="ts">
	import { goto } from '$app/navigation';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import * as Avatar from '$lib/components/ui/avatar';
	import { Badge } from '$lib/components/ui/badge';
	import { session } from '$lib/stores/session.svelte';
	import { toggleMode } from 'mode-watcher';
	import { toast } from 'svelte-sonner';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import SunMoonIcon from '@lucide/svelte/icons/sun-moon';

	// The account menu behind the top-bar avatar: a 29px gradient circle per the
	// design, opening the usual identity + theme + sign-out menu.
	const username = $derived(session.current?.username ?? 'Account');
	const initials = $derived((session.current?.username ?? '?').slice(0, 2).toUpperCase());

	async function handleLogout() {
		await session.logout();
		toast.success('Signed out.');
		await goto('/login');
	}
</script>

<DropdownMenu.Root>
	<DropdownMenu.Trigger
		aria-label="Account menu"
		class="focus-visible:ring-ring shrink-0 rounded-full focus-visible:ring-2 focus-visible:outline-none"
	>
		<Avatar.Root class="size-[29px] rounded-full">
			<Avatar.Fallback
				class="rounded-full bg-gradient-to-br from-[oklch(.75_.09_250)] to-[oklch(.52_.15_250)] text-xs font-medium text-white"
			>
				{initials}
			</Avatar.Fallback>
		</Avatar.Root>
	</DropdownMenu.Trigger>
	<DropdownMenu.Content class="min-w-56" align="end" sideOffset={8}>
		<DropdownMenu.Label class="p-0 font-normal">
			<div class="flex items-center gap-2 px-1 py-1.5">
				<Avatar.Root class="size-[29px] rounded-full">
					<Avatar.Fallback
						class="rounded-full bg-gradient-to-br from-[oklch(.75_.09_250)] to-[oklch(.52_.15_250)] text-xs font-medium text-white"
					>
						{initials}
					</Avatar.Fallback>
				</Avatar.Root>
				<div class="grid flex-1 text-left leading-tight">
					<span class="truncate text-sm font-medium">{username}</span>
					<span class="text-muted-foreground truncate text-xs">Signed in</span>
				</div>
				{#if session.isAdmin}
					<Badge variant="secondary">Admin</Badge>
				{/if}
			</div>
		</DropdownMenu.Label>
		<DropdownMenu.Separator />
		<DropdownMenu.Group>
			<DropdownMenu.Item onSelect={toggleMode} closeOnSelect={false}>
				<SunMoonIcon />
				Toggle theme
			</DropdownMenu.Item>
		</DropdownMenu.Group>
		<DropdownMenu.Separator />
		<DropdownMenu.Group>
			<DropdownMenu.Item onSelect={handleLogout} variant="destructive">
				<LogOutIcon />
				Sign out
			</DropdownMenu.Item>
		</DropdownMenu.Group>
	</DropdownMenu.Content>
</DropdownMenu.Root>
