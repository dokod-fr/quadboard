<script lang="ts">
	let { health }: { health: string } = $props();
</script>

{#if health === "healthy"}
	<span class="dot" role="img" aria-label="Accessible" title="Accessible"></span>
{:else if health === "unreachable"}
	<!-- Always next to the word "Injoignable" -->
	<span class="dot down" aria-hidden="true"></span>
{/if}

<style>
	.dot {
		flex: none;
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--ok-color);
	}
	.down {
		background: var(--down-color);
	}
</style>
