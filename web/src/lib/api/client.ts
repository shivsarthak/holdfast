// Thin fetch wrapper for the Holdfast JSON API. Every request is same-origin and
// carries the HttpOnly session cookie (`credentials: 'include'`); non-2xx
// responses are surfaced as ApiError so callers can branch on status.

/** An error raised for any non-2xx API response. */
export class ApiError extends Error {
	readonly status: number;

	constructor(status: number, message: string) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
	}

	/** True when the session is missing or expired — callers should send the user to log in. */
	get isUnauthorized(): boolean {
		return this.status === 401;
	}

	get isForbidden(): boolean {
		return this.status === 403;
	}

	get isNotFound(): boolean {
		return this.status === 404;
	}
}

interface RequestOptions {
	method?: string;
	/** JSON-serializable request body; sets the Content-Type automatically. */
	body?: unknown;
	/** Query string params; nullish values are dropped. */
	query?: Record<string, string | number | null | undefined>;
	signal?: AbortSignal;
}

function buildUrl(path: string, query?: RequestOptions['query']): string {
	if (!query) return path;
	const params = new URLSearchParams();
	for (const [key, value] of Object.entries(query)) {
		if (value !== null && value !== undefined) params.set(key, String(value));
	}
	const qs = params.toString();
	return qs ? `${path}?${qs}` : path;
}

async function errorMessage(response: Response): Promise<string> {
	try {
		const data = await response.clone().json();
		if (data && typeof data.error === 'string') return data.error;
	} catch {
		// Fall through to the status text for non-JSON error bodies.
	}
	return response.statusText || `request failed (${response.status})`;
}

/**
 * Perform an API request and parse the JSON response.
 *
 * Returns `undefined` for 204 No Content responses. Throws {@link ApiError}
 * for any non-2xx status.
 */
export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
	const { method = 'GET', body, query, signal } = options;
	const headers: Record<string, string> = {};
	let payload: BodyInit | undefined;
	if (body !== undefined) {
		headers['Content-Type'] = 'application/json';
		payload = JSON.stringify(body);
	}

	const response = await fetch(buildUrl(path, query), {
		method,
		headers,
		body: payload,
		credentials: 'include',
		signal
	});

	if (!response.ok) {
		throw new ApiError(response.status, await errorMessage(response));
	}

	if (response.status === 204 || response.headers.get('Content-Length') === '0') {
		return undefined as T;
	}
	const contentType = response.headers.get('Content-Type') ?? '';
	if (!contentType.includes('application/json')) {
		return undefined as T;
	}
	return (await response.json()) as T;
}
