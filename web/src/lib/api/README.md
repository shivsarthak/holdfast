# API client

Typed client for the Holdfast JSON API. All requests are same-origin and carry the
HttpOnly session cookie (`credentials: 'include'`). In dev, Vite proxies `/api`
and `/healthz` to the Go backend (`HOLDFAST_BACKEND_ORIGIN`, default
`http://localhost:8080`); in production the Go binary serves the SPA, so both
already share an origin.

## Usage

```ts
import { api, ApiError } from '$lib/api';

try {
	const { user } = await api.login({ username, password });
} catch (err) {
	if (err instanceof ApiError && err.isUnauthorized) {
		// wrong credentials
	}
}
```

- `request<T>()` (`client.ts`) is the low-level fetch wrapper. It throws
  `ApiError` (with `status`, `isUnauthorized`, `isForbidden`, `isNotFound`) for
  non-2xx responses and returns `undefined` for 204 / non-JSON responses.
- Domain helpers are grouped into `auth`, `users`, `files`, and `library` and
  re-exported on the `api` object.
- Wire types (`types.ts`) mirror the backend JSON **exactly** in snake_case —
  keep them in sync with `internal/server/*.go`.

## Session

`$lib/stores/session.svelte.ts` exposes an app-wide `session` rune store
(`current`, `isAuthenticated`, `isAdmin`, `refresh()`, `login()`, `logout()`).
The `(app)` route guard uses it to gate authenticated pages.
