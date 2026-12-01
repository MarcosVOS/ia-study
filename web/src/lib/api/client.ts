// The API client, typed by schema.d.ts, which `npm run generate` builds from
// openapi.yaml (ADR-0010). Never edit schema.d.ts by hand.
import createClient from 'openapi-fetch';
import { loadPage } from '../navigation';
import type { components, paths } from './schema';

export type Problem = components['schemas']['Problem'];
export type ErrorCode = components['schemas']['ErrorCode'];
export type FieldErrorCode = components['schemas']['FieldErrorCode'];
export type ClientError = components['schemas']['ClientError'];
export type Subject = components['schemas']['Subject'];
export type SubjectSummary = components['schemas']['SubjectSummary'];
export type SubjectList = components['schemas']['SubjectList'];
export type Document = components['schemas']['Document'];
export type DocumentList = components['schemas']['DocumentList'];
export type QuizPreparation = components['schemas']['QuizPreparation'];
export type QuizProgress = components['schemas']['QuizProgress'];
export type Quiz = components['schemas']['Quiz'];
export type QuizSummary = components['schemas']['QuizSummary'];
export type QuizList = components['schemas']['QuizList'];
export type QuizQuestion = components['schemas']['QuizQuestion'];
export type QuizOption = components['schemas']['QuizOption'];
export type Answer = components['schemas']['Answer'];
export type AnswerResult = components['schemas']['AnswerResult'];

type Fetch = (input: Request) => Promise<Response>;

/** The screens a student opens without a login; a 401 there is not a lost session. */
const publicPaths = ['/entrar', '/criar-conta'];

/** Sends the browser to the login and back here afterwards when the session is gone (RF-05). */
async function redirectWhenUnauthenticated(response: Response): Promise<void> {
	if (response.status !== 401 || typeof location === 'undefined' || publicPaths.includes(location.pathname)) return;
	const body: unknown = await response
		.clone()
		.json()
		.catch(() => undefined);
	if ((body as Problem | undefined)?.code !== 'unauthenticated') return;
	loadPage(`/entrar?next=${encodeURIComponent(location.pathname + location.search)}`);
}

/** Creates a client that remembers the X-Request-Id of the last response it saw. */
export function createApiClient(options: { baseUrl?: string; fetch?: Fetch } = {}) {
	let lastRequestId: string | undefined;
	const api = createClient<paths>({
		// Absolute, because Request needs it outside a browser (the screen tests).
		baseUrl: options.baseUrl ?? (typeof location === 'undefined' ? '/api' : `${location.origin}/api`),
		// Looked up per call, so a test can stub the global fetch.
		fetch: options.fetch ?? ((input) => globalThis.fetch(input))
	});
	api.use({
		async onResponse({ response }) {
			lastRequestId = response.headers.get('X-Request-Id') ?? lastRequestId;
			await redirectWhenUnauthenticated(response);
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
