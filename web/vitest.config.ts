import { defineConfig } from 'vitest/config';

// Unit tests only need Node; the SvelteKit plugin in vite.config.ts is not loaded.
export default defineConfig({
	test: { include: ['src/**/*.test.ts'], environment: 'node' }
});
