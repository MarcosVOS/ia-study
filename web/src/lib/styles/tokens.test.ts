import { readdirSync, readFileSync } from 'node:fs';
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

/** The <style> blocks of a Svelte source, with every var(...) left as written. */
function styleBlocks(source: string): string {
	return [...source.matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n');
}

function component(name: string): string {
	return readFileSync(fileURLToPath(new URL(`../components/${name}`, import.meta.url)), 'utf8');
}

/**
 * The design system has no border-width and no breakpoint token: app.css writes every
 * hairline as a literal 1px and every breakpoint in px, so both are the convention and
 * not drift. The dashed 1.5px of the Dropzone is the same case - the Figma file draws it
 * as a raw width and exposes no variable for it (frame 31:1239). Everything else a
 * screen declares has to be a token.
 */
function conventions(rules: string): string {
	return rules
		.replace(/\bborder(-[a-z]+)?:\s*1(\.5)?px/g, 'border:')
		.replace(/@media[^{]*/g, '@media ');
}

function appCss(): string {
	return readFileSync(fileURLToPath(new URL('./app.css', import.meta.url)), 'utf8');
}

describe('design system page', () => {
	// The values are the Figma variables of the Badge (4:141) and the Dropzone (31:1239),
	// read from the file on 2026-11-17. A token whose value drifts from the page is drift
	// nobody would see on a screenshot of one screen.
	it('the tokens of the design system page', () => {
		const css = appCss();
		for (const [token, value] of [
			['--color-bg-subtle', '#f3f0e9'],
			['--color-bg-warning-subtle', '#fbf3e2'],
			['--color-text-warning', '#9a6210']
		]) {
			const primitive = css.match(new RegExp(`\\${token}:\\s*var\\((--[a-z0-9-]+)\\)`))?.[1];
			expect(primitive, `${token} is not defined from a primitive`).toBeTruthy();
			const hex = css.match(new RegExp(`\\${primitive}:\\s*(#[0-9a-f]{6})`))?.[1];
			expect(hex, `${token} -> ${primitive}`).toBe(value);
		}
		// Badge: the tone carries the meaning and the text says the state in words.
		for (const tone of ['badge-danger', 'badge-warning']) {
			expect(css, tone).toMatch(new RegExp(`\\.${tone}\\s*\\{[^}]*background:[^}]*color:`, 's'));
		}
	});
});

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

	// T-05, T-06 and the three components item 0009 adds (door 5 and door 6).
	it('subject screens use only tokens', () => {
		const sources: Record<string, string> = {
			'(app)/+page.svelte': screen('(app)/+page.svelte'),
			'(app)/disciplinas/[subject_id]/+page.svelte': screen('(app)/disciplinas/[subject_id]/+page.svelte'),
			'components/dropzone.svelte': component('dropzone.svelte'),
			'components/notice.svelte': component('notice.svelte'),
			'components/pdf-row.svelte': component('pdf-row.svelte'),
			'components/paginated-list.svelte': component('paginated-list.svelte'),
			'components/subject-name-modal.svelte': component('subject-name-modal.svelte')
		};
		for (const [path, source] of Object.entries(sources)) {
			const rules = conventions(css(source));
			expect(rules.match(COLOUR)?.[0], `${path}: colour literal`).toBeUndefined();
			expect(rules.match(LENGTH)?.[0], `${path}: length literal`).toBeUndefined();
		}

		// "Tela estreita: os botões de ação ocupam a largura toda": the title row of T-05
		// stacks, so "+ Nova disciplina" takes the width instead of squeezing the heading.
		const narrow = css(screen('(app)/+page.svelte')).match(/@media \(max-width: \d+px\) \{\s*\.title-row \{([^}]*)\}/)?.[1];
		expect(narrow, 'no narrow-screen rule for the T-05 title row').toBeTruthy();
		expect(narrow).toContain('flex-direction: column');
		expect(narrow).toContain('align-items: stretch');
	});

	// The list of T-05 is the first of the three lists of docs/wireframes.md (item 0009
	// door 5), and the notice serves every later item, so what they declare is tokens the
	// next ones inherit.
	it('the list and notice blocks declare only tokens', () => {
		const blocks = {
			'app.css .list': appCss().match(/^\.list \{[\s\S]*?^\.sentinel \{[^}]*\}/m)?.[0] ?? '',
			'notice.svelte': styleBlocks(component('notice.svelte'))
		};
		for (const [name, block] of Object.entries(blocks)) {
			expect(block, `${name}: block not found`).toBeTruthy();
			const declarations = [
				...block.matchAll(/^\s*(background|color|border|border-radius|gap|padding|margin|margin-top|font)\s*:\s*([^;]+);/gm)
			];
			expect(declarations.length, `${name}: no styled declaration found`).toBeGreaterThan(0);
			for (const [, property, value] of declarations) {
				// A bare 0 carries no value to tokenise, and a hairline is the convention.
				if (value.trim() === '0' || /^1px/.test(value.trim())) continue;
				expect(value.trim(), `${name} ${property}`).toMatch(/var\(--/);
			}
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

// A text style is a class a screen names and app.css defines; naming one the system does
// not define renders the browser's own default, silently, because no tool compares the two
// sides. `.heading-h3` shipped that way on six elements of item 0017 before this test.
describe('text styles', () => {
	const PREFIXES = ['display', 'heading', 'body', 'label', 'mono'];

	/** Every text-style class the sources under web/src name, in a class attribute. */
	function named(): Set<string> {
		const out = new Set<string>();
		const root = fileURLToPath(new URL('../..', import.meta.url));
		for (const file of walk(root)) {
			const source = readFileSync(file, 'utf8');
			for (const [, value] of source.matchAll(/class="([^"]*)"/g)) {
				for (const name of value.split(/\s+/)) {
					if (PREFIXES.some((p) => name === p || name.startsWith(`${p}-`))) out.add(name);
				}
			}
		}
		return out;
	}

	function walk(dir: string): string[] {
		return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
			const path = `${dir}/${entry.name}`;
			if (entry.isDirectory()) return walk(path);
			return entry.name.endsWith('.svelte') ? [path] : [];
		});
	}

	it('every text style a screen names is defined by the design system', () => {
		const rules = appCss();
		const used = named();
		expect(used.size, 'no text style found in the sources').toBeGreaterThan(5);
		for (const name of used) {
			expect(rules, `.${name} is named by a screen and defined nowhere`).toMatch(
				new RegExp(`\\.${name}\\s*[,{]`)
			);
		}
	});

	// The three headings the design system publishes, with the values of the Figma styles:
	// H1 32/38 and H2 24/30 in the serif, H3 17/24 in the sans (node 6:179 carries it).
	it('the headings carry the size the design system gives them', () => {
		const rules = appCss();
		for (const [name, font, tracking] of [
			['heading-h1', '600 32px/38px var(--font-serif)', '-0.5px'],
			['heading-h2', '600 24px/30px var(--font-serif)', '-0.25px'],
			['heading-h3', '600 17px/24px var(--font-sans)', '-0.1px']
		]) {
			const block = rules.match(new RegExp(`\\.${name}[^{]*\\{[^}]*\\}`))?.[0] ?? '';
			expect(block, `no .${name} rule`).toBeTruthy();
			const declared = block.replace(/\s+/g, ' ');
			expect(declared, `.${name}`).toContain(`font: ${font}`);
			// The tracking each heading carries in the Figma style, which the ramp
			// tightens as the size grows.
			expect(declared, `.${name} letter-spacing`).toContain(`letter-spacing: ${tracking}`);
		}
	});
});
