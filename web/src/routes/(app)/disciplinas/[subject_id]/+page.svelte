<script lang="ts">
	// T-06 Disciplina (US-08, US-10, US-11): the screen of one subject. It delivers the
	// name, the rename and the PDFs: the list by page, the search, and one upload per file
	// with its progress. The session block, the "Praticar" actions and the history of
	// docs/wireframes.md arrive with items 0014, 0017, 0019 and 0023, which create the data
	// they would show. "Apagar disciplina" joins the "⋯" menu with item 0014, and "Fechar"
	// of a recusado with 0013, which is what removes the PDF.
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { errorMessages } from '#lib/api/errors.js';
	import { uploadDocument } from '#lib/api/upload.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import type { Document, DocumentList, ErrorCode, Subject } from '#lib/api/client.js';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import PaginatedList from '#lib/components/paginated-list.svelte';
	import SubjectNameModal from '#lib/components/subject-name-modal.svelte';
	import { notice } from '#lib/notice.svelte.js';

	const id = page.params.subject_id ?? '';

	// The order of the list (RF-19): the name without case and accents, as the database's
	// name_key sorts it. Only a PDF this screen just uploaded is placed by it.
	const byName = new Intl.Collator('pt-BR', { sensitivity: 'base' });

	/** How many uploads are in flight at once (the plan's upload assumption). */
	const MAX_IN_FLIGHT = 3;

	/** What the student reads for each reason of RF-14 (docs/wireframes.md T-06). */
	const rejectionMessages: Record<NonNullable<Document['rejection_reason']>, string> = {
		scanned: 'PDF escaneado. Só PDFs com texto selecionável.',
		corrupted: 'PDF corrompido. Envie o arquivo de novo.',
		password_protected: 'PDF protegido por senha. Envie uma cópia sem senha.',
		too_many_pages: 'PDF com mais de 300 páginas. Divida o arquivo.',
		processing_failed: 'Não foi possível processar. Envie de novo.'
	};

	interface Upload {
		key: number;
		file: File;
		/** How much of the file has been sent, from 0 to 1; a file still queued is at 0. */
		progress: number;
		started: boolean;
	}

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let subject = $state<Subject>();
	let menuOpen = $state(false);
	let renaming = $state(false);

	let documents = $state<'loading' | 'failed' | 'ready'>('loading');
	let first = $state<DocumentList>({ items: [], next_cursor: null });
	let q = $state('');
	/** The search the loaded page answers, which is what "Nada encontrado" names. */
	let searched = $state('');
	/** Only the newest search may write the list, so a slower answer cannot replace it. */
	let latest = 0;
	let uploads = $state<Upload[]>([]);
	let inFlight = 0;
	let uploadKey = 0;
	let over = $state(false);
	let picker = $state<HTMLInputElement>();

	onMount(() => {
		void load();
	});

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
			return;
		}
		await loadDocuments('');
	}

	async function loadDocuments(term: string) {
		const mine = ++latest;
		documents = documents === 'ready' ? 'ready' : 'loading';
		try {
			const { data, response } = await api.GET('/subjects/{subject_id}/documents', {
				params: { path: { subject_id: id }, query: term === '' ? {} : { q: term } }
			});
			if (response.status === 401 || mine !== latest) return;
			if (!response.ok || !data) {
				documents = 'failed';
				return;
			}
			first = data;
			searched = term;
			documents = 'ready';
		} catch {
			if (mine === latest) documents = 'failed';
		}
	}

	async function fetchPage(cursor: string): Promise<DocumentList> {
		const query = searched === '' ? { cursor } : { q: searched, cursor };
		const { data, response } = await api.GET('/subjects/{subject_id}/documents', {
			params: { path: { subject_id: id }, query }
		});
		if (!response.ok || !data) throw new Error('page failed');
		return data;
	}

	function clearSearch() {
		q = '';
		void loadDocuments('');
	}

	/** Opens the file picker of the browser, which accepts several PDFs at once. */
	function pick() {
		picker?.click();
	}

	function picked(event: Event & { currentTarget: HTMLInputElement }) {
		add(event.currentTarget.files);
		// Emptied so choosing the same file again is a new upload.
		event.currentTarget.value = '';
	}

	function dropped(event: DragEvent) {
		event.preventDefault();
		over = false;
		add(event.dataTransfer?.files);
	}

	/**
	 * Puts one line on the screen per file the student chose, in that order, and starts
	 * what fits: every file is visible from the moment it was chosen, and the ones over
	 * the limit wait their turn at zero.
	 */
	function add(files: FileList | null | undefined) {
		if (!files || files.length === 0) return;
		const added = [...files].map((file) => ({ key: ++uploadKey, file, progress: 0, started: false }));
		uploads = [...uploads, ...added];
		pump();
	}

	/** Starts uploads while fewer than MAX_IN_FLIGHT are running. */
	function pump() {
		for (const upload of uploads) {
			if (inFlight >= MAX_IN_FLIGHT) return;
			if (upload.started) continue;
			upload.started = true;
			void send(upload);
		}
	}

	async function send(upload: Upload) {
		inFlight++;
		const { key, file } = upload;
		try {
			const result = await uploadDocument(id, file, (fraction) => {
				uploads = uploads.map((u) => (u.key === key ? { ...u, progress: fraction } : u));
			});
			if (result.status === 201 && result.document) {
				// The PDF takes its place in the loaded page, as processing, so the student
				// sees where it landed (the plan's ordering assumption).
				const items = [...first.items, result.document].sort((a, b) => byName.compare(a.name, b.name));
				first = { ...first, items };
				documents = 'ready';
			} else if (result.status === 401) {
				// The session is gone: the next read through the typed client redirects.
				void load();
			} else {
				const code = result.problem?.code;
				notice.show(code && code in errorMessages ? errorMessages[code as ErrorCode] : errorMessages.internal_error);
			}
		} catch {
			// The upload never answered: nothing was stored (RF-15).
			notice.show('O envio falhou, tente de novo.');
		} finally {
			uploads = uploads.filter((u) => u.key !== key);
			inFlight--;
			pump();
		}
	}

	/** A PDF the student has to look at comes first, outside the alphabetical order. */
	function attentionFirst(a: Document, b: Document): number {
		const weight = (d: Document) => (d.status === 'rejected' ? 0 : 1);
		return weight(a) - weight(b) || byName.compare(a.name, b.name);
	}

	function pages(document: Document): string {
		if (document.status === 'rejected') return `Recusado: ${rejectionMessages[document.rejection_reason ?? 'processing_failed']}`;
		if (document.status === 'processing') return 'processando…';
		return document.page_count === 1 ? '1 página' : `${document.page_count} páginas`;
	}

	function openRename() {
		menuOpen = false;
		renaming = true;
	}

	const emptyDocuments = $derived(documents === 'ready' && first.items.length === 0);
	const searching = $derived(searched !== '' || q !== '');
	// The search field and the "Enviar PDFs" of the header belong to a subject that already
	// holds a PDF: a student with none gets the invitation instead, which carries its own
	// button (docs/wireframes.md).
	const chrome = $derived(documents === 'ready' && (!emptyDocuments || searching));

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
					aria-expanded={menuOpen}
					onclick={() => (menuOpen = !menuOpen)}
				>
					⋯
				</button>
				{#if menuOpen}
					<ul class="menu-items" aria-label="Ações da disciplina">
						<li>
							<button class="menu-item label-m" type="button" onclick={openRename}>Renomear</button>
						</li>
					</ul>
				{/if}
			</div>
		</header>

		<section
			class="documents"
			class:over
			aria-labelledby="documents-title"
			ondragover={(event) => {
				event.preventDefault();
				over = true;
			}}
			ondragleave={() => (over = false)}
			ondrop={dropped}
		>
			<header class="title-row">
				<h2 class="heading-h2" id="documents-title">PDFs ({subject.document_count})</h2>
				{#if chrome}
					<button class="button button-primary" type="button" onclick={pick}>Enviar PDFs</button>
				{/if}
			</header>

			<!-- The picker of the browser, opened by the buttons above and below. -->
			<input
				bind:this={picker}
				class="visually-hidden"
				type="file"
				name="file"
				accept="application/pdf,.pdf"
				multiple
				tabindex="-1"
				aria-hidden="true"
				onchange={picked}
			/>

			{#if documents === 'failed'}
				<p class="alert alert-danger" role="alert">
					<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
						>Não foi possível carregar</span
					>
				</p>
				<button class="button button-primary" type="button" onclick={() => loadDocuments(q)}>
					Tentar de novo
				</button>
			{:else}
				{#if chrome}
					<div class="field search">
						<label class="field-label visually-hidden" for="document-search">Buscar PDF</label>
						<div class="field-control">
							<input
								id="document-search"
								name="q"
								type="search"
								autocomplete="off"
								spellcheck="false"
								placeholder="Buscar PDF…"
								bind:value={q}
								oninput={(event) => loadDocuments(event.currentTarget.value)}
							/>
						</div>
					</div>
				{/if}

				{#if uploads.length > 0}
					<ul class="list uploads" aria-label="Envios em andamento">
						{#each uploads as upload (upload.key)}
							<li class="list-row upload">
								<span class="name">enviando {upload.file.name}</span>
								<progress
									class="progress"
									max="1"
									value={upload.progress}
									aria-label="Progresso do envio de {upload.file.name}"
								></progress>
							</li>
						{/each}
					</ul>
				{/if}

				{#if documents === 'loading'}
					<ul class="list" aria-label="Carregando os PDFs">
						{#each [...Array(3).keys()] as index (index)}
							<li class="list-row" aria-hidden="true"><span class="waiting-row"></span></li>
						{/each}
					</ul>
				{:else if emptyDocuments && searching}
					<p class="body-m nothing">Nada encontrado para '{searched}'</p>
					<button class="button button-secondary" type="button" onclick={clearSearch}>Limpar busca</button>
				{:else if emptyDocuments}
					<section class="start" aria-labelledby="start-title">
						<h3 class="heading-h3" id="start-title">Envie o primeiro PDF da disciplina</h3>
						<p class="body-m">As questões são tiradas dele. Arraste os arquivos para cá ou</p>
						<button class="button button-primary" type="button" onclick={pick}>Escolher PDFs</button>
						<p class="body-s secondary">Só PDFs com texto selecionável (não escaneados), de até 20&nbsp;MB.</p>
					</section>
				{:else}
					<button class="drop" type="button" onclick={pick}>
						Solte os PDFs aqui ou escolha os arquivos. Só PDFs com texto selecionável.
					</button>
					<!-- A new first page - a search, or an upload that landed - re-seeds the pages. -->
					{#key first}
						<PaginatedList
							{first}
							{fetchPage}
							label="PDFs"
							order={attentionFirst}
							row={documentRow}
							waiting={waitingRow}
						/>
					{/key}
				{/if}
			{/if}
		</section>
	{/if}
</div>

{#snippet documentRow(document: Document)}
	<div class="document" class:rejected={document.status === 'rejected'}>
		<span class="name">{document.name}</span>
		<span class="state body-s">{pages(document)}</span>
	</div>
{/snippet}

{#snippet waitingRow()}
	<span class="waiting-row"></span>
{/snippet}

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
	.documents {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-4);
		width: 100%;
	}
	.search {
		width: 100%;
	}
	.nothing {
		color: var(--color-text-secondary);
	}
	.drop {
		width: 100%;
		padding: var(--space-4);
		border: 1px dashed var(--color-border-default);
		border-radius: var(--radius-md);
		background: transparent;
		color: var(--color-text-secondary);
		text-align: center;
		cursor: pointer;
		touch-action: manipulation;
		transition-property: border-color, color;
		transition-duration: 120ms;
	}
	.drop:hover,
	.documents.over .drop {
		border-color: var(--color-border-strong);
		color: var(--color-text-primary);
	}
	@media (prefers-reduced-motion: reduce) {
		.drop {
			transition-duration: 0ms;
		}
	}
	.uploads {
		width: 100%;
	}
	.upload,
	.document {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: var(--space-4);
		width: 100%;
	}
	.name {
		/* A long filename wraps instead of pushing the state off the row. */
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.state {
		flex: none;
		color: var(--color-text-secondary);
		font-variant-numeric: tabular-nums;
	}
	.document.rejected .state {
		color: var(--color-text-danger);
	}
	.progress {
		/* Takes the free space of its row, which keeps the bar token-sized. */
		flex: 1 1 auto;
		min-width: 0;
		max-width: 40%;
		height: var(--space-2);
	}
	.start {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: var(--space-3);
		width: 100%;
		padding: var(--space-16) var(--space-4);
		border: 1px dashed var(--color-border-default);
		border-radius: var(--radius-md);
		text-align: center;
	}
</style>
