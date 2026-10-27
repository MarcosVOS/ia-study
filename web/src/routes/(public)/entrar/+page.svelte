<script lang="ts">
	// T-02 Login (US-02); also where logout and any screen opened without login land.
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import { toUserError } from '#lib/api/errors.js';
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

<h1>Entrar</h1>

<form onsubmit={submit} novalidate>
	{#if message}<p role="alert">{message}</p>{/if}

	<label for="email">E-mail</label>
	<!-- svelte-ignore a11y_autofocus -->
	<input
		id="email"
		type="email"
		autocomplete="email"
		autofocus
		bind:value={email}
		oninput={() => delete fieldErrors.email}
		aria-invalid={fieldErrors.email ? 'true' : undefined}
		aria-describedby={fieldErrors.email ? 'email-error' : undefined}
	/>
	{#if fieldErrors.email}<p id="email-error">{fieldErrors.email}</p>{/if}

	<label for="password">Senha</label>
	<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- T-03 is item 0007; the route does not exist yet -->
	<a href="/esqueci-a-senha">Esqueci a senha</a>
	<input
		id="password"
		type={showPassword ? 'text' : 'password'}
		autocomplete="current-password"
		bind:value={password}
		oninput={() => delete fieldErrors.password}
		aria-invalid={fieldErrors.password ? 'true' : undefined}
		aria-describedby={fieldErrors.password ? 'password-error' : undefined}
	/>
	<button type="button" onclick={() => (showPassword = !showPassword)}>{showPassword ? 'Ocultar' : 'Mostrar'}</button>
	{#if fieldErrors.password}<p id="password-error">{fieldErrors.password}</p>{/if}

	<button type="submit" disabled={pending}>Entrar</button>
</form>

<p>Não tem conta? <a href={resolve('/(public)/criar-conta')}>Criar conta</a></p>
