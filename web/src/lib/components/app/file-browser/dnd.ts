// Internal drag-and-drop of browser items (move by dragging onto a folder or
// breadcrumb). A custom MIME type keeps these drags fully distinct from OS
// file drags, so the upload drop overlay (which looks for 'Files') never
// reacts to an internal move and vice versa.

export const ITEMS_DRAG_TYPE = 'application/x-holdfast-items';

export interface DragPayload {
	file_ids: string[];
	folder_ids: string[];
}

/** Whether this drag carries internal browser items (readable during dragover). */
export function draggingItems(event: DragEvent): boolean {
	return !!event.dataTransfer && Array.from(event.dataTransfer.types).includes(ITEMS_DRAG_TYPE);
}
