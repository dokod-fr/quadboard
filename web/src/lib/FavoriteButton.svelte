<script lang="ts">
	import { Star } from "@lucide/svelte";
	import { favorites } from "./favorites.svelte";
	import type { Resource } from "./types";

	let { app }: { app: Resource } = $props();
	let active = $derived(favorites.has(app.ID));
</script>

<button
	type="button"
	class:active
	aria-pressed={active}
	aria-label="Favori : {app.Name}"
	title={active ? "Retirer des favoris" : "Ajouter aux favoris"}
	onclick={() => favorites.toggle(app.ID)}
>
	<Star size={18} fill={active ? "currentColor" : "none"} />
</button>

<style>
	button {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 44px;
		height: 44px;
		border: 0;
		border-radius: 10px;
		background: none;
		color: var(--text-muted);
	}
	button.active {
		color: var(--favorite-color);
	}
</style>
