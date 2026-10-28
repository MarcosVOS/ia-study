// The arrangement of a screen, in document order, to compare with its Figma frame: each
// heading, paragraph, field, button and link as its kind and its visible text.

const KINDS = 'h1, h2, p, .field, button, a';

export function arrangement(root: HTMLElement): string[] {
	const out: string[] = [];
	for (const el of root.querySelectorAll<HTMLElement>(KINDS)) {
		// Parts of a field (its label, its "Mostrar" button, its helper) belong to the field.
		if (el.closest('.field') && !el.classList.contains('field')) continue;
		if (el.closest('.alert') || el.classList.contains('alert')) continue;
		out.push(`${kind(el)} ${text(el)}`);
	}
	return out;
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
