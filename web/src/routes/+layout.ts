// Holdfast ships as a single-page app: the Go binary serves the built static
// assets and the client talks to the backend over the JSON/tus API. Disable
// SSR so no Node server is required at runtime, and prerender the SPA shell
// (index.html fallback) so every client-side route resolves.
export const ssr = false;
export const prerender = false;
