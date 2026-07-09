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
