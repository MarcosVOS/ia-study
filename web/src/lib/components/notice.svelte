<script lang="ts">
	// The one live region of the logged-in screens (item 0009 door 6). It is in the
	// document before any action and stays there empty, because a region inserted
	// together with its text is not announced; polite, so it waits for a pause instead
	// of interrupting, and it never takes the focus.
	import { notice } from '#lib/notice.svelte.js';
</script>

<p class="notice body-s" role="status" aria-live="polite">
	{#if notice.text}<span class="notice-text">{notice.text}</span>{/if}
</p>

<style>
	.notice {
		position: fixed;
		inset-inline: 0;
		/* Clear of the home indicator on a notched phone. */
		bottom: calc(var(--space-6) + env(safe-area-inset-bottom));
		display: flex;
		justify-content: center;
		margin: 0;
		/* Empty, it must not sit over the content underneath it. */
		pointer-events: none;
	}
	.notice-text {
		padding: var(--space-3) var(--space-4);
		border-radius: var(--radius-md);
		border: 1px solid var(--color-border-default);
		background: var(--color-bg-surface);
		color: var(--color-text-primary);
	}
</style>
