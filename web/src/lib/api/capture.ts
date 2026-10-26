// Sends unhandled JavaScript errors to POST /api/client_errors (ADR-0015).
import type { ClientError } from './client';

const maxReportsPerLoad = 10;

type Target = Pick<Window, 'addEventListener'> & {
	location: { origin: string; pathname: string };
};

/**
 * Reports `error` and `unhandledrejection` events. The URL goes without query string
 * or fragment (recovery links carry a token there), no form value is read, at most 10
 * reports leave per page load, and a failed report is never reported.
 */
export function installCapture(
	target: Target,
	send: (body: ClientError) => Promise<unknown>,
	requestId: () => string | undefined
): void {
	let sent = 0;
	const report = (message: string, stack: string | undefined) => {
		if (sent >= maxReportsPerLoad) return;
		sent++;
		const body: ClientError = {
			message: message.slice(0, 1000) || 'Unknown error',
			url: (target.location.origin + target.location.pathname).slice(0, 2000)
		};
		if (stack) body.stack = stack.slice(0, 10000);
		const id = requestId();
		if (id) body.request_id = id;
		send(body).catch(() => {});
	};
	target.addEventListener('error', (e: ErrorEvent) => {
		report(e.message ?? String(e.error), e.error instanceof Error ? e.error.stack : undefined);
	});
	target.addEventListener('unhandledrejection', (e: PromiseRejectionEvent) => {
		const r = e.reason;
		report(r instanceof Error ? r.message : String(r), r instanceof Error ? r.stack : undefined);
	});
}
