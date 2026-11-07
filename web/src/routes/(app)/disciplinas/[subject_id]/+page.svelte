<script lang="ts">
	// T-06 Disciplina (US-08): the screen of one subject. It delivers the name and the
	// rename only; the session block, the "Praticar" actions, the PDF list and the history
	// of docs/wireframes.md arrive with items 0011, 0014, 0017, 0019 and 0023, which create
	// the data they would show. "Apagar disciplina" joins the "⋯" menu with item 0014.
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import type { Subject } from '#lib/api/client.js';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import SubjectNameModal from '#lib/components/subject-name-modal.svelte';
	import { notice } from '#lib/notice.svelte.js';

	const id = page.params.subject_id ?? '';

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let subject = $state<Subject>();
	let menuOpen = $state(false);
	let renaming = $state(false);

	onMount(load);

	async function load() {
		view = 'loading';
		try {
			const { data, response } = await api.GET('/subjects/{subject_id}', {
				params: { path: { subject_id: id } }
			});
			// A 401 is the API client's job: it sends the browser to the login (RF-05).
			if (response.status === 401) return;
			// A subject of another student answers exactly as one that never existed (RF-39).
			if (response.status === 404) {
				view = 'not-found';
				return;
			}
			if (!response.ok || !data) {
				view = 'failed';
				return;
			}
			subject = data;
			view = 'ready';
		} catch {
			view = 'failed';
		}
	}

	async function rename(name: string) {
		const { data, error, response } = await api.PATCH('/subjects/{subject_id}', {
			params: { path: { subject_id: id } },
			body: { name }
		});
		if (!response.ok || !data) return { ok: false, error };
		subject = data;
		notice.show('Disciplina renomeada');
		return { ok: true };
	}

	function openRename() {
		menuOpen = false;
		renaming = true;
	}
</script>

<svelte:window onkeydown={(event) => event.key === 'Escape' && (menuOpen = false)} />

<div class="subject">
	<a class="back" href={resolve('/(app)')}>
		<img src={chevronLeft} alt="" width="16" height="16" aria-hidden="true" />Disciplinas
	</a>

	{#if view === 'loading'}
		<span class="waiting-title" aria-hidden="true"></span>
		<p class="visually-hidden" role="status">Carregando…</p>
	{:else if view === 'not-found'}
		<h1>Não encontrado</h1>
		<p class="body-m secondary">Esta disciplina não existe.</p>
	{:else if view === 'failed'}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>Não foi possível carregar</span>
		</p>
		<button class="button button-primary" type="button" onclick={load}>Tentar de novo</button>
	{:else if subject}
		<header class="title-row">
			<h1>{subject.name}</h1>
			<div class="menu">
				<button
					class="button button-ghost"
					type="button"
					aria-label="Ações da disciplina"
					aria-haspopup="menu"
					aria-expanded={menuOpen}
					onclick={() => (menuOpen = !menuOpen)}
				>
					⋯
				</button>
				{#if menuOpen}
					<ul class="menu-items" role="menu">
						<li role="none">
							<button class="menu-item label-m" type="button" role="menuitem" onclick={openRename}>Renomear</button>
						</li>
					</ul>
				{/if}
			</div>
		</header>
	{/if}
</div>

{#if renaming && subject}
	<SubjectNameModal title="Renomear" initialName={subject.name} save={rename} onclose={() => (renaming = false)} />
{/if}

<style>
	.subject {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-5);
	}
	.back {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
	}
	.secondary {
		color: var(--color-text-secondary);
	}
	.title-row {
		display: flex;
		align-items: flex-start;
		justify-content: space-between;
		gap: var(--space-4);
		width: 100%;
	}
	.title-row h1 {
		/* A long name wraps instead of pushing the menu off the screen. */
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.menu {
		position: relative;
		flex: none;
	}
	.menu-items {
		position: absolute;
		right: 0;
		z-index: 1;
		margin: var(--space-1) 0 0;
		padding: var(--space-1);
		list-style: none;
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
		background: var(--color-bg-surface);
	}
	.menu-item {
		display: block;
		width: 100%;
		padding: var(--space-2) var(--space-3);
		border: 0;
		border-radius: var(--radius-sm);
		background: transparent;
		color: var(--color-text-primary);
		text-align: left;
		white-space: nowrap;
		cursor: pointer;
	}
	.menu-item:hover {
		background: var(--color-bg-surface-hover);
	}
	.waiting-title {
		display: block;
		width: 45%;
		height: var(--space-8);
		border-radius: var(--radius-xs);
		background: var(--color-bg-surface-hover);
	}
</style>
