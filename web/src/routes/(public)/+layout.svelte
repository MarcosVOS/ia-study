<script lang="ts">
	// T-01 and T-02 share the brand panel of the design; the form fills the rest.
	import bookOpen from '#lib/assets/icons/book-open-24.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
</script>

<div class="auth">
	<aside class="brand">
		<p class="logo">
			<img src={bookOpen} alt="" width="24" height="24" />
			<span class="heading-h2">IA Study</span>
		</p>
		<p class="claim display-l">
			<span>Descubra o que você</span>
			<span>não entendeu</span>
			<span class="highlight">antes da prova.</span>
		</p>
		<ol class="steps">
			<li><span class="num label-s">1</span><span class="body-m">Envie os PDFs da disciplina</span></li>
			<li><span class="num label-s">2</span><span class="body-m">Responda questões geradas do material</span></li>
			<li>
				<span class="num label-s">3</span><span class="body-m">Errou? Veja a explicação com a página citada</span>
			</li>
		</ol>
	</aside>
	<main class="form-area">
		<div class="form-column">{@render children()}</div>
	</main>
</div>

<style>
	.auth {
		display: flex;
		min-height: 100vh;
	}
	.brand {
		flex: none;
		width: 600px;
		display: flex;
		flex-direction: column;
		justify-content: space-between;
		gap: var(--space-8);
		padding: var(--space-16);
		background: var(--color-bg-accent-strong);
		color: var(--color-text-on-accent);
	}
	.logo {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.claim {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: var(--space-1);
	}
	.highlight {
		padding: 0 var(--space-2);
		border-radius: var(--radius-xs);
		background: var(--color-bg-highlight);
		color: var(--color-text-primary);
	}
	.steps {
		display: flex;
		flex-direction: column;
		gap: 14px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.steps li {
		display: flex;
		align-items: center;
		gap: var(--space-3);
	}
	.num {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 28px;
		height: 28px;
		border: 1px solid var(--color-text-on-accent);
		border-radius: var(--radius-full);
	}
	.form-area {
		flex: 1;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: var(--space-10) var(--space-4);
	}
	.form-column {
		width: 360px;
		max-width: 100%;
	}
	/* Narrow screens: the form alone, full width (wireframes, "Tela estreita"). */
	@media (max-width: 960px) {
		.brand {
			display: none;
		}
	}
</style>
