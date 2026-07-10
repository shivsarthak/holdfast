<script lang="ts">
	import { goto } from '$app/navigation';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
	import * as Avatar from '$lib/components/ui/avatar';
	import { Badge } from '$lib/components/ui/badge';
	import { useSidebar } from '$lib/components/ui/sidebar';
	import { session } from '$lib/stores/session.svelte';
	import { toggleMode } from 'mode-watcher';
	import { toast } from 'svelte-sonner';
	import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
	import LogOutIcon from '@lucide/svelte/icons/log-out';
	import SunMoonIcon from '@lucide/svelte/icons/sun-moon';

	const sidebar = useSidebar();
	const username = $derived(session.current?.username ?? 'Account');
	const initials = $derived((session.current?.username ?? '?').slice(0, 2).toUpperCase());

	async function handleLogout() {
		await session.logout();
		toast.success('Signed out.');
		await goto('/login');
	}
</script>

<Sidebar.Menu>
	<Sidebar.MenuItem>
		<DropdownMenu.Root>
			<DropdownMenu.Trigger>
				{#snippet child({ props })}
					<Sidebar.MenuButton
						size="lg"
						aria-label="Account menu"
						class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
						{...props}
					>
						<Avatar.Root class="size-8 rounded-md">
							<Avatar.Fallback class="rounded-md text-xs font-medium">{initials}</Avatar.Fallback>
						</Avatar.Root>
						<div class="grid flex-1 text-left leading-tight">
							<span class="truncate font-medium">{username}</span>
							<span class="text-muted-foreground truncate text-xs capitalize">
								{session.current?.role ?? ''}
							</span>
						</div>
						<ChevronsUpDownIcon class="ml-auto size-4" />
					</Sidebar.MenuButton>
				{/snippet}
			</DropdownMenu.Trigger>
			<DropdownMenu.Content
				class="w-(--bits-dropdown-menu-anchor-width) min-w-56"
				side={sidebar.isMobile ? 'bottom' : 'right'}
				align="end"
				sideOffset={4}
			>
				<DropdownMenu.Label class="p-0 font-normal">
					<div class="flex items-center gap-2 px-1 py-1.5">
						<Avatar.Root class="size-8 rounded-md">
							<Avatar.Fallback class="rounded-md text-xs font-medium">{initials}</Avatar.Fallback>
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
	</Sidebar.MenuItem>
</Sidebar.Menu>
