// The upload of a PDF is the one request that goes through XMLHttpRequest, because it
// reports how much has been sent (src/lib/api/upload.ts). This stub stands in for it and
// lets a test drive the progress, the answer and the connection dropping.
import { vi } from 'vitest';

type Listener = () => void;

/** One upload the screen started, and the controls to answer it. */
export interface FakeUpload {
	url: string;
	/** The file in the part named `file`, as the screen sent it. */
	file: File | undefined;
	/** Reports a fraction of the body as sent, from 0 to 1. */
	progress(fraction: number): void;
	/** Answers the upload with a status and a JSON body. */
	respond(status: number, body: unknown): void;
	/** Drops the connection, which is the envio interrompido of RF-15. */
	drop(): void;
}

/** Stubs XMLHttpRequest and returns the uploads started since, in order. */
export function stubXhr(): FakeUpload[] {
	const uploads: FakeUpload[] = [];
	class FakeXhr {
		status = 0;
		responseText = '';
		withCredentials = false;
		private url = '';
		private handlers = new Map<string, Listener[]>();
		readonly upload = {
			handlers: new Map<string, ((event: ProgressEvent) => void)[]>(),
			addEventListener(type: string, listener: (event: ProgressEvent) => void) {
				this.handlers.set(type, [...(this.handlers.get(type) ?? []), listener]);
			}
		};

		open(_method: string, url: string) {
			this.url = url;
		}

		addEventListener(type: string, listener: Listener) {
			this.handlers.set(type, [...(this.handlers.get(type) ?? []), listener]);
		}

		send(body: FormData) {
			const fire = (type: string) => (this.handlers.get(type) ?? []).forEach((l) => l());
			uploads.push({
				url: this.url,
				file: (body.get('file') as File | null) ?? undefined,
				progress: (fraction) => {
					const event = { lengthComputable: true, loaded: fraction * 100, total: 100 } as ProgressEvent;
					(this.upload.handlers.get('progress') ?? []).forEach((l) => l(event));
				},
				respond: (status, answer) => {
					this.status = status;
					this.responseText = JSON.stringify(answer);
					fire('load');
				},
				drop: () => fire('error')
			});
		}
	}
	vi.stubGlobal('XMLHttpRequest', FakeXhr);
	return uploads;
}
