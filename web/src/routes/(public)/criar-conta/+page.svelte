<script lang="ts">
	// T-01 Criar conta (US-01).
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { api } from '#lib/api/client.js';
	import type { FieldErrorCode } from '#lib/api/client.js';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';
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
				fieldErrors.email = 'E-mail já em uso';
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

<form class="auth-form" onsubmit={submit} novalidate>
	<div class="title">
		<h1>Criar conta</h1>
		<p class="body-m secondary">Guarde suas disciplinas e seu histórico.</p>
	</div>

	{#if emailTaken}
		<p class="alert alert-danger" role="alert">
			<img src={alertCircle} alt="" width="18" height="18" />
			<span>
				Este e-mail já está em uso.
				<!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- T-03 is item 0007; the route does not exist yet -->
				<a href="/esqueci-a-senha">Recuperar senha</a>
			</span>
		</p>
	{:else if message}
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
		<label class="field-label" for="password">Senha</label>
		<div class="field-control">
			<input
				id="password"
				type={showPassword ? 'text' : 'password'}
				autocomplete="new-password"
				bind:value={password}
				oninput={() => delete fieldErrors.password}
				aria-invalid={fieldErrors.password ? 'true' : undefined}
				aria-describedby={fieldErrors.password ? 'password-error password-rule' : 'password-rule'}
			/>
			<button class="field-action" type="button" onclick={() => (showPassword = !showPassword)}>
				{showPassword ? 'Ocultar' : 'Mostrar'}
			</button>
		</div>
		<p class="field-helper" id="password-rule">pelo menos 8 caracteres</p>
		{#if fieldErrors.password}<p class="field-error" id="password-error">{fieldErrors.password}</p>{/if}
	</div>

	<button class="button button-primary submit" type="submit" disabled={pending} aria-busy={pending}>
		{#if pending}<img class="spinner" src={loader} alt="" width="20" height="20" />{/if}
		Criar conta
	</button>

	<p class="switch">
		<span class="body-s secondary">Já tem conta?</span>
		<a href={resolve('/(public)/entrar')}>Entrar</a>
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
