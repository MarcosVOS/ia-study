<script lang="ts">
	// T-13 Conta (US-03, US-05): the email, the logout and the deletion. The confirmation
	// is M-08, the first modal of the product (door 4): a native <dialog>, so the top
	// layer, the backdrop, the focus containment and Esc come from the browser.
	import { onMount, tick } from 'svelte';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';
	import { loadPage } from '#lib/navigation.js';

	let view = $state<'loading' | 'failed' | 'ready'>('loading');
	let email = $state('');
	let dialog = $state<HTMLDialogElement>();
	let password = $state('');
	let showPassword = $state(false);
	let pending = $state(false);
	let fieldError = $state('');
	let message = $state('');
	let cancelButton = $state<HTMLButtonElement>();
	let passwordInput = $state<HTMLInputElement>();

	onMount(load);

	async function load() {
		view = 'loading';
		try {
			const { data, response } = await api.GET('/users/me');
			// A 401 is the API client's job: it sends the browser to the login (RF-05).
			if (response.status === 401) return;
			if (!response.ok || !data) {
				view = 'failed';
				return;
			}
			email = data.email;
			view = 'ready';
		} catch {
			view = 'failed';
		}
	}

	// A new page, so going back does not reopen a screen of the account that is gone.
	async function logOut() {
		try {
			await api.DELETE('/sessions/current');
		} finally {
			loadPage('/entrar');
		}
	}

	async function openDeletion() {
		password = '';
		showPassword = false;
		fieldError = '';
		message = '';
		dialog?.showModal();
		await tick();
		cancelButton?.focus();
	}

	async function deleteAccount(event: SubmitEvent) {
		event.preventDefault();
		pending = true;
		fieldError = '';
		message = '';
		try {
			const { error, response } = await api.POST('/users/me/deletion', { body: { password } });
			if (response.ok) {
				loadPage('/entrar');
				return;
			}
			if (error?.code === 'validation_failed') {
				const code = error.errors?.find((f) => f.field === 'password')?.code;
				fieldError = code === 'invalid_password' ? 'Senha incorreta.' : 'Preencha este campo.';
				// The field with the error takes the focus, as T-04 does, so it is announced
				// and the student types again without hunting for it.
				passwordInput?.focus();
			} else {
				message = toUserError(error).message;
			}
		} catch (e) {
			message = toUserError(e).message;
		} finally {
			pending = false;
		}
	}
</script>

{#if view === 'loading'}
	<p class="body-m secondary" role="status">Carregando…</p>
{:else if view === 'failed'}
	<div class="account">
		<h1>Conta</h1>
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" /><span>Não foi possível carregar. Tente de novo.</span>
		</p>
		<button class="button button-primary" type="button" onclick={load}>Tentar de novo</button>
	</div>
{:else}
	<div class="account">
		<h1>Conta</h1>
		<p class="body-m">E-mail: {email}</p>
		<button class="button button-secondary" type="button" onclick={logOut}>Sair</button>
		<section class="danger" aria-labelledby="deletion-title">
			<h2 class="heading-h2" id="deletion-title">Excluir conta</h2>
			<p class="body-m secondary">Apaga todos os seus dados. Não pode ser desfeito.</p>
			<button class="button button-secondary" type="button" onclick={openDeletion}>Excluir conta</button>
		</section>
	</div>
{/if}

<dialog class="modal" bind:this={dialog} aria-labelledby="deletion-modal-title">
	<form class="modal-body" onsubmit={deleteAccount} novalidate>
		<h2 class="heading-h2" id="deletion-modal-title">Excluir conta</h2>
		<p class="body-m">Vão ser apagados: disciplinas, PDFs, questões, sessões, respostas e reportes.</p>
		<p class="body-m">Não pode ser desfeito.</p>
		{#if message}
			<p class="alert alert-danger" role="alert"><img src={alertCircle} alt="" width="18" height="18" /><span>{message}</span></p>
		{/if}
		<div class="field">
			<label class="field-label" for="deletion-password">Digite sua senha para confirmar</label>
			<div class="field-control">
				<input
					id="deletion-password"
					name="password"
					type={showPassword ? 'text' : 'password'}
					autocomplete="current-password"
					bind:this={passwordInput}
					bind:value={password}
					oninput={() => (fieldError = '')}
					aria-invalid={fieldError ? 'true' : undefined}
					aria-describedby={fieldError ? 'deletion-password-error' : undefined}
				/>
				<button class="field-action" type="button" onclick={() => (showPassword = !showPassword)}>
					{showPassword ? 'Ocultar' : 'Mostrar'}
				</button>
			</div>
			{#if fieldError}<p class="field-error" id="deletion-password-error">{fieldError}</p>{/if}
		</div>
		<footer class="modal-actions">
			<button class="button button-secondary" type="button" bind:this={cancelButton} onclick={() => dialog?.close()}>
				Cancelar
			</button>
			<button class="button button-secondary" type="submit" disabled={!password || pending} aria-busy={pending}>
				{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" />{/if}
				Excluir conta de vez
			</button>
		</footer>
	</form>
</dialog>

<style>
	.account {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-5);
	}
	.secondary {
		color: var(--color-text-secondary);
	}
	.danger {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-3);
		width: 100%;
		margin-top: var(--space-5);
		padding-top: var(--space-5);
		border-top: 1px solid var(--color-border-default);
	}
</style>
