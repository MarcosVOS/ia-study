<script lang="ts">
	// M-06 Reportar questão (item 0020): a confirmação de US-18, composta como a frame
	// 16:955 desenha - o título, os três motivos nessa ordem, a frase do que o reporte
	// faz e "Cancelar" antes de "Reportar e pular". Um <dialog> nativo, como M-01, M-03 e
	// M-08, então a camada de cima, o fundo, o foco preso e o Esc são do navegador; o
	// foco inicial fica em "Cancelar", que é a convenção de toda confirmação deste
	// produto. Os estados de gravando e de falha não têm frame própria e seguem a forma
	// que M-03 dá aos mesmos (dívida do item 0027).
	import { onMount, tick } from 'svelte';
	import alertCircle from '#lib/assets/icons/alert-circle.svg';
	import loader from '#lib/assets/icons/loader.svg';

	/** Os três motivos de RF-33, na ordem da frame. */
	const reasons = [
		{ value: 'wrong_answer_key', label: 'Gabarito errado' },
		{ value: 'out_of_material', label: 'Fora do material' },
		{ value: 'confusing', label: 'Confusa' }
	] as const;

	type Reason = (typeof reasons)[number]['value'];

	interface Props {
		/** Grava o reporte. A tela é dona da rota e do que o sucesso muda nela. */
		confirm: (reason: Reason) => Promise<{ ok: boolean }>;
		/** O modal fechou: a tela para de renderizá-lo. */
		onclose: () => void;
	}

	let { confirm, onclose }: Props = $props();

	const id = $props.id();
	let dialog = $state<HTMLDialogElement>();
	let cancelButton = $state<HTMLButtonElement>();
	/** O motivo escolhido; sem ele não há o que reportar (AC 3). */
	let chosen = $state<Reason>();
	let pending = $state(false);
	let message = $state('');

	onMount(async () => {
		dialog?.showModal();
		await tick();
		// Cancelar, nunca a ação que não se desfaz: um Enter perdido fecha o modal em vez
		// de reportar a questão.
		cancelButton?.focus();
	});

	async function report() {
		if (!chosen || pending) return;
		pending = true;
		message = '';
		try {
			const { ok } = await confirm(chosen);
			if (ok) {
				dialog?.close();
				return;
			}
			message = 'Não foi possível reportar';
		} catch {
			message = 'Não foi possível reportar';
		} finally {
			pending = false;
		}
	}
</script>

<dialog class="modal" bind:this={dialog} aria-labelledby="{id}-title" onclose={onclose}>
	<div class="modal-body">
		<h2 class="heading-h2" id="{id}-title">Questão com problema</h2>
		<ul class="reasons" aria-label="Motivo do reporte">
			{#each reasons as reason (reason.value)}
				<li>
					<label class="reason body-m">
						<input
							type="radio"
							name="{id}-reason"
							value={reason.value}
							checked={chosen === reason.value}
							disabled={pending}
							onchange={() => (chosen = reason.value)}
						/>
						{reason.label}
					</label>
				</li>
			{/each}
		</ul>
		<p class="body-m secondary">
			A questão sai da sessão e do histórico e não volta a aparecer. O reporte não pode ser
			desfeito.
		</p>
		{#if message}
			<p class="alert alert-danger" role="alert">
				<img src={alertCircle} alt="" width="18" height="18" aria-hidden="true" /><span
					>{message}</span
				>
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
				disabled={!chosen || pending}
				aria-busy={pending}
				onclick={report}
			>
				{#if pending}
					<img class="spinner" src={loader} alt="" width="20" height="20" aria-hidden="true" />
				{/if}
				{message ? 'Tentar de novo' : 'Reportar e pular'}
			</button>
		</footer>
	</div>
</dialog>

<style>
	.reasons {
		display: flex;
		flex-direction: column;
		gap: var(--space-4);
		margin: 0;
		padding: 0;
		list-style: none;
	}

	/* A linha inteira escolhe o motivo, não só o círculo. */
	.reason {
		display: flex;
		align-items: center;
		gap: var(--space-4);
		cursor: pointer;
	}
</style>
