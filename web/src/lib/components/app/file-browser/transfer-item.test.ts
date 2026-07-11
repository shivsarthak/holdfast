import { render, screen } from '@testing-library/svelte';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import TransferItem from './transfer-item.svelte';
import type { UploadItem, UploadStatus } from '$lib/stores/uploads.svelte';

// The transfer item is the tray's stateful unit: its whole job is to render the
// correct progress and the correct control for each upload state. These tests
// pin every state and the pause/resume/cancel/retry wiring.

function makeItem(overrides: Partial<UploadItem> = {}): UploadItem {
	return {
		id: 'u1',
		name: 'report.pdf',
		contentType: 'application/pdf',
		size: 1000,
		uploaded: 400,
		status: 'uploading' as UploadStatus,
		folderId: 'folder-1',
		relativePath: '',
		...overrides
	};
}

function renderItem(item: UploadItem) {
	const handlers = {
		onpause: vi.fn(),
		onresume: vi.fn(),
		oncancel: vi.fn(),
		onretry: vi.fn()
	};
	render(TransferItem, { item, ...handlers });
	return handlers;
}

describe('TransferItem', () => {
	it('shows determinate progress while uploading', () => {
		renderItem(makeItem({ status: 'uploading', size: 1000, uploaded: 400 }));

		const bar = screen.getByRole('progressbar');
		expect(bar).toHaveAttribute('aria-valuenow', '40');
		// The byte counter is human-readable, not raw bytes.
		expect(screen.getByText(/of/)).toBeInTheDocument();
		expect(screen.getByLabelText(/pause upload/i)).toBeInTheDocument();
		expect(screen.queryByLabelText(/resume upload/i)).not.toBeInTheDocument();
	});

	it('renders a paused upload with a resume control at its held percentage', () => {
		renderItem(makeItem({ status: 'paused', size: 1000, uploaded: 600 }));

		expect(screen.getByText(/paused · 60%/i)).toBeInTheDocument();
		expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '60');
		expect(screen.getByLabelText(/resume upload/i)).toBeInTheDocument();
		expect(screen.queryByLabelText(/pause upload/i)).not.toBeInTheDocument();
	});

	it('surfaces the error message and a retry control, with no progress bar', () => {
		renderItem(makeItem({ status: 'error', error: 'Network unreachable' }));

		expect(screen.getByText('Network unreachable')).toBeInTheDocument();
		expect(screen.getByLabelText(/retry upload/i)).toBeInTheDocument();
		expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
	});

	it('reports a completed upload with no controls to fuss over', () => {
		renderItem(makeItem({ status: 'done', size: 1000, uploaded: 1000 }));

		expect(screen.getByText('Uploaded')).toBeInTheDocument();
		expect(screen.queryByRole('progressbar')).not.toBeInTheDocument();
		expect(screen.queryByLabelText(/pause upload/i)).not.toBeInTheDocument();
		expect(screen.queryByLabelText(/cancel upload/i)).not.toBeInTheDocument();
	});

	it('treats a zero-byte upload as valid, not divide-by-zero', () => {
		// Nothing to transfer once it starts, so the bar reads complete — not
		// stuck at 0% — while still queued it stays at 0.
		renderItem(makeItem({ status: 'uploading', size: 0, uploaded: 0 }));
		expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '100');
	});

	it('holds a queued zero-byte upload at 0%', () => {
		renderItem(makeItem({ status: 'queued', size: 0, uploaded: 0 }));
		expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '0');
	});

	it('wires pause → resume back to the caller', async () => {
		const user = userEvent.setup();

		const { onpause } = renderItem(makeItem({ status: 'uploading' }));
		await user.click(screen.getByLabelText(/pause upload/i));
		expect(onpause).toHaveBeenCalledWith('u1');
	});

	it('wires resume and cancel from the paused state', async () => {
		const user = userEvent.setup();

		const handlers = renderItem(makeItem({ status: 'paused' }));
		await user.click(screen.getByLabelText(/resume upload/i));
		expect(handlers.onresume).toHaveBeenCalledWith('u1');

		await user.click(screen.getByLabelText(/cancel upload/i));
		expect(handlers.oncancel).toHaveBeenCalledWith('u1');
	});

	it('wires retry from the error state', async () => {
		const user = userEvent.setup();

		const { onretry } = renderItem(makeItem({ status: 'error', error: 'boom' }));
		await user.click(screen.getByLabelText(/retry upload/i));
		expect(onretry).toHaveBeenCalledWith('u1');
	});
});
