<script lang="ts">
	// T-02 Login (US-02); also where logout and any screen opened without login land.
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';
	import { safeNext } from '#lib/auth/next.js';

	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let pending = $state(false);
	let fieldErrors = $state<Record<string, string>>({});
	let message = $state('');

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		pending = true;
		fieldErrors = {};
		message = '';
		try {
			const { error, response } = await api.POST('/sessions', { body: { email, password } });
			if (response.ok) {
				// eslint-disable-next-line svelte/no-navigation-without-resolve -- any app path, checked by safeNext
				await goto(safeNext(new URLSearchParams(location.search).get('next')));
				return;
			}
			password = '';
			if (error?.code === 'invalid_credentials') {
				message = 'E-mail ou senha inválidos.';
			} else if (error?.code === 'too_many_attempts') {
				message = 'Muitas tentativas. Tente de novo em 15 minutos.';
			} else if (error?.code === 'validation_failed') {
				for (const f of error.errors ?? []) fieldErrors[f.field] = 'Preencha este campo.';
			} else {
				message = toUserError(error).message;
			}
		} catch (e) {
			password = '';
			message = toUserError(e).message;
		} finally {
			pending = false;
		}
	}
</script>

<form class="auth-form" onsubmit={submit} novalidate>
	<div class="title">
		<h1>Entrar</h1>
		<p class="body-m secondary">Continue de onde parou nas suas disciplinas.</p>
	</div>

	{#if message}
		<p class="alert alert-danger" role="alert"><img src={alertCircle} alt="" width="18" height="18" /><span>{message}</span></p>
	{/if}

	<div class="field">
		<label class="field-label" for="email">E-mail</label>
		<div class="field-control">
			<!-- svelte-ignore a11y_autofocus -->
			<input
				id="email"
				type="email"
				autocomplete="email"
				placeholder="voce@universidade.edu"
				autofocus
				bind:value={email}
				oninput={() => delete fieldErrors.email}
				aria-invalid={fieldErrors.email ? 'true' : undefined}
				aria-describedby={fieldErrors.email ? 'email-error' : undefined}
			/>
		</div>
		{#if fieldErrors.email}<p class="field-error" id="email-error">{fieldErrors.email}</p>{/if}
	</div>

	<div class="field">
		<div class="field-label-row">
			<label class="field-label" for="password">Senha</label>
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- T-03 is item 0007; the route does not exist yet -->
			<a href="/esqueci-a-senha">Esqueci a senha</a>
		</div>
		<div class="field-control">
			<input
				id="password"
				type={showPassword ? 'text' : 'password'}
				autocomplete="current-password"
				bind:value={password}
				oninput={() => delete fieldErrors.password}
				aria-invalid={fieldErrors.password ? 'true' : undefined}
				aria-describedby={fieldErrors.password ? 'password-error' : undefined}
			/>
			<button class="field-action" type="button" onclick={() => (showPassword = !showPassword)}>
				{showPassword ? 'Ocultar' : 'Mostrar'}
			</button>
		</div>
		{#if fieldErrors.password}<p class="field-error" id="password-error">{fieldErrors.password}</p>{/if}
	</div>

	<button class="button button-primary submit" type="submit" disabled={pending} aria-busy={pending}>
		{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" />{/if}
		Entrar
	</button>

	<p class="switch">
		<span class="body-s secondary">Não tem conta?</span>
		<a href={resolve('/(public)/criar-conta')}>Criar conta</a>
	</p>
</form>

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
	.secondary {
		color: var(--color-text-secondary);
	}
	.submit {
		width: 100%;
	}
	.switch {
		display: flex;
		align-items: flex-start;
		gap: var(--space-1);
	}
</style>
