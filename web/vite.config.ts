import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig, loadEnv } from 'vite';

export default defineConfig(({ mode }) => {
	// The repository's .env is shared with the Go executables (ADR-0005).
	const env = loadEnv(mode, '..', '');
	if (!env.API_HTTP_ADDR) {
		throw new Error('API_HTTP_ADDR is not set; copy .env.example to .env at the repository root');
	}

	return {
		plugins: [
			sveltekit({
				compilerOptions: {
					// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
					runes: ({ filename }) =>
						filename.split(/[/\\]/).includes('node_modules') ? undefined : true
				},
				// SPA without a Node server in production (ADR-0011).
				adapter: adapter({ fallback: 'index.html' })
			})
		],
		server: {
			port: 5173,
			strictPort: true,
			// Same site in DEV: /api goes to the Go api (ADR-0011).
			proxy: { '/api': `http://${env.API_HTTP_ADDR}` }
		}
	};
});
