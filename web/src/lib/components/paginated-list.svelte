<script lang="ts" generics="T">
	// The paged list of ADR-0014 (item 0009 door 5): it owns the pages it has appended and
	// the cursor of the next one, and asks for that one when a sentinel after the last row
	// comes into view - an observer and not a scroll handler, which fires on every frame
	// and knows nothing about where the list ends. T-05 is the first of the three lists of
	// docs/wireframes.md to use it; T-06 and T-11 are the same contract.
	//
	// It is seeded from the first page the screen loaded. A screen that changes that page -
	// a new search, a created subject - re-seeds this list by rendering it inside {#key},
	// so there is one way the pages reset and it is the screen's call.
	import type { Snippet } from 'svelte';

	interface Page {
		items: T[];
		next_cursor?: string | null;
	}

	interface Props {
		/** The page the screen already loaded, and what this list starts from. */
		first: Page;
		/** Loads the page after cursor. A failure leaves the list as it is. */
		fetchPage: (cursor: string) => Promise<Page>;
		/** One row. */
		row: Snippet<[T]>;
		/** One waiting row, repeated while a page is in flight. */
		waiting: Snippet;
		/** The accessible name of the list. */
		label: string;
		/**
		 * Orders the rows already loaded. Without it they stay in the order the API
		 * answered, which is the order of RF-19.
		 */
		order?: (a: T, b: T) => number;
		/**
		 * Rows that belong to this list and not to a page: the uploads in flight of T-06,
		 * which the screen owns. They join the paged rows before `order` runs, so the
		 * list has one order and not two.
		 */
		extra?: T[];
	}

	let { first, fetchPage, row, waiting, label, order, extra }: Props = $props();

	// svelte-ignore state_referenced_locally
	let items = $state<T[]>([...first.items]);
	// svelte-ignore state_referenced_locally
	let cursor = $state<string | null>(first.next_cursor ?? null);
	let pending = $state(false);
	let sentinel = $state<HTMLElement>();
	const all = $derived([...(extra ?? []), ...items]);
	const rows = $derived(order ? [...all].sort(order) : all);

	/**
	 * Replaces one row this list has loaded, wherever it is among the pages it appended:
	 * the channel of item 0012 changes a PDF of T-06 the student is watching, and a row
	 * of the second page belongs to this list and not to the screen. Answers whether it
	 * found one; a PDF on no loaded page stays off the screen, because the list has no
	 * keyset position to put it in.
	 */
	export function replace(same: (item: T) => boolean, item: T): boolean {
		const at = items.findIndex(same);
		if (at === -1) return false;
		items = items.with(at, item);
		return true;
	}

	/**
	 * Takes one loaded row out, wherever it is among the pages this list appended: the
	 * delete of item 0013 is the screen's, and the rows are this list's. Answers whether
	 * it found one; a row on no loaded page was never on the screen to take out.
	 */
	export function remove(same: (item: T) => boolean): boolean {
		const at = items.findIndex(same);
		if (at === -1) return false;
		items = [...items.slice(0, at), ...items.slice(at + 1)];
		return true;
	}

	async function next() {
		// The sentinel can report visible again while a page is in flight, and once the
		// last page has landed there is nothing left to ask for.
		if (pending || cursor === null) return;
		pending = true;
		try {
			const page = await fetchPage(cursor);
			items = [...items, ...page.items];
			cursor = page.next_cursor ?? null;
		} catch {
			// The page stays as it is; reaching the end again asks once more.
		} finally {
			pending = false;
		}
	}

	$effect(() => {
		if (!sentinel) return;
		const observer = new IntersectionObserver((entries) => {
			if (entries.some((entry) => entry.isIntersecting)) void next();
		});
		observer.observe(sentinel);
		return () => observer.disconnect();
	});
</script>

<ul class="list" aria-label={label}>
	{#each rows as item (item)}
		<li class="list-row">{@render row(item)}</li>
	{/each}
	{#if pending}
		<li class="list-row" aria-hidden="true">{@render waiting()}</li>
		<li class="list-row" aria-hidden="true">{@render waiting()}</li>
	{/if}
</ul>
{#if cursor !== null}
	<!-- After the last row: reaching it is what asks for the next page. -->
	<div bind:this={sentinel} class="sentinel" aria-hidden="true"></div>
{/if}
