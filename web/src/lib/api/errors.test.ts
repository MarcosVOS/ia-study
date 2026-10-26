import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';
import { errorMessages, fieldMessages, toUserError } from './errors';

function contractEnum(name: string): string[] {
	const yaml = readFileSync(new URL('../../../../openapi.yaml', import.meta.url), 'utf8');
	const block = yaml.split(`\n    ${name}:\n`)[1].split(/\n    \S/)[0];
	return [...block.matchAll(/^\s+- (\w+)$/gm)].map((m) => m[1]);
}

describe('toUserError', () => {
	it('maps the code and the field errors', () => {
		const got = toUserError({
			type: '/errors/validation_failed',
			title: 'Invalid fields',
			status: 422,
			code: 'validation_failed',
			request_id: 'x',
			errors: [
				{ field: 'name', code: 'required' },
				{ field: 'email', code: 'invalid_format' }
			]
		});
		expect(got.message).toBe(errorMessages.validation_failed);
		expect(got.fields).toEqual({ name: fieldMessages.required, email: fieldMessages.invalid_format });
		const taken = toUserError({
			type: '/errors/subject_name_taken',
			title: 't',
			status: 409,
			code: 'subject_name_taken',
			request_id: 'x'
		});
		expect(taken).toEqual({ message: errorMessages.subject_name_taken, fields: {} });
	});

	it('covers every code of the contract', () => {
		const codes = contractEnum('ErrorCode');
		const fieldCodes = contractEnum('FieldErrorCode');
		expect(codes).toHaveLength(21);
		expect(fieldCodes).toHaveLength(5);
		expect(Object.keys(errorMessages).sort()).toEqual([...codes].sort());
		expect(Object.keys(fieldMessages).sort()).toEqual([...fieldCodes].sort());
		for (const m of [...Object.values(errorMessages), ...Object.values(fieldMessages)]) {
			expect(m.trim()).not.toBe('');
		}
	});

	it('falls back to internal_error', () => {
		const fallback = { message: errorMessages.internal_error, fields: {} };
		expect(toUserError('<html><body>502 Bad Gateway</body></html>')).toEqual(fallback);
		expect(toUserError(new TypeError('Failed to fetch'))).toEqual(fallback);
		expect(toUserError({ status: 502 })).toEqual(fallback);
	});
});
