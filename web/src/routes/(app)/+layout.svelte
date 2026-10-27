<script lang="ts">
	// Every screen after login (RF-05): loads the student, then shows the header. A 401
	// leaves the screen blank while the API client sends the browser to the login.
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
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
	<header>
		<a href={resolve('/(app)')}>IA Study</a>
		<button type="button" onclick={logOut}>Sair</button>
	</header>
	<main>{@render children()}</main>
{:else if status === 'failed'}
	<p role="alert">Não foi possível carregar. Tente de novo.</p>
	<button type="button" onclick={load}>Tentar de novo</button>
{/if}
