<script lang="ts">
	import type { Component } from "svelte";
	import { loadIcon } from "./icons";
	import type { Resource } from "./types";

	let { app, size = 72 }: { app: Resource; size?: number } = $props();

	// The logo wins, then the Lucide icon, then the first letter of the name:
	// the letter also replaces a logo or an icon that cannot be loaded.
	let failedLogo = $state("");
	let Icon = $state<Component<any> | null>(null);
	let glyph = $derived(Math.round(size * 0.56));

	$effect(() => {
		const label = app.Icon;
		let current = true;
		Icon = null;
		if (label) {
			loadIcon(label).then((icon) => {
				if (current) Icon = icon;
			});
		}
		return () => {
			current = false;
		};
	});
</script>

<span class="tile" style:--size="{size}px" aria-hidden="true">
	{#if app.Logo && app.Logo !== failedLogo}
		<img
			src={app.Logo}
			alt=""
			width={glyph}
			height={glyph}
			onerror={() => (failedLogo = app.Logo)}
		/>
	{:else if Icon}
		<Icon size={glyph} />
	{:else}
		{app.Name.charAt(0).toUpperCase()}
	{/if}
</span>

<style>
	.tile {
		flex: none;
		width: var(--size);
		height: var(--size);
		border-radius: calc(var(--size) * 0.24);
		background: var(--tile-bg);
		color: var(--tile-text);
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: calc(var(--size) * 0.48);
		font-weight: 600;
		line-height: 1;
	}
	.tile :global(svg) {
		color: #1160d0;
	}
	img {
		object-fit: contain;
	}
</style>
