// Human-readable formatting helpers shared across the UI.

const UNITS = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];

/** Format a byte count as a compact, human-readable size (e.g. `1.4 MB`). */
export function formatBytes(bytes: number): string {
	if (!Number.isFinite(bytes) || bytes <= 0) return '0 B';
	const exponent = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), UNITS.length - 1);
	const value = bytes / Math.pow(1024, exponent);
	const rounded = exponent === 0 ? value : Math.round(value * 10) / 10;
	return `${rounded} ${UNITS[exponent]}`;
}

/** Format an ISO-8601 timestamp as a short absolute date (e.g. `9 Jul 2026`). */
export function formatDate(iso: string): string {
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '—';
	return date.toLocaleDateString(undefined, { day: 'numeric', month: 'short', year: 'numeric' });
}

/** Format an ISO-8601 timestamp as an absolute date and time, for tooltips. */
export function formatDateTime(iso: string): string {
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '—';
	return date.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' });
}

const RELATIVE_UNITS: [Intl.RelativeTimeFormatUnit, number][] = [
	['year', 31_536_000_000],
	['month', 2_592_000_000],
	['week', 604_800_000],
	['day', 86_400_000],
	['hour', 3_600_000],
	['minute', 60_000]
];

/**
 * Format an ISO-8601 timestamp relative to now (e.g. `2 hours ago`). Returns
 * `Never` for a null timestamp and `Just now` for anything under a minute.
 */
export function formatRelativeTime(iso: string | null): string {
	if (!iso) return 'Never';
	const date = new Date(iso);
	if (Number.isNaN(date.getTime())) return '—';
	const diffMs = date.getTime() - Date.now();
	const abs = Math.abs(diffMs);
	if (abs < 60_000) return 'Just now';
	const formatter = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });
	for (const [unit, ms] of RELATIVE_UNITS) {
		if (abs >= ms) return formatter.format(Math.round(diffMs / ms), unit);
	}
	return 'Just now';
}
