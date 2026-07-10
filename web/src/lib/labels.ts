/**
 * The product's single word for the user's root folder. The backend stores the
 * root with an empty name, so every surface that renders it — sidebar nav,
 * breadcrumbs, move/copy toasts, the drop overlay, the folder picker — must
 * agree on one label. Change it here and nowhere else.
 */
export const ROOT_LABEL = 'Home';

/** Display name for a folder, resolving the root's empty name to ROOT_LABEL. */
export function folderLabel(folder: { name: string }): string {
	return folder.name === '' ? ROOT_LABEL : folder.name;
}
