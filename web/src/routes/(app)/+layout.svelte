<script lang="ts">
	// Every screen after login (RF-05): loads the student, then shows the header. A 401
	// leaves the screen blank while the API client sends the browser to the login.
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { channel } from '#lib/events.svelte.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import bookOpen from '#lib/assets/icons/book-open.svg';
	import logOutIcon from '#lib/assets/icons/log-out.svg';
	import Notice from '#lib/components/notice.svelte';
	import { loadPage } from '#lib/navigation.js';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let status = $state<'loading' | 'ready' | 'failed' | 'unauthenticated'>('loading');

	async function load() {
		status = 'loading';
		try {
			const { response } = await api.GET('/users/me');
			if (response.ok) status = 'ready';
			else status = response.status === 401 ? 'unauthenticated' : 'failed';
		} catch {
			status = 'failed';
		}
		// The channel belongs to the student and not to one screen (ADR-0018): opened
		// here, every screen after the login shares the one connection.
		if (status === 'ready') channel.open();
	}

	// A new page, so going back reopens a screen that asks for the student again.
	async function logOut() {
		try {
			await api.DELETE('/sessions/current');
		} finally {
			loadPage('/entrar');
		}
	}

	onMount(load);
</script>

{#if status === 'ready'}
	<header class="app-header">
		<a class="logo" href={resolve('/(app)')}>
			<span class="mark"><img src={bookOpen} alt="" width="18" height="18" /></span>
			<span class="heading-h2">IA Study</span>
		</a>
		<nav class="actions">
			<a class="button button-ghost" href={resolve('/(app)/conta')}>Conta</a>
			<button class="button button-ghost" type="button" onclick={logOut}>
				<img src={logOutIcon} alt="" width="20" height="20" />
				Sair
			</button>
		</nav>
	</header>
	<main class="content">{@render children()}</main>
	<Notice />
{:else if status === 'failed'}
	<main class="content failed">
		<p class="alert alert-danger" role="alert"><img src={alertCircle} alt="" width="18" height="18" /><span>Não foi possível carregar. Tente de novo.</span></p>
		<button class="button button-primary" type="button" onclick={load}>Tentar de novo</button>
	</main>
{/if}

<style>
	.app-header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: var(--space-3) var(--space-10);
		background: var(--color-bg-surface);
		border-bottom: 1px solid var(--color-border-default);
	}
	.logo {
		display: flex;
		align-items: center;
		gap: 10px;
		color: var(--color-text-primary);
		font: inherit;
	}
	.logo:hover {
		text-decoration: none;
	}
	.actions {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}
	.actions a:hover {
		text-decoration: none;
	}
	.mark {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 32px;
		height: 32px;
		border-radius: var(--radius-sm);
		background: var(--color-bg-accent);
	}
	.content {
		width: 880px;
		max-width: 100%;
		margin: 0 auto;
		padding: var(--space-10) 0 80px;
	}
	.failed {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-4);
	}
	@media (max-width: 960px) {
		.app-header {
			padding: var(--space-3) var(--space-4);
		}
		.content {
			padding: var(--space-6) var(--space-4) var(--space-16);
		}
	}
</style>
