import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// In dev the SvelteKit server proxies the JSON/tus API and health check to the
// Go backend (default :8080, override with HOLDFAST_BACKEND_ORIGIN) so the SPA and
// the API share an origin — session cookies flow without CORS. In production the
// Go binary serves the built assets, so both already share an origin.
const backendOrigin = process.env.HOLDFAST_BACKEND_ORIGIN ?? 'http://localhost:8080';
const apiProxy = {
	'/api': { target: backendOrigin, changeOrigin: true },
	'/healthz': { target: backendOrigin, changeOrigin: true }
};

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter({ fallback: 'index.html' })
		})
	],
	server: { proxy: apiProxy },
	// `vite preview` serves the production build and proxies the API the same way,
	// so the integration E2E can point HOLDFAST_BACKEND_ORIGIN at a real Go backend.
	// The default (backend-less) E2E suite points it at a dead port, so every /api
	// call fails deterministically and the SPA behaves as a signed-out visitor.
	preview: { proxy: apiProxy }
});
