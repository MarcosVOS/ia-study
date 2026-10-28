<script lang="ts">
	// T-03 Recuperar senha (US-04): asks for a link; the answer is the same whether the
	// email has an account or not.
	import { tick } from 'svelte';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import chevronLeft from '#lib/assets/icons/chevron-left.svg';
	import loader from '#lib/assets/icons/loader.svg';

	let email = $state('');
	let sent = $state(false);
	let pending = $state(false);
	let fieldError = $state('');
	let message = $state('');
	let sentHeading = $state<HTMLHeadingElement>();
	let emailInput = $state<HTMLInputElement>();

	async function ask() {
		pending = true;
		fieldError = '';
		message = '';
		try {
			const { error, response } = await api.POST('/password_resets', { body: { email } });
			if (response.ok) {
				if (!sent) {
					sent = true;
					await tick();
					sentHeading?.focus();
				}
				return;
			}
			if (error?.code === 'validation_failed') {
				const code = error.errors?.find((f) => f.field === 'email')?.code;
				fieldError = code === 'required' ? 'Preencha este campo.' : 'Informe um e-mail válido.';
				emailInput?.focus();
			} else {
				message = toUserError(error).message;
			}
		} catch (e) {
			message = toUserError(e).message;
		} finally {
			pending = false;
		}
	}

	function submit(event: SubmitEvent) {
		event.preventDefault();
		ask();
	}
</script>

{#snippet back()}
	<a class="back label-m" href={resolve('/(public)/entrar')}>
		<img src={chevronLeft} alt="" width="16" height="16" />Voltar ao login
	</a>
{/snippet}

{#snippet alert()}
	{#if message}
		<p class="alert alert-danger" role="alert"><img src={alertCircle} alt="" width="18" height="18" /><span>{message}</span></p>
	{/if}
{/snippet}

{#if sent}
	<section class="auth-form" aria-labelledby="sent-title">
		<div class="title">
			<h1 id="sent-title" tabindex="-1" bind:this={sentHeading}>Confira seu e-mail</h1>
			<p class="body-m secondary">
				Se {email} estiver cadastrado, enviamos um link. Ele vale por 1 hora e só pode ser usado uma vez.
			</p>
		</div>
		{@render alert()}
		<div class="again">
			<p class="body-s muted">Não chegou? Veja a caixa de spam ou</p>
			<button class="button button-ghost wide" type="button" onclick={ask} disabled={pending} aria-busy={pending}>
				{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" />{/if}
				Enviar de novo
			</button>
		</div>
		{@render back()}
	</section>
{:else}
	<form class="auth-form" onsubmit={submit} novalidate>
		<div class="title">
			<h1>Recuperar senha</h1>
			<p class="body-m secondary">Enviamos um link para criar uma senha nova.</p>
		</div>
		{@render alert()}
		<div class="field">
			<label class="field-label" for="email">E-mail</label>
			<div class="field-control">
				<!-- svelte-ignore a11y_autofocus -->
				<input
					id="email"
					name="email"
					type="email"
					autocomplete="email"
					spellcheck="false"
					placeholder="aluno@exemplo.com"
					autofocus
					bind:this={emailInput}
					bind:value={email}
					oninput={() => (fieldError = '')}
					aria-invalid={fieldError ? 'true' : undefined}
					aria-describedby={fieldError ? 'email-error' : undefined}
				/>
			</div>
			{#if fieldError}<p class="field-error" id="email-error">{fieldError}</p>{/if}
		</div>
		<button class="button button-primary wide" type="submit" disabled={pending} aria-busy={pending}>
			{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" />{/if}
			Enviar link
		</button>
		{@render back()}
	</form>
{/if}

<style>
	.auth-form {
		display: flex;
		flex-direction: column;
		gap: var(--space-5);
	}
	.title {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.title h1 {
		text-wrap: balance;
	}
	/* Focused by the script when the view changes; the ring stays for keyboard focus. */
	.title h1:focus:not(:focus-visible) {
		outline: none;
	}
	.secondary {
		color: var(--color-text-secondary);
		overflow-wrap: anywhere;
	}
	.muted {
		color: var(--color-text-muted);
	}
	.again {
		display: flex;
		flex-direction: column;
		gap: var(--space-2);
	}
	.wide {
		width: 100%;
	}
	.back {
		display: inline-flex;
		align-items: center;
		align-self: flex-start;
		gap: var(--space-1);
	}
</style>
