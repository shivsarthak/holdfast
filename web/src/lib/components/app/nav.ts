import FolderIcon from '@lucide/svelte/icons/folder';
import Share2Icon from '@lucide/svelte/icons/share-2';
import Trash2Icon from '@lucide/svelte/icons/trash-2';
import UsersIcon from '@lucide/svelte/icons/users';
import type { Icon } from '@lucide/svelte';

export interface NavItem {
	label: string;
	href: string;
	icon: typeof Icon;
	/** Only shown to Admins. */
	adminOnly?: boolean;
}

export interface NavGroup {
	label: string;
	items: NavItem[];
}

// Primary navigation for the authenticated shell, grouped by section. Kept as
// data so the sidebar and any future command palette stay in sync.
export const navGroups: NavGroup[] = [
	{
		label: 'Library',
		items: [
			{ label: 'Files', href: '/', icon: FolderIcon },
			{ label: 'Shared', href: '/shared', icon: Share2Icon },
			{ label: 'Trash', href: '/trash', icon: Trash2Icon }
		]
	},
	{
		label: 'Manage',
		items: [{ label: 'Users', href: '/admin', icon: UsersIcon, adminOnly: true }]
	}
];

/** True when `href` is the active route for `pathname`. */
export function isActive(href: string, pathname: string): boolean {
	if (href === '/') return pathname === '/';
	return pathname === href || pathname.startsWith(`${href}/`);
}
