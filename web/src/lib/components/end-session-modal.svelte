<script lang="ts">
	// M-05 Encerrar sessão (US-17, RF-32): a confirmação de desistir da sessão, aberta por
	// T-09, pelo bloco de T-06 e por M-04. A frame 16:890 da página "Modais" dá a
	// composição: o título, a frase com o que foi respondido e o que volta a ser inédito,
	// a linha que lembra que sair da tela não encerra, e as ações numa linha só, com
	// "Cancelar" à esquerda e "Encerrar sessão" à direita.
	//
	// Um <dialog> nativo, como as outras confirmações, então a camada de cima, o fundo, a
	// contenção do foco e o Esc vêm do navegador; "Cancelar" tem o foco inicial, para que
	// um Enter perdido feche em vez de encerrar.
	//
	// Os estados "encerrando" e "falha ao encerrar" não têm frame própria: seguem a forma
	// que M-02 dá aos mesmos estados - a ação desabilitada com o giro enquanto a chamada
	// corre, e o alerta acima das ações quando falha -, e o desenho é dívida do item 0027.
	// O rótulo não vira "Tentar de novo" como no M-02: aqui a ação que falhou é a mesma
	// que a frame nomeia, e é assim que T-09 trata a falha de gravar a resposta.
	import { onMount, tick } from 'svelte';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';

	interface Props {
		/** Quantas questões da sessão já têm resposta. */
		answeredCount: number;
		/** Quantas ainda não têm, que são as que voltam a ser inéditas. */
		remainingCount: number;
		/** Encerra. A tela é dona da rota e de para onde o sucesso leva. */
		confirm: () => Promise<{ ok: boolean }>;
		/** A modal fechou: a tela para de desenhá-la. */
		onclose: () => void;
	}

	let { answeredCount, remainingCount, confirm, onclose }: Props = $props();

	const id = $props.id();
	let dialog = $state<HTMLDialogElement>();
	let cancelButton = $state<HTMLButtonElement>();
	let pending = $state(false);
	let message = $state('');

	/** Sem nenhuma resposta a sessão é apagada, e o texto diz isso (docs/wireframes.md). */
	const nothingAnswered = $derived(answeredCount === 0);
	/**
	 * O que volta a ser inédito, concordando: uma questão sozinha é singular, e a frase
	 * de M-05 é lida justamente quando falta pouco.
	 */
	const unseenAgain = $derived(
		remainingCount === 1
			? 'a questão sem resposta volta a ser inédita'
			: `as ${remainingCount} questões sem resposta voltam a ser inéditas`
	);

	onMount(async () => {
		dialog?.showModal();
		await tick();
		cancelButton?.focus();
	});

	async function end(): Promise<void> {
		if (pending) return;
		pending = true;
		message = '';
		try {
			const { ok } = await confirm();
			if (ok) {
				dialog?.close();
				return;
			}
			message = 'Não foi possível encerrar';
		} catch {
			message = 'Não foi possível encerrar';
		} finally {
			pending = false;
		}
	}
</script>

<dialog class="modal" bind:this={dialog} aria-labelledby="{id}-title" onclose={onclose}>
	<div class="modal-body">
		<h2 class="heading-h2" id="{id}-title">Encerrar a sessão?</h2>
		<p class="body-m secondary">
			{#if nothingAnswered}
				Você não respondeu nenhuma questão, então a sessão vai ser apagada e {unseenAgain}.
			{:else}
				Você respondeu {answeredCount} de {answeredCount + remainingCount}. As respostas ficam no
				histórico; {unseenAgain}.
			{/if}
		</p>
		<p class="body-m secondary">
			Para parar e continuar depois, não precisa encerrar: só saia da tela.
		</p>

		{#if message}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span>{message}</span>
			</p>
		{/if}

		<footer class="modal-actions">
			<button
				class="button button-secondary"
				type="button"
				bind:this={cancelButton}
				onclick={() => dialog?.close()}
			>
				Cancelar
			</button>
			<button
				class="button button-primary"
				type="button"
				disabled={pending}
				aria-busy={pending}
				onclick={end}
			>
				{#if pending}
					<img class="spinner" src={loader} alt="" width="20" height="20" aria-hidden="true" />
				{/if}
				Encerrar sessão
			</button>
		</footer>
	</div>
</dialog>
