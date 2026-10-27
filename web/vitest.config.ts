import { sveltekit } from '@sveltejs/kit/vite';
import { svelteTesting } from '@testing-library/svelte/vite';
import { defineConfig } from 'vitest/config';

// Logic tests run in Node; screen tests opt into jsdom with `// @vitest-environment jsdom`
// (ADR-0017). The SvelteKit plugin compiles the components and resolves $app/*.
export default defineConfig({
	plugins: [sveltekit({ compilerOptions: { runes: true } }), svelteTesting()],
	test: { include: ['src/**/*.test.ts'], environment: 'node' }
});
