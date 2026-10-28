import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';

// Screens style themselves only through the design system's tokens (app.css): a colour or
// a length written in a screen drifts from the Figma file unseen.
const COLOUR = /#[0-9a-f]{3,8}\b|\brgba?\(|\bhsla?\(/i;
const LENGTH = /(?<![\w-])-?\d*\.?\d+(px|rem|em)\b/;

/** The CSS of a Svelte source: its <style> block and its style="" attributes, with every var(...) removed. */
function css(source: string): string {
	const blocks = [...source.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]);
	const inline = [...source.matchAll(/\sstyle="([^"]*)"/g)].map((m) => m[1]);
	return [...blocks, ...inline].join('\n').replace(/var\([^)]*\)/g, '');
}

function screen(path: string): string {
	return readFileSync(fileURLToPath(new URL(`../../routes/(public)/${path}`, import.meta.url)), 'utf8');
}

describe('focus ring', () => {
	// The global :focus-visible ring is a box-shadow, so a later rule of the same weight that
	// sets box-shadow (a bordered button) hides it unless the variant brings it back.
	it('button variants keep the focus ring', () => {
		const source = readFileSync(fileURLToPath(new URL('./app.css', import.meta.url)), 'utf8');
		const shadowed = [...source.matchAll(/^\.(button-[a-z]+)\s*\{[^}]*box-shadow:/gm)].map((m) => m[1]);
		expect(shadowed.length, 'no bordered button variant found').toBeGreaterThan(0);
		for (const variant of shadowed) {
			const rule = source.match(new RegExp(`^\\.${variant}:focus-visible\\s*\\{([^}]*)\\}`, 'm'))?.[1] ?? '';
			expect(rule, `.${variant}:focus-visible`).toContain('var(--focus-ring)');
		}
	});
});

describe('design tokens', () => {
	it('password reset screens use only tokens', () => {
		for (const path of ['esqueci-a-senha/+page.svelte', 'nova-senha/+page.svelte']) {
			const rules = css(screen(path));
			expect(rules.match(COLOUR)?.[0], `${path}: colour literal`).toBeUndefined();
			expect(rules.match(LENGTH)?.[0], `${path}: length literal`).toBeUndefined();
		}
	});
});
