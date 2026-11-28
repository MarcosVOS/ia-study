<script lang="ts">
	// T-05 Disciplinas (US-06, US-07): the first screen after the login. It lists the
	// student's subjects by page (ADR-0014), finds one by part of its name without accents,
	// and creates one through M-01. A row carries the name only: the PDF count and the
	// "sessão em andamento" mark of docs/wireframes.md arrive with items 0011 and 0017,
	// which create the data they would show (the T-05 row decision of the plan).
	import { onMount } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import type { SubjectList, SubjectSummary } from '#lib/api/client.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import PaginatedList from '#lib/components/paginated-list.svelte';
	import SubjectNameModal from '#lib/components/subject-name-modal.svelte';
	import { NOTICE_MS, notice } from '#lib/notice.svelte.js';

	// The order of the list (RF-19): the name without case and accents, as the database's
	// name_key sorts it. Only a locally created subject is placed by this; every other
	// order comes from the API.
	const byName = new Intl.Collator('pt-BR', { sensitivity: 'base' });

	let view = $state<'loading' | 'failed' | 'ready'>('loading');
	let first = $state<SubjectList>({ items: [], next_cursor: null });
	let q = $state('');
	/** The search the loaded page answers, which is what "Nada encontrado" names. */
	let searched = $state('');
	let creating = $state(false);
	let highlighted = $state('');
	/** Only the newest search may write the list, so a slower answer cannot replace it. */
	let latest = 0;

	onMount(() => load(''));

	async function load(term: string) {
		const mine = ++latest;
		view = view === 'ready' ? 'ready' : 'loading';
		try {
			const { data, response } = await api.GET('/subjects', {
				params: { query: term === '' ? {} : { q: term } }
			});
			// A 401 is the API client's job: it sends the browser to the login (RF-05).
			if (response.status === 401 || mine !== latest) return;
			if (!response.ok || !data) {
				view = 'failed';
				return;
			}
			first = data;
			searched = term;
			view = 'ready';
		} catch {
			if (mine === latest) view = 'failed';
		}
	}

	async function fetchPage(cursor: string): Promise<SubjectList> {
		const query = searched === '' ? { cursor } : { q: searched, cursor };
		const { data, response } = await api.GET('/subjects', { params: { query } });
		if (!response.ok || !data) throw new Error('page failed');
		return data;
	}

	async function create(name: string) {
		const { data, error, response } = await api.POST('/subjects', { body: { name } });
		if (!response.ok || !data) return { ok: false, error };

		// The created subject takes its place in the loaded page instead of the screen
		// reloading it, so the student sees where it landed. A later page reorders it
		// correctly on the next load, as the plan's rename assumption records. It holds no
		// PDF yet, which is the count the list shows (item 0011).
		const created = { id: data.id, name: data.name, ready_document_count: 0, has_quiz_in_progress: false };
		const items = [...first.items, created].sort((a, b) => byName.compare(a.name, b.name));
		first = { ...first, items };
		highlighted = data.id;
		setTimeout(() => (highlighted = ''), NOTICE_MS);
		notice.show('Disciplina criada');
		return { ok: true };
	}

	function clearSearch() {
		q = '';
		void load('');
	}

	const empty = $derived(view === 'ready' && first.items.length === 0);
	const searching = $derived(searched !== '' || q !== '');
	// The create button and the search field belong to a list that answered: a student with
	// no subject gets neither (AC 35), and showing them while loading would flash an
	// affordance the empty state then takes away.
	const chrome = $derived(view === 'ready' && (!empty || searching));
</script>

<div class="subjects">
	<header class="title-row">
		<h1>Disciplinas</h1>
		{#if chrome}
			<button class="button button-primary" type="button" onclick={() => (creating = true)}>
				+ Nova disciplina
			</button>
		{/if}
	</header>

	{#if view === 'failed'}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>Não foi possível carregar</span>
		</p>
		<button class="button button-primary" type="button" onclick={() => load(q)}>Tentar de novo</button>
	{:else}
		{#if chrome}
			<div class="field search">
				<label class="field-label visually-hidden" for="subject-search">Buscar disciplina</label>
				<div class="field-control">
					<input
						id="subject-search"
						name="q"
						type="search"
						autocomplete="off"
						spellcheck="false"
						placeholder="Buscar disciplina…"
						bind:value={q}
						oninput={(event) => load(event.currentTarget.value)}
					/>
				</div>
			</div>
		{/if}

		{#if view === 'loading'}
			<ul class="list" aria-label="Carregando as disciplinas">
				{#each [...Array(3).keys()] as index (index)}
					<li class="list-row" aria-hidden="true"><span class="waiting-row"></span></li>
				{/each}
			</ul>
		{:else if empty && searching}
			<p class="body-m nothing">Nada encontrado para '{searched}'</p>
			<button class="button button-secondary" type="button" onclick={clearSearch}>Limpar busca</button>
		{:else if empty}
			<section class="start" aria-labelledby="start-title">
				<h2 class="heading-h2" id="start-title">Comece em três passos</h2>
				<p class="body-m">1. Crie uma disciplina</p>
				<p class="body-m">2. Envie os PDFs da matéria</p>
				<p class="body-m">3. Pratique com questões tiradas deles</p>
				<button class="button button-primary" type="button" onclick={() => (creating = true)}>
					+ Criar primeira disciplina
				</button>
			</section>
		{:else}
			<!-- A new first page - a search, or a created subject - re-seeds the pages. -->
			{#key first}
				<PaginatedList
					{first}
					{fetchPage}
					label="Disciplinas"
					row={subjectRow}
					waiting={waitingRow}
				/>
			{/key}
		{/if}
	{/if}
</div>

{#snippet subjectRow(subject: SubjectSummary)}
	<a
		class="row-link"
		class:highlighted={subject.id === highlighted}
		href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: subject.id })}
	>
		{subject.name}
	</a>
{/snippet}

{#snippet waitingRow()}
	<span class="waiting-row"></span>
{/snippet}

{#if creating}
	<SubjectNameModal title="Nova disciplina" save={create} onclose={() => (creating = false)} />
{/if}

<style>
	.subjects {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-5);
	}
	.title-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
		width: 100%;
	}
	.search {
		width: 100%;
	}
	.start {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		padding: var(--space-16) var(--space-4);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-md);
		background: var(--color-bg-surface);
	}
	.start .button {
		margin-top: var(--space-3);
	}
	.nothing {
		color: var(--color-text-secondary);
	}
	@media (max-width: 480px) {
		.title-row {
			flex-direction: column;
			align-items: stretch;
		}
	}
</style>
