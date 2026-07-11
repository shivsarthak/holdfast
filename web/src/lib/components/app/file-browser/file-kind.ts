import type { Component } from 'svelte';
import FileIcon from '@lucide/svelte/icons/file';
import FileImageIcon from '@lucide/svelte/icons/file-image';
import FileVideoIcon from '@lucide/svelte/icons/file-video';
import FileAudioIcon from '@lucide/svelte/icons/file-audio';
import FileTextIcon from '@lucide/svelte/icons/file-text';
import FileArchiveIcon from '@lucide/svelte/icons/file-archive';
import FileCodeIcon from '@lucide/svelte/icons/file-code';
import FileSpreadsheetIcon from '@lucide/svelte/icons/file-spreadsheet';

// Classify a file by its MIME type into an icon, a short human label, and
// whether the backend can produce a real thumbnail for it. The backend only
// renders previews for images, video, and PDF (poppler/ffmpeg); everything else
// falls back to its type icon, so `previewable` gates whether we even try to
// load a thumbnail (and spare the network a guaranteed 404).

export interface FileKind {
	icon: Component;
	/** Short, honest type label shown under the name and in the list Type column. */
	label: string;
	previewable: boolean;
}

function baseType(contentType: string): string {
	return contentType.split(';', 1)[0].trim().toLowerCase();
}

const ARCHIVE = new Set([
	'application/zip',
	'application/x-zip-compressed',
	'application/x-tar',
	'application/gzip',
	'application/x-gzip',
	'application/x-7z-compressed',
	'application/x-rar-compressed',
	'application/vnd.rar',
	'application/x-bzip2'
]);

const CODE = new Set([
	'application/json',
	'application/xml',
	'text/xml',
	'application/javascript',
	'text/javascript',
	'application/x-sh',
	'application/x-yaml',
	'text/yaml'
]);

const SPREADSHEET = new Set([
	'text/csv',
	'application/vnd.ms-excel',
	'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
	'application/vnd.oasis.opendocument.spreadsheet'
]);

/** The viewer's media families. Mirrors the backend's inline-disposition
 * allowlist shape: image/video/audio render in native passive elements, PDF
 * renders in an iframe (the browser's PDF viewer is process-isolated from our
 * origin), and 'other' means download-to-open. SVG counts as 'other': the
 * server never serves it inline, so offering an image frame would just break. */
export type MediaKind = 'image' | 'video' | 'audio' | 'pdf' | 'other';

export function mediaKind(contentType: string): MediaKind {
	const type = baseType(contentType || 'application/octet-stream');
	if (type === 'image/svg+xml') return 'other';
	if (type.startsWith('image/')) return 'image';
	if (type.startsWith('video/')) return 'video';
	if (type.startsWith('audio/')) return 'audio';
	if (type === 'application/pdf') return 'pdf';
	return 'other';
}

export function fileKind(contentType: string): FileKind {
	const type = baseType(contentType || 'application/octet-stream');

	if (type.startsWith('image/')) return { icon: FileImageIcon, label: 'Image', previewable: true };
	if (type.startsWith('video/')) return { icon: FileVideoIcon, label: 'Video', previewable: true };
	if (type === 'application/pdf') return { icon: FileTextIcon, label: 'PDF', previewable: true };

	if (type.startsWith('audio/')) return { icon: FileAudioIcon, label: 'Audio', previewable: false };
	if (SPREADSHEET.has(type))
		return { icon: FileSpreadsheetIcon, label: 'Spreadsheet', previewable: false };
	if (ARCHIVE.has(type)) return { icon: FileArchiveIcon, label: 'Archive', previewable: false };
	if (CODE.has(type)) return { icon: FileCodeIcon, label: 'Code', previewable: false };
	if (type.startsWith('text/')) return { icon: FileTextIcon, label: 'Text', previewable: false };

	return { icon: FileIcon, label: 'File', previewable: false };
}
