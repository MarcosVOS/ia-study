<script lang="ts">
	// T-01 Criar conta (US-01).
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import type { FieldErrorCode } from '#lib/api/client.js';
	import { fieldMessages, toUserError } from '#lib/api/errors.js';

	let email = $state('');
	let password = $state('');
	let showPassword = $state(false);
	let pending = $state(false);
	let fieldErrors = $state<Record<string, string>>({});
	let message = $state('');
	let emailTaken = $state(false);

	function fieldMessage(field: string, code: FieldErrorCode): string {
		if (code === 'required') return 'Preencha este campo.';
		if (field === 'email') return 'Informe um e-mail válido.';
		if (code === 'too_short') return 'A senha precisa ter pelo menos 8 caracteres.';
		if (code === 'too_long') return 'A senha pode ter até 128 caracteres.';
		return fieldMessages[code];
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		pending = true;
		fieldErrors = {};
		message = '';
		emailTaken = false;
		try {
			const { error, response } = await api.POST('/users', { body: { email, password } });
			if (response.ok) {
				await goto(resolve('/(app)'));
				return;
			}
			if (error?.code === 'validation_failed') {
				for (const f of error.errors ?? []) fieldErrors[f.field] = fieldMessage(f.field, f.code);
			} else if (error?.code === 'email_taken') {
				emailTaken = true;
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

<h1>Criar conta</h1>
<p>Guarde suas disciplinas e seu histórico.</p>

<form onsubmit={submit} novalidate>
	{#if emailTaken}
		<p role="alert">
			Este e-mail já está em uso.
			<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- T-03 is item 0007; the route does not exist yet -->
			<a href="/esqueci-a-senha">Recuperar senha</a>
		</p>
	{:else if message}
		<p role="alert">{message}</p>
	{/if}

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
	<input
		id="password"
		type={showPassword ? 'text' : 'password'}
		autocomplete="new-password"
		bind:value={password}
		oninput={() => delete fieldErrors.password}
		aria-invalid={fieldErrors.password ? 'true' : undefined}
		aria-describedby={fieldErrors.password ? 'password-error password-rule' : 'password-rule'}
	/>
	<button type="button" onclick={() => (showPassword = !showPassword)}>{showPassword ? 'Ocultar' : 'Mostrar'}</button>
	<p id="password-rule">pelo menos 8 caracteres</p>
	{#if fieldErrors.password}<p id="password-error">{fieldErrors.password}</p>{/if}

	<button type="submit" disabled={pending}>Criar conta</button>
</form>

<p>Já tem conta? <a href={resolve('/(public)/entrar')}>Entrar</a></p>
