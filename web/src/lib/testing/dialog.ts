// jsdom 30 ships <dialog> with the `open` property but without showModal, show, close
// and the Esc behaviour, so a modal screen test drives the element the way the browser
// would. What a stub cannot stand in for - the top layer, the backdrop, the focus
// containment - is covered by the DEV screenshots in a real browser.
import { afterEach, beforeEach } from 'vitest';

type Methods = Pick<HTMLDialogElement, 'show' | 'showModal' | 'close'>;

/** The dialogs opened with showModal since the last reset, in order. */
export const modals: HTMLDialogElement[] = [];

/** Installs show, showModal and close on HTMLDialogElement for this test file. */
export function stubDialog(): void {
	let original: Partial<Methods>;
	beforeEach(() => {
		const proto = HTMLDialogElement.prototype;
		original = { show: proto.show, showModal: proto.showModal, close: proto.close };
		modals.length = 0;
		proto.show = function () {
			this.setAttribute('open', '');
		};
		proto.showModal = function () {
			modals.push(this);
			this.setAttribute('open', '');
		};
		proto.close = function () {
			if (!this.open) return;
			this.removeAttribute('open');
			this.dispatchEvent(new Event('close'));
		};
	});
	afterEach(() => Object.assign(HTMLDialogElement.prototype, original));
}

/** Esc on an open dialog: the browser fires cancel and then closes it. */
export function pressEsc(dialog: HTMLDialogElement): void {
	if (dialog.dispatchEvent(new Event('cancel', { cancelable: true }))) dialog.close();
}
