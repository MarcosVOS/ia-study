/**
 * Where to go after login (door 8): `next` only when it is a path of this app, so a
 * crafted link cannot send the student to another site; otherwise T-05.
 */
export function safeNext(next: string | null | undefined): string {
	if (!next || !next.startsWith('/') || next.startsWith('//') || next.startsWith('/\\')) return '/';
	return next;
}
