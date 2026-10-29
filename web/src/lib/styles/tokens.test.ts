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
	return readFileSync(fileURLToPath(new URL(`../../routes/${path}`, import.meta.url)), 'utf8');
}

function appCss(): string {
	return readFileSync(fileURLToPath(new URL('./app.css', import.meta.url)), 'utf8');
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
		for (const path of ['(public)/esqueci-a-senha/+page.svelte', '(public)/nova-senha/+page.svelte']) {
			const rules = css(screen(path));
			expect(rules.match(COLOUR)?.[0], `${path}: colour literal`).toBeUndefined();
			expect(rules.match(LENGTH)?.[0], `${path}: length literal`).toBeUndefined();
		}
	});

	// T-13 and M-08 only. The logged-in layout is not one of them and carries a literal
	// `gap` from item 0006, which this item does not touch.
	it('account screens use only tokens', () => {
		for (const path of ['(app)/conta/+page.svelte']) {
			// The design system has no border-width token: app.css writes every hairline as
			// a literal 1px, so a border width is the convention and not drift.
			const rules = css(screen(path)).replace(/\bborder(-[a-z]+)?:\s*1px/g, 'border:');
			expect(rules.match(COLOUR)?.[0], `${path}: colour literal`).toBeUndefined();
			expect(rules.match(LENGTH)?.[0], `${path}: length literal`).toBeUndefined();
		}
	});

	// "Tela estreita: os botões de ação ocupam a largura toda" (docs/wireframes.md,
	// Convenções de interface).
	it('the modal actions take the full width on a narrow screen', () => {
		const rule = appCss().match(/@media \(max-width: \d+px\) \{\s*\.modal-actions \{([^}]*)\}/)?.[1];
		expect(rule, 'no narrow-screen rule for .modal-actions').toBeTruthy();
		expect(rule).toContain('flex-direction: column');
		expect(rule).toContain('align-items: stretch');
	});

	// The modal block is the first of the eight modals (item 0008 door 4), so every colour,
	// radius and spacing it declares has to be a token the next seven inherit.
	it('the modal block of the design system declares only tokens', () => {
		const block = appCss().match(/^\.modal[\s\S]*$/m)?.[0] ?? '';
		expect(block, 'no .modal block in app.css').toContain('.modal-actions');
		const declarations = [...block.matchAll(/^\s*(background|color|border|border-radius|gap|padding|margin-top|font)\s*:\s*([^;]+);/gm)];
		expect(declarations.length, 'no styled declaration found').toBeGreaterThan(0);
		for (const [, property, value] of declarations) {
			// A bare 0 carries no value to tokenise; the <dialog> resets its own padding
			// because .modal-body carries it.
			if (value.trim() === '0') continue;
			expect(value.trim(), `.modal ${property}`).toMatch(/var\(--/);
		}
	});
});
