/** Loads url as a new page, not a client-side navigation, so nothing of the old one stays. */
export function loadPage(url: string): void {
	location.assign(url);
}
