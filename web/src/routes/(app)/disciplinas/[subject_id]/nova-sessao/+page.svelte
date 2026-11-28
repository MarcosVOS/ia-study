<script lang="ts">
	// T-07 Nova sessão (US-13): the student chooses which ready PDFs the questions come
	// from and how many, and confirming starts the preparation, which the worker runs in
	// the background (RF-20, RF-22). The composition of the state with the list is frame
	// 10:501 — the choice and the amount in one card, "Desmarcar todos" and "Cancelar" as
	// links, and only "Criar sessão" filled — and the other four states are the frames
	// 78:1083 (reading), 79:1134 (no ready PDF), 75:1041 (none checked) and 80:1168 (the
	// read failed).
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { SvelteSet } from 'svelte/reactivity';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import bookOpen from '#lib/assets/icons/book-open.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import type { Document, DocumentList, Subject } from '#lib/api/client.js';

	const id = page.params.subject_id ?? '';

	/** The amounts RF-20 allows, and the one the screen opens with. */
	const counts = [5, 10, 20] as const;
	const defaultCount = 10;

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let subject = $state<Subject>();
	/** Every PDF of the subject, in the order of RF-19; only the ready ones are listed. */
	let documents = $state<Document[]>([]);
	/** The ids the student chose. Every ready PDF starts chosen (US-13). */
	let chosen = new SvelteSet<string>();
	let requested = $state<number>(defaultCount);
	let creating = $state(false);
	/** What the confirmation answered, when it did not start the preparation. */
	let failure = $state<string>();

	const ready = $derived(documents.filter((d) => d.status === 'ready'));
	const processing = $derived(documents.some((d) => d.status === 'processing'));
	const picked = $derived(ready.filter((d) => chosen.has(d.id)));
	/** With nothing chosen there is nothing to generate from, so the screen refuses (AC 37). */
	const nothingChosen = $derived(picked.length === 0);

	async function load(): Promise<void> {
		view = 'loading';
		failure = undefined;
		const answer = await api.GET('/subjects/{subject_id}', { params: { path: { subject_id: id } } });
		if (answer.error) {
			view = answer.response.status === 404 ? 'not-found' : 'failed';
			return;
		}
		subject = answer.data;
		// Every page of the list, because the choice is over all of the subject's PDFs and
		// not over the first page of them.
		const all: Document[] = [];
		let cursor: string | null = null;
		do {
			const params: { path: { subject_id: string }; query?: { cursor?: string } } = {
				path: { subject_id: id }
			};
			if (cursor) params.query = { cursor };
			const list = await api.GET('/subjects/{subject_id}/documents', { params });
			if (list.error) {
				view = 'failed';
				return;
			}
			const data: DocumentList = list.data;
			all.push(...data.items);
			cursor = data.next_cursor;
		} while (cursor);
		documents = all;
		chosen.clear();
		for (const document_ of all) if (document_.status === 'ready') chosen.add(document_.id);
		view = 'ready';
	}

	function toggle(document_: Document): void {
		if (chosen.has(document_.id)) chosen.delete(document_.id);
		else chosen.add(document_.id);
	}

	/** "Desmarcar todos" while one is chosen, "Marcar todos" while none is (AC 39). */
	function toggleAll(): void {
		const all = nothingChosen;
		chosen.clear();
		if (all) for (const document_ of ready) chosen.add(document_.id);
	}

	async function create(): Promise<void> {
		if (nothingChosen || creating) return;
		creating = true;
		failure = undefined;
		const answer = await api.POST('/subjects/{subject_id}/quiz_preparations', {
			params: { path: { subject_id: id } },
			body: { document_ids: picked.map((d) => d.id), requested_count: requested as 5 | 10 | 20 }
		});
		creating = false;
		if (answer.error) {
			// A session in progress or a preparation already running is the gate of RF-25,
			// which T-06 shows: the student is sent back to it rather than left here.
			failure = toUserError(answer.error).message;
			return;
		}
		await goto(resolve('/(app)/disciplinas/[subject_id]/preparando', { subject_id: id }));
	}

	$effect(() => {
		void load();
	});
</script>

<div class="new-quiz">
	<a class="back" href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>
		<img src={chevronLeft} data-icon="chevron-left" alt="" width="16" height="16" aria-hidden="true" />{subject?.name ??
			'Disciplina'}
	</a>

	{#if view === 'loading'}
		<h1>Nova sessão</h1>
		<!-- The waiting lines of AC 35: the card is there and its rows are not yet. -->
		<div class="card" aria-busy="true">
			<!-- Each waiting row stands for one PDF row, which frame 78:1083 draws as the
			     name, the line beneath it and the page count at the right end. -->
			<span class="waiting-row" aria-hidden="true">
				<span class="waiting-name"></span><span class="waiting-under"></span><span
					class="waiting-pages"
				></span>
			</span>
			<span class="waiting-row" aria-hidden="true">
				<span class="waiting-name"></span><span class="waiting-under"></span><span
					class="waiting-pages"
				></span>
			</span>
			<span class="waiting-row" aria-hidden="true">
				<span class="waiting-name"></span><span class="waiting-under"></span><span
					class="waiting-pages"
				></span>
			</span>
			<p class="body-s secondary" role="status">Carregando os PDFs</p>
		</div>
	{:else if view === 'not-found'}
		<h1>Não encontrado</h1>
		<p class="body-m secondary">Esta disciplina não existe.</p>
	{:else if view === 'failed'}
		<h1>Nova sessão</h1>
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
				>Não foi possível carregar</span
			>
		</p>
		<button class="button button-primary" type="button" onclick={load}>Tentar de novo</button>
	{:else if ready.length === 0}
		<h1>Nova sessão</h1>
		<!-- No ready PDF: there is nothing to generate from yet (AC 36). The `EmptyState` of
		     the design system, which is the mark, the sentence, the line beneath it and the
		     action that resolves the emptiness. -->
		<div class="empty">
			<img src={bookOpen} data-icon="book-open" alt="" width="24" height="24" aria-hidden="true" />
			<p class="body-m">Envie um PDF antes de criar uma sessão.</p>
			<p class="body-s secondary">As questões são tiradas dos PDFs da disciplina.</p>
			{#if processing}
				<p class="body-s secondary">
					Um PDF está sendo processado: espere o processamento terminar.
				</p>
			{/if}
			<a
				class="button button-primary"
				href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}
				>Ir para a disciplina</a
			>
		</div>
	{:else}
		<h1>Nova sessão</h1>
		<form
			class="card"
			onsubmit={(event) => {
				event.preventDefault();
				void create();
			}}
		>
			<div class="pdfs-head">
				<h2 class="heading-h3">De quais PDFs?</h2>
				<button class="button button-ghost" type="button" onclick={toggleAll}>
					{nothingChosen ? 'Marcar todos' : 'Desmarcar todos'}
				</button>
			</div>

			<ul class="pdfs" aria-label="PDFs da disciplina">
				{#each ready as document_ (document_.id)}
					<li class="pdf-row">
						<label class="checkbox">
							<input
								type="checkbox"
								checked={chosen.has(document_.id)}
								onchange={() => toggle(document_)}
							/>
							<span>{document_.name}</span>
						</label>
						<span class="body-s secondary pages">{document_.page_count} páginas</span>
					</li>
				{/each}
			</ul>
			<p class="body-s secondary counter">{picked.length} de {ready.length} PDFs</p>

			<hr />

			<fieldset class="amount">
				<legend class="heading-h3">Quantas questões?</legend>
				{#each counts as count (count)}
					<label class="radio">
						<input type="radio" name="requested_count" value={count} bind:group={requested} />
						<span>{count}</span>
					</label>
				{/each}
			</fieldset>
		</form>

		{#if failure}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
					>{failure}</span
				>
			</p>
		{/if}

		<footer class="footer">
			<a
				class="button button-ghost"
				href={resolve('/(app)/disciplinas/[subject_id]', { subject_id: id })}>Cancelar</a
			>
			<div class="confirm">
				{#if nothingChosen}
					<span class="body-s secondary hint">marque pelo menos um PDF</span>
				{/if}
				<button
					class="button button-primary"
					type="button"
					disabled={nothingChosen || creating}
					onclick={create}
				>
					Criar sessão ({requested})
				</button>
			</div>
		</footer>
	{/if}
</div>

<style>
	.new-quiz {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
	}

	/* The `EmptyState` of the design system: the mark above, everything centred. */
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-2);
		padding: var(--space-8);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-lg);
		text-align: center;
	}

	.empty p {
		margin: 0;
	}

	.empty .button {
		margin-top: var(--space-2);
	}

	.card {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		padding: var(--space-8);
		background: var(--color-bg-surface);
		border: 1px solid var(--color-border-default);
		border-radius: var(--radius-lg);
	}

	.pdfs-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
	}

	.pdfs {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	.pdf-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
	}

	.checkbox,
	.radio {
		display: flex;
		align-items: center;
		gap: var(--space-2);
	}

	.counter {
		margin: 0;
	}

	.amount {
		display: flex;
		align-items: center;
		gap: var(--space-6);
		margin: 0;
		padding: 0;
		border: 0;
	}

	.footer {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-4);
	}

	.confirm {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}

	/* The waiting lines of the loading state, in place of the PDF rows. */
	/* One waiting row has the shape of the PDF row it stands for: the name, the shorter
	   line beneath it, and the page count at the right end (frame 78:1083). */
	.waiting-row {
		display: grid;
		grid-template-columns: 1fr auto;
		align-items: center;
		gap: var(--space-1) var(--space-4);
		padding: var(--space-2) 0;
	}

	.waiting-name,
	.waiting-under,
	.waiting-pages {
		display: block;
		height: 10px;
		background: var(--color-bg-subtle);
		border-radius: var(--radius-xs);
	}

	.waiting-name {
		width: 45%;
	}

	.waiting-under {
		grid-column: 1;
		width: 25%;
	}

	.waiting-pages {
		grid-row: 1;
		grid-column: 2;
		width: 56px;
	}
</style>
