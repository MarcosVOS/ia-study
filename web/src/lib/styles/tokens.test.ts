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

describe('design tokens', () => {
	it('password reset screens use only tokens', () => {
		for (const path of ['esqueci-a-senha/+page.svelte', 'nova-senha/+page.svelte']) {
			const rules = css(screen(path));
			expect(rules.match(COLOUR)?.[0], `${path}: colour literal`).toBeUndefined();
			expect(rules.match(LENGTH)?.[0], `${path}: length literal`).toBeUndefined();
		}
	});
});
