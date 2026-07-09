<script lang="ts">
	import { page } from '$app/state';
	import * as Sidebar from '$lib/components/ui/sidebar';
	import NavUser from './nav-user.svelte';
	import NavStorage from './nav-storage.svelte';
	import { navGroups, isActive } from './nav';
	import { session } from '$lib/stores/session.svelte';
	import CloudIcon from '@lucide/svelte/icons/cloud';

	// Groups (and admin-only items) collapse away for non-admins so the shell
	// never shows an affordance the user can't reach.
	const groups = $derived(
		navGroups
			.map((group) => ({
				...group,
				items: group.items.filter((item) => !item.adminOnly || session.isAdmin)
			}))
			.filter((group) => group.items.length > 0)
	);
</script>

<Sidebar.Root collapsible="icon">
	<Sidebar.Header>
		<Sidebar.Menu>
			<Sidebar.MenuItem>
				<Sidebar.MenuButton size="lg" class="data-[slot=sidebar-menu-button]:!p-1.5">
					{#snippet child({ props })}
						<a href="/" {...props}>
							<div
								class="bg-primary text-primary-foreground flex aspect-square size-8 items-center justify-center rounded-md"
							>
								<CloudIcon class="size-4" />
							</div>
							<div class="grid flex-1 text-left leading-tight">
								<span class="font-heading truncate font-semibold">Cloud</span>
								<span class="text-muted-foreground truncate text-xs">Self-hosted</span>
							</div>
						</a>
					{/snippet}
				</Sidebar.MenuButton>
			</Sidebar.MenuItem>
		</Sidebar.Menu>
	</Sidebar.Header>

	<Sidebar.Content>
		{#each groups as group (group.label)}
			<Sidebar.Group>
				<Sidebar.GroupLabel>{group.label}</Sidebar.GroupLabel>
				<Sidebar.GroupContent>
					<Sidebar.Menu>
						{#each group.items as item (item.href)}
							<Sidebar.MenuItem>
								<Sidebar.MenuButton
									isActive={isActive(item.href, page.url.pathname)}
									tooltipContent={item.label}
								>
									{#snippet child({ props })}
										<a href={item.href} {...props}>
											<item.icon />
											<span>{item.label}</span>
										</a>
									{/snippet}
								</Sidebar.MenuButton>
							</Sidebar.MenuItem>
						{/each}
					</Sidebar.Menu>
				</Sidebar.GroupContent>
			</Sidebar.Group>
		{/each}
	</Sidebar.Content>

	<Sidebar.Footer>
		<NavStorage />
		<NavUser />
	</Sidebar.Footer>
	<Sidebar.Rail />
</Sidebar.Root>
