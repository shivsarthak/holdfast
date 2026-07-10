import FolderIcon from '@lucide/svelte/icons/folder';
import Link2Icon from '@lucide/svelte/icons/link-2';
import { ROOT_LABEL } from '$lib/labels';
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

// Primary navigation for the authenticated shell — a flat list per the design
// (no group headings). Kept as data so the sidebar and the mobile tab bar stay
// in sync.
export const navItems: NavItem[] = [
	{ label: ROOT_LABEL, href: '/', icon: FolderIcon },
	{ label: 'Shared links', href: '/shared', icon: Link2Icon },
	{ label: 'Trash', href: '/trash', icon: Trash2Icon },
	{ label: 'Users', href: '/admin', icon: UsersIcon, adminOnly: true }
];

/** True when `href` is the active route for `pathname`. */
export function isActive(href: string, pathname: string): boolean {
	if (href === '/') return pathname === '/';
	return pathname === href || pathname.startsWith(`${href}/`);
}
