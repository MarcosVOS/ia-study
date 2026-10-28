<script lang="ts">
	// T-04 Nova senha (US-04): opened from the link in the email. The token arrives in the
	// fragment, which never reaches a server; it leaves the address bar before the first
	// request and travels only in request bodies (door 7).
	import { onMount, tick } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';

	const passwordMessages: Record<string, string> = {
		required: 'Preencha este campo.',
		too_short: 'A senha precisa ter pelo menos 8 caracteres.',
		too_long: 'A senha pode ter até 128 caracteres.'
	};

	let token = '';
	let view = $state<'verifying' | 'invalid' | 'failed' | 'form'>('verifying');
	let password = $state('');
	let showPassword = $state(false);
	let pending = $state(false);
	let fieldError = $state('');
	let message = $state('');
	let passwordInput = $state<HTMLInputElement>();

	onMount(() => {
		token = new URLSearchParams(location.hash.slice(1)).get('token') ?? '';
		history.replaceState(history.state, '', location.pathname + location.search);
		if (token) verify();
		else view = 'invalid';
	});

	async function verify() {
		view = 'verifying';
		try {
			const { response } = await api.POST('/password_resets/verification', { body: { token } });
			view = response.ok ? 'form' : response.status === 404 ? 'invalid' : 'failed';
		} catch {
			view = 'failed';
		}
		if (view === 'form') {
			await tick();
			passwordInput?.focus();
		}
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		pending = true;
		fieldError = '';
		message = '';
		try {
			const { error, response } = await api.POST('/password_resets/redemption', { body: { token, password } });
			if (response.ok) {
				await goto(resolve('/(app)'));
				return;
			}
			if (error?.code === 'password_reset_invalid') {
				view = 'invalid';
			} else if (error?.code === 'validation_failed') {
				const code = error.errors?.find((f) => f.field === 'password')?.code ?? 'required';
				fieldError = passwordMessages[code] ?? passwordMessages.required;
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

{#if view === 'verifying'}
	<div class="auth-form">
		<h1>Nova senha</h1>
		<p class="body-m secondary" role="status">Verificando o link…</p>
	</div>
{:else if view === 'failed'}
	<div class="auth-form">
		<h1>Nova senha</h1>
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" /><span>Não foi possível carregar. Tente de novo.</span>
		</p>
		<button class="button button-primary wide" type="button" onclick={verify}>Tentar de novo</button>
	</div>
{:else if view === 'invalid'}
	<section class="auth-form" aria-labelledby="invalid-title">
		<div class="title">
			<h1 id="invalid-title">Este link não vale mais</h1>
			<p class="body-m secondary">O link expirou ou já foi usado. Peça outro para criar a senha nova.</p>
		</div>
		<a class="button button-primary wide" href={resolve('/(public)/esqueci-a-senha')}>Pedir outro link</a>
	</section>
{:else}
	<form class="auth-form" onsubmit={submit} novalidate>
		<div class="title">
			<h1>Nova senha</h1>
			<p class="body-m secondary">As outras sessões de login vão terminar.</p>
		</div>
		{#if message}
			<p class="alert alert-danger" role="alert"><img src={alertCircle} alt="" width="18" height="18" /><span>{message}</span></p>
		{/if}
		<div class="field">
			<label class="field-label" for="password">Senha nova</label>
			<div class="field-control">
				<input
					id="password"
					name="password"
					type={showPassword ? 'text' : 'password'}
					autocomplete="new-password"
					bind:this={passwordInput}
					bind:value={password}
					oninput={() => (fieldError = '')}
					aria-invalid={fieldError ? 'true' : undefined}
					aria-describedby={fieldError ? 'password-error password-helper' : 'password-helper'}
				/>
				<button class="field-action" type="button" onclick={() => (showPassword = !showPassword)}>
					{showPassword ? 'Ocultar' : 'Mostrar'}
				</button>
			</div>
			{#if fieldError}<p class="field-error" id="password-error">{fieldError}</p>{/if}
			<p class="field-helper" id="password-helper">pelo menos 8 caracteres</p>
		</div>
		<button class="button button-primary wide" type="submit" disabled={pending} aria-busy={pending}>
			{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" />{/if}
			Salvar e entrar
		</button>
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
	.secondary {
		color: var(--color-text-secondary);
	}
	.wide {
		width: 100%;
	}
</style>
