import { describe, expect, it } from 'vitest';
import { safeNext } from './next';

describe('safeNext', () => {
	it('accepts only same-app paths', () => {
		const cases: [string | null | undefined, string][] = [
			['/disciplinas/1?x=2', '/disciplinas/1?x=2'],
			['/', '/'],
			[null, '/'],
			[undefined, '/'],
			['', '/'],
			['//evil.com', '/'],
			['https://evil.com', '/'],
			['evil', '/'],
			['/\\evil.com', '/']
		];
		for (const [input, want] of cases) expect(safeNext(input), String(input)).toBe(want);
	});
});
