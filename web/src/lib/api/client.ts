// The API client, typed by schema.d.ts, which `npm run generate` builds from
// openapi.yaml (ADR-0010). Never edit schema.d.ts by hand.
import createClient from 'openapi-fetch';
import type { components, paths } from './schema';

export type Problem = components['schemas']['Problem'];
export type ErrorCode = components['schemas']['ErrorCode'];
export type FieldErrorCode = components['schemas']['FieldErrorCode'];
export type ClientError = components['schemas']['ClientError'];

type Fetch = (input: Request) => Promise<Response>;

/** Creates a client that remembers the X-Request-Id of the last response it saw. */
export function createApiClient(options: { baseUrl?: string; fetch?: Fetch } = {}) {
	let lastRequestId: string | undefined;
	const api = createClient<paths>({ baseUrl: options.baseUrl ?? '/api', fetch: options.fetch });
	api.use({
		onResponse({ response }) {
			lastRequestId = response.headers.get('X-Request-Id') ?? lastRequestId;
		}
	});
	return { api, lastRequestId: () => lastRequestId };
}

const client = createApiClient();

/** The shared client and the request_id of its last response. */
export const api = client.api;
export const lastRequestId = client.lastRequestId;

/** Sends a client error to the API log (ADR-0015). */
export async function reportClientError(body: ClientError, using = api): Promise<void> {
	await using.POST('/client_errors', { body });
}
