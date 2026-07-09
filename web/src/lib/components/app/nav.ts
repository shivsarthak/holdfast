import FilesIcon from '@lucide/svelte/icons/folder';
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

// Primary navigation for the authenticated shell. Kept as data so the sidebar
// and any future command palette stay in sync.
export const primaryNav: NavItem[] = [
	{ label: 'Files', href: '/', icon: FilesIcon },
	{ label: 'Trash', href: '/trash', icon: Trash2Icon },
	{ label: 'Users', href: '/admin', icon: UsersIcon, adminOnly: true }
];

/** True when `href` is the active route for `pathname`. */
export function isActive(href: string, pathname: string): boolean {
	if (href === '/') return pathname === '/';
	return pathname === href || pathname.startsWith(`${href}/`);
}
