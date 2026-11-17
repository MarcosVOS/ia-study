// The upload of one PDF (US-10). It is the only request of the web that does not go
// through the typed client: openapi-fetch cannot report how much of a body has been
// sent, and T-06 shows a percentage per file (docs/wireframes.md), which
// XMLHttpRequest is what reports.
import type { Document, Problem } from './client';

/** What the upload answered: a PDF on 201, a problem on a refusal, the status always. */
export interface UploadResult {
	status: number;
	document?: Document;
	problem?: Problem;
}

function baseUrl(): string {
	return typeof location === 'undefined' ? '/api' : `${location.origin}/api`;
}

/**
 * Sends file to the subject and reports the fraction already sent, from 0 to 1.
 * It rejects only when the upload never answered - a connection that dropped - which is
 * the envio interrompido of RF-15: nothing was stored.
 */
export function uploadDocument(
	subjectId: string,
	file: File,
	onProgress: (fraction: number) => void
): Promise<UploadResult> {
	return new Promise((resolve, reject) => {
		const body = new FormData();
		body.append('file', file);
		const request = new XMLHttpRequest();
		request.open('POST', `${baseUrl()}/subjects/${encodeURIComponent(subjectId)}/documents`);
		request.withCredentials = true;
		request.upload.addEventListener('progress', (event) => {
			if (event.lengthComputable && event.total > 0) onProgress(event.loaded / event.total);
		});
		request.addEventListener('load', () => {
			let parsed: unknown;
			try {
				parsed = JSON.parse(request.responseText) as unknown;
			} catch {
				parsed = undefined;
			}
			if (request.status === 201) {
				resolve({ status: request.status, document: parsed as Document });
				return;
			}
			resolve({ status: request.status, problem: parsed as Problem | undefined });
		});
		request.addEventListener('error', () => reject(new Error('upload failed')));
		request.addEventListener('abort', () => reject(new Error('upload aborted')));
		request.send(body);
	});
}
