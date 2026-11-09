// The success notice of docs/wireframes.md ("Confirmação de sucesso"): an action that
// closes a modal and changes little on the screen says so in a short sentence at the
// foot of the page, which goes away on its own (item 0009 door 6). The text lives here
// because the action is on a screen and the live region is in the (app) layout; the
// create, the rename, the deletions and the report of the later items write the same one.

/** How long the notice stays, long enough to read a short sentence. */
export const NOTICE_MS = 4000;

let text = $state('');
let timer: ReturnType<typeof setTimeout> | undefined;

export const notice = {
	get text() {
		return text;
	},

	/** Shows message and clears it after NOTICE_MS, replacing one already showing. */
	show(message: string) {
		clearTimeout(timer);
		text = message;
		timer = setTimeout(() => (text = ''), NOTICE_MS);
	},

	/** Empties the region now, so a screen's test starts without the previous one's text. */
	clear() {
		clearTimeout(timer);
		text = '';
	}
};
