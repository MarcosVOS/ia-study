<script lang="ts">
	// T-06 Disciplina (US-08, US-10, US-11): the screen of one subject. It delivers the
	// name, the rename, the delete and the PDFs: the list by page, the search, and one
	// upload per file with its progress. Item 0017 adds the preparation of a session: the
	// session block in its three notice states, and "Nova sessão" with the gate of RF-25.
	// The session in progress itself, with "Retomar" and "Encerrar sessão", arrives with
	// item 0019, and "Refazer as que errei" and the history with items 0023 and 0022.
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { errorMessages } from '#lib/api/errors.js';
	import { uploadDocument } from '#lib/api/upload.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import plus from '#lib/assets/icons/plus.svg';
	import upload from '#lib/assets/icons/upload.svg';
	import type { Document, DocumentList, ErrorCode, Subject } from '#lib/api/client.js';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import DeletePdfModal from '#lib/components/delete-pdf-modal.svelte';
	import DeleteSubjectModal from '#lib/components/delete-subject-modal.svelte';
	import Dropzone from '#lib/components/dropzone.svelte';
	import { channel, type DocumentUpdated } from '#lib/events.svelte.js';
	import PaginatedList from '#lib/components/paginated-list.svelte';
	import PdfRow from '#lib/components/pdf-row.svelte';
	import EndSessionModal from '#lib/components/end-session-modal.svelte';
	import QuizInProgressModal from '#lib/components/quiz-in-progress-modal.svelte';
	import SessionCard from '#lib/components/session-card.svelte';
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

	/** A row of the list: a PDF the API answered, or a file still being sent. */
	type Row = Document | Upload;

	function isUpload(row: Row): row is Upload {
		return 'file' in row;
	}

	let view = $state<'loading' | 'failed' | 'not-found' | 'ready'>('loading');
	let subject = $state<Subject>();
	let menuOpen = $state(false);
	let renaming = $state(false);
	/** M-02 is open (US-09); counting is the re-read of the subject it quotes. */
	let deletingSubject = $state(false);
	let counting = $state(false);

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
	/** The loaded pages belong to the list; a PDF that changed is replaced through it. */
	let list = $state<ReturnType<typeof PaginatedList<Row>>>();
	/** The PDF M-03 is open for; nothing is rendered while it is undefined (US-12). */
	let deleting = $state<Document>();
	/** Whether M-04 is open: "Nova sessão" with the subject already occupied (RF-25). */
	let gateOpen = $state(false);
	/** Whether M-05 is open, from the session block or from M-04 (US-17). */
	let endOpen = $state(false);
	/** Whether M-04 asked for the end, which is what sends the student on to T-07. */
	let endThenNewSession = $state(false);

	onMount(() => {
		void load();
		// The channel says a PDF changed; the list is read again on every connection, so
		// a change that happened while the channel was down is on the screen too
		// (ADR-0018).
		const stopEvents = channel.document(updated);
		const stopOpened = channel.opened(() => void loadDocuments(searched));
		// The preparation ended: the subject is read again, which is where its state
		// lives (ADR-0018, item 0017).
		const stopPreparation = channel.quizPreparation((event) => {
			if (event.subject_id === id) void readSubject();
		});
		// And on every connection, but only while a preparation is there: that is the
		// state that can end while the channel is down, and reading the subject when
		// there is none would be a request that can answer nothing new (ADR-0018).
		const stopReread = channel.opened(() => {
			if (subject?.quiz_preparation) void readSubject();
		});
		return () => {
			stopEvents();
			stopOpened();
			stopPreparation();
			stopReread();
		};
	});

	/**
	 * What the channel's event leads to: the PDF is read from the route of always,
	 * because the event is a notice and the row shows the state the API answers. A read
	 * that fails leaves the row as it is - the student asked for nothing.
	 */
	async function updated(event: DocumentUpdated) {
		if (event.subject_id !== id) return;
		try {
			const { data, response } = await api.GET('/documents/{document_id}', {
				params: { path: { document_id: event.id } }
			});
			if (!response.ok || !data) return;
			list?.replace((row) => !isUpload(row) && row.id === data.id, data);
		} catch {
			// The row keeps what it shows; the next event or the next read repairs it.
		}
	}

	/**
	 * Deletes one PDF (US-12). The row leaves the list this screen does not own, and the
	 * count in the header is the subject's, so the subject is read again; a subject left
	 * with no PDF reads the list again too, which is what turns the screen into the
	 * invitation to send the first (docs/api-map.md#pdfs).
	 */
	async function remove(document_: Document): Promise<{ ok: boolean }> {
		const { response } = await api.DELETE('/documents/{document_id}', {
			params: { path: { document_id: document_.id } }
		});
		if (!response.ok) return { ok: false };
		list?.remove((row) => !isUpload(row) && row.id === document_.id);
		await readSubject();
		if (subject?.document_count === 0) await loadDocuments(searched);
		return { ok: true };
	}

	/** Reads the subject again, for the counts its header shows. */
	async function readSubject(): Promise<void> {
		const { data, response } = await api.GET('/subjects/{subject_id}', {
			params: { path: { subject_id: id } }
		});
		if (response.ok && data) subject = data;
	}

	/** "Tentar de novo" on the notice: the same preparation, with the PDFs it kept (RF-22). */
	async function retryPreparation(): Promise<{ ok: boolean }> {
		const preparation = subject?.quiz_preparation;
		if (!preparation) return { ok: false };
		const { response } = await api.POST('/subjects/{subject_id}/quiz_preparations', {
			params: { path: { subject_id: id } },
			body: {
				document_ids: preparation.document_ids,
				requested_count: preparation.requested_count
			}
		});
		if (!response.ok) return { ok: false };
		await readSubject();
		return { ok: true };
	}

	/** "Fechar" on the notice: the preparation goes, and the block with it (RF-22). */
	async function closePreparation(): Promise<{ ok: boolean }> {
		const preparation = subject?.quiz_preparation;
		if (!preparation) return { ok: false };
		const { response } = await api.DELETE('/quiz_preparations/{quiz_preparation_id}', {
			params: { path: { quiz_preparation_id: preparation.id } }
		});
		if (!response.ok) return { ok: false };
		await readSubject();
		return { ok: true };
	}

	/**
	 * M-05 confirmed (US-17, RF-32): the session ends, the subject is read again so the
	 * block goes with it, and the student follows what they had asked for - T-07 when
	 * M-04 opened the modal, and T-06 itself otherwise.
	 */
	async function endSession(): Promise<{ ok: boolean }> {
		const session = subject?.quiz_in_progress;
		if (!session) return { ok: false };
		const { response } = await api.PATCH('/quizzes/{quiz_id}', {
			params: { path: { quiz_id: session.id } },
			body: { status: 'completed' }
		});
		if (!response.ok) return { ok: false };
		notice.show('Sessão encerrada');
		if (endThenNewSession) {
			await goto(resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: id }));
			return { ok: true };
		}
		await readSubject();
		return { ok: true };
	}

	/** M-03 confirmed: the PDF goes and the screen says so (docs/wireframes.md). */
	async function confirmDelete(document_: Document): Promise<{ ok: boolean }> {
		const out = await remove(document_);
		if (out.ok) notice.show('PDF apagado');
		return out;
	}

	/**
	 * A tab coming back to the front while the channel is down reads the list again, so
	 * the student is never stuck with a state that changed meanwhile (ADR-0018).
	 */
	function refocused() {
		if (!channel.connected) void loadDocuments(searched);
	}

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

	/**
	 * The order of frame 9:334: a refused PDF first, then what is being sent, then the
	 * rest alphabetically. The two at the top are what needs the student.
	 */
	function attentionFirst(a: Row, b: Row): number {
		const weight = (row: Row) => {
			if (isUpload(row)) return 1;
			return row.status === 'rejected' ? 0 : 2;
		};
		return weight(a) - weight(b) || byName.compare(rowName(a), rowName(b));
	}

	function rowName(row: Row): string {
		return isUpload(row) ? row.file.name : row.name;
	}

	function detail(document: Document): string {
		if (document.status === 'rejected') {
			return `Recusado: ${rejectionMessages[document.rejection_reason ?? 'processing_failed']}`;
		}
		if (document.status === 'processing') return 'Extraindo o texto do PDF';
		return document.page_count === 1 ? '1 página' : `${document.page_count} páginas`;
	}

	function openRename() {
		menuOpen = false;
		renaming = true;
	}

	/**
	 * M-02 opens over the screen and reads the subject again, so the count it quotes is
	 * the current one and not the one the screen loaded minutes ago ("Busca as contagens
	 * ao abrir", docs/wireframes.md M-02). While that read is in flight the count waits;
	 * a read that fails leaves the count the screen already held, because the student
	 * asked to delete and not to refresh.
	 */
	function openDelete() {
		menuOpen = false;
		deletingSubject = true;
		counting = true;
		void readSubject().finally(() => (counting = false));
	}

	/**
	 * M-02 confirmed: the disciplina goes with everything under it and the student lands
	 * on T-05, which lists the subjects again without it (US-09, docs/wireframes.md).
	 */
	async function confirmDeleteSubject(): Promise<{ ok: boolean }> {
		const { response } = await api.DELETE('/subjects/{subject_id}', {
			params: { path: { subject_id: id } }
		});
		if (!response.ok) return { ok: false };
		notice.show('Disciplina apagada');
		await goto(resolve('/(app)'));
		return { ok: true };
	}

	const emptyDocuments = $derived(documents === 'ready' && first.items.length === 0);
	const searching = $derived(searched !== '' || q !== '');
	// The search field and the "Enviar PDFs" of the header belong to a subject that already
	// holds a PDF: a student with none gets the invitation instead, which carries its own
	// button (docs/wireframes.md).
	const chrome = $derived(documents === 'ready' && (!emptyDocuments || searching));
	/**
	 * Whether the subject is occupied, which is the gate of RF-25: a session to finish or
	 * a preparation running. A notice that failed or exhausted the material occupies
	 * nothing - the next preparation replaces it (invariant 8).
	 */
	const occupied = $derived(
		Boolean(subject?.quiz_in_progress) || subject?.quiz_preparation?.status === 'running'
	);
	/**
	 * The "Praticar" block waits for a PDF: with none there is nothing to practise yet,
	 * and the screen is only the invitation to send the first one (AC 56, frame 31:1333).
	 */
	const practicable = $derived((subject?.document_count ?? 0) > 0 || uploads.length > 0);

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

<svelte:window onkeydown={(event) => event.key === 'Escape' && (menuOpen = false)} onfocus={refocused} />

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
					class="button button-secondary menu-button"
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
						<li>
							<button class="menu-item label-m" type="button" onclick={openDelete}>
								Apagar disciplina
							</button>
						</li>
					</ul>
				{/if}
			</div>
		</header>

		{#if subject.quiz_preparation}
			<!-- The three notice states of the preparation (RF-22, RF-23), in the place
			     frame 9:334 draws the session block. -->
			<SessionCard
				subjectId={id}
				preparation={subject.quiz_preparation}
				retry={retryPreparation}
				close={closePreparation}
			/>
		{/if}

		{#if subject.quiz_in_progress}
			<!-- The session the student left half way, in the In progress variant frame
			     9:334 draws: how much is left, and the two ways out of it (US-16, US-17). -->
			<SessionCard
				subjectId={id}
				session={subject.quiz_in_progress}
				end={() => (endOpen = true)}
			/>
		{/if}

		{#if practicable}
			<section class="practice" aria-labelledby="practice-title">
				<h2 class="heading-h3" id="practice-title">Praticar</h2>
				<div class="practice-actions">
					<!-- Frame 9:334 draws both ways into a session as secondary buttons carrying
					     their icon: the screen's primary action is sending PDFs, which is what
					     this one is for. -->
					{#if occupied}
						<!-- RF-25: the route is never called while the subject is occupied; the
						     student chooses what to do with what is already there. -->
						<button class="button button-secondary" type="button" onclick={() => (gateOpen = true)}>
							<img src={plus} data-icon="plus" alt="" width="16" height="16" aria-hidden="true" />Nova sessão
						</button>
					{:else}
						<a
							class="button button-secondary"
							href={resolve('/(app)/disciplinas/[subject_id]/nova-sessao', { subject_id: id })}
						>
							<img src={plus} data-icon="plus" alt="" width="16" height="16" aria-hidden="true" />Nova sessão</a
						>
					{/if}
				</div>
				<!-- A entrada do histórico, que o item 0022 passou a ter para onde levar. -->
				<a
					class="history-link"
					href={resolve('/(app)/disciplinas/[subject_id]/historico', { subject_id: id })}
				>
					Histórico de sessões
				</a>
			</section>
		{/if}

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
			{#if chrome}
				<header class="title-row">
					<h2 class="heading-h2" id="documents-title">PDFs</h2>
					<span class="count body-m">{subject.document_count}</span>
					<button class="button button-secondary" type="button" onclick={pick}>
						<img src={upload} alt="" width="20" height="20" aria-hidden="true" />Enviar PDFs
					</button>
				</header>
			{/if}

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

				{#if documents === 'loading'}
					<ul class="list" aria-label="Carregando os PDFs">
						{#each [...Array(3).keys()] as index (index)}
							<li class="list-row" aria-hidden="true"><span class="waiting-row"></span></li>
						{/each}
					</ul>
				{:else if emptyDocuments && searching}
					<p class="body-m nothing">Nada encontrado para '{searched}'</p>
					<button class="button button-secondary" type="button" onclick={clearSearch}>Limpar busca</button>
				{:else if emptyDocuments && uploads.length === 0}
					<Dropzone variant="empty" choose={pick} {over} />
				{:else}
					<Dropzone choose={pick} {over} />
					<!-- A new first page - a search, or an upload that landed - re-seeds the pages. -->
					{#key first}
						<PaginatedList
							bind:this={list}
							{first}
							{fetchPage}
							label="PDFs"
							order={attentionFirst}
							row={documentRow}
							waiting={waitingRow}
							extra={uploads}
						/>
					{/key}
				{/if}
			{/if}
		</section>
	{/if}
</div>

{#snippet documentRow(row: Row)}
	{#if isUpload(row)}
		<PdfRow name={row.file.name} state="uploading" detail="Enviando…" progress={row.progress} />
	{:else}
		<PdfRow
			name={row.name}
			state={row.status}
			detail={detail(row)}
			remove={() => (deleting = row)}
			close={() => void remove(row)}
		/>
	{/if}
{/snippet}

{#snippet waitingRow()}
	<span class="waiting-row"></span>
{/snippet}

{#if renaming && subject}
	<SubjectNameModal title="Renomear" initialName={subject.name} save={rename} onclose={() => (renaming = false)} />
{/if}

{#if deleting}
	{@const document_ = deleting}
	<DeletePdfModal
		name={document_.name}
		confirm={() => confirmDelete(document_)}
		onclose={() => (deleting = undefined)}
	/>
{/if}

{#if deletingSubject && subject}
	<DeleteSubjectModal
		name={subject.name}
		documentCount={counting ? undefined : subject.document_count}
		quizCount={counting ? undefined : subject.quiz_count}
		confirm={confirmDeleteSubject}
		onclose={() => (deletingSubject = false)}
	/>
{/if}

{#if gateOpen && subject}
	<!-- The gate of RF-25, in its two variants: a session to finish, or one being
	     prepared (item 0017). -->
	<QuizInProgressModal
		subjectId={id}
		session={subject.quiz_in_progress ?? undefined}
		end={() => {
			gateOpen = false;
			endThenNewSession = true;
			endOpen = true;
		}}
		onclose={() => (gateOpen = false)}
	/>
{/if}

{#if endOpen && subject?.quiz_in_progress}
	<!-- M-05, from the session block or from M-04. Confirmed, the student goes on to what
	     they had asked for, which is T-07 when M-04 opened it (docs/wireframes.md). -->
	<EndSessionModal
		answeredCount={subject.quiz_in_progress.answered_count}
		remainingCount={subject.quiz_in_progress.remaining_count}
		confirm={endSession}
		onclose={() => {
			endOpen = false;
			endThenNewSession = false;
		}}
	/>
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
	/* Frame 9:334: a square button with the surface fill and the border of a secondary
	   action, and the dots in the muted text token. */
	.menu-button {
		width: var(--size-control-md);
		padding: 0;
		color: var(--color-text-muted);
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
	.practice {
		display: flex;
		flex-direction: column;
		gap: var(--space-3);
		width: 100%;
	}

	.practice-actions {
		display: flex;
		flex-wrap: wrap;
		gap: var(--space-3);
	}

	/* "Histórico de sessões >" sob as ações de praticar (frame 9:334). */
	.history-link {
		align-self: flex-start;
	}

	.history-link::after {
		content: ' ›';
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
	/* Frame 9:334: the count sits beside the heading and the button at the far end. */
	.documents .title-row {
		justify-content: flex-start;
		gap: var(--space-2);
	}
	.count {
		color: var(--color-text-muted);
		font-variant-numeric: tabular-nums;
	}
	.documents .title-row .button {
		margin-left: auto;
	}
</style>
