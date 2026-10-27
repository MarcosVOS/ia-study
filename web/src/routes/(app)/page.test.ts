// @vitest-environment jsdom
import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import Page from './+page.svelte';

describe('T-05 Disciplinas', () => {
	it('shows the subjects heading', () => {
		render(Page);
		expect(screen.getByRole('heading', { level: 1, name: 'Disciplinas' })).toBeTruthy();
		expect(screen.queryByRole('list')).toBeNull();
	});
});
