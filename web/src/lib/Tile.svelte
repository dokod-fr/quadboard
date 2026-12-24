<script lang="ts">
	import { Info } from "@lucide/svelte";
	import AppIcon from "./AppIcon.svelte";
	import FavoriteButton from "./FavoriteButton.svelte";
	import HealthDot from "./HealthDot.svelte";
	import type { Resource } from "./types";

	let {
		app,
		selected = false,
		showGroup = true,
		onDetails,
	}: { app: Resource; selected?: boolean; showGroup?: boolean; onDetails?: () => void } = $props();

	// A problem takes the place of the group; "Accessible" is only written when there is no group.
	let label = $derived(
		app.Health === "unreachable"
			? "Injoignable"
			: showGroup && app.Group
				? app.DisplayName
				: app.Health === "healthy"
					? "Accessible"
					: "",
	);
</script>

<div class="app" class:selected>
	<a href={app.URL} target="_blank" rel="noopener noreferrer" title={app.Description || undefined}>
		<AppIcon {app} />
		<span class="text">
			<span class="name">{app.Name}</span>
			{#if label}
				<span class="group" class:down={app.Health === "unreachable"}>
					<HealthDot health={app.Health} />
					{label}
				</span>
			{/if}
		</span>
	</a>
	<span class="corner right"><FavoriteButton {app} /></span>
	{#if onDetails}
		<button
			type="button"
			class="corner left"
			aria-label="Détails de {app.Name}"
			title="Détails"
			onclick={onDetails}
		>
			<Info size={18} />
		</button>
	{/if}
</div>

<style>
	.app {
		position: relative;
		border-radius: 16px;
	}
	.app:hover,
	.app.selected {
		background: var(--hover-bg);
	}
	a {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		height: 100%;
		padding: 24px 12px 18px;
		border-radius: inherit;
		color: inherit;
		text-align: center;
		text-decoration: none;
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 2px;
		max-width: 100%;
	}
	.name {
		font-weight: 600;
		overflow-wrap: anywhere;
	}
	.group {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		font-size: 13px;
		color: var(--text-muted);
	}
	.group.down {
		color: var(--text-color);
	}
	.corner {
		position: absolute;
		top: 0;
	}
	.right {
		right: 0;
	}
	.left {
		left: 0;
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
</style>
