import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// In dev the SvelteKit server proxies the JSON/tus API and health check to the
// Go backend (default :8080, override with CLOUD_BACKEND_ORIGIN) so the SPA and
// the API share an origin — session cookies flow without CORS. In production the
// Go binary serves the built assets, so both already share an origin.
const backendOrigin = process.env.CLOUD_BACKEND_ORIGIN ?? 'http://localhost:8080';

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
	server: {
		proxy: {
			'/api': { target: backendOrigin, changeOrigin: true },
			'/healthz': { target: backendOrigin, changeOrigin: true }
		}
	}
});
