// The arrangement of a screen, in document order, to compare with its Figma frame: each
// heading, paragraph, field, button and link as its kind, its visible text and, where the
// design puts one there, the icon it carries — a frame fixes which action has an icon and
// which has none, so an arrangement that cannot see them compares less than it claims.

const KINDS = 'h1, h2, p, .field, button, a, progress';

export function arrangement(root: HTMLElement): string[] {
	const out: string[] = [];
	for (const el of root.querySelectorAll<HTMLElement>(KINDS)) {
		// Parts of a field (its label, its "Mostrar" button, its helper) belong to the field.
		if (el.closest('.field') && !el.classList.contains('field')) continue;
		if (el.closest('.alert') || el.classList.contains('alert')) continue;
		out.push(`${kind(el)} ${text(el)}${icon(el)}`.trim());
	}
	return out;
}

/**
 * The regions one element is composed of: its direct children, named by their own class.
 * `arrangement` is a flat list in document order, so it cannot tell one row of two regions
 * from the same elements stacked; a frame decides that, and this is what asserts it.
 */
export function regions(root: HTMLElement): string[] {
	return [...root.children].map((el) => {
		const named = [...el.classList].find((c) => !c.startsWith('svelte-'));
		return named ?? el.tagName.toLowerCase();
	});
}

/**
 * The icon the element carries, or nothing when it carries none. The name comes from
 * `data-icon`, because the bundler inlines a small SVG as a data URI and its `src` no
 * longer carries the file's name; an icon with no `data-icon` is recorded as `icon`.
 */
function icon(el: HTMLElement): string {
	const names = [...el.querySelectorAll('img')].map((img) => img.dataset.icon || 'icon');
	return names.length ? ` [${names.join(' ')}]` : '';
}

function kind(el: HTMLElement): string {
	if (el.classList.contains('field')) return 'field';
	if (el.classList.contains('button-primary')) return 'button-primary';
	if (el.classList.contains('button-secondary')) return 'button-secondary';
	if (el.classList.contains('button-ghost')) return 'button-ghost';
	return el.tagName.toLowerCase();
}

function text(el: HTMLElement): string {
	if (el.classList.contains('field')) return el.querySelector('label')?.textContent?.trim() ?? '';
	return (el.textContent ?? '').replace(/\s+/g, ' ').trim();
}
