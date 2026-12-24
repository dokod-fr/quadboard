<script lang="ts">
	import { ExternalLink, ScrollText, X } from "@lucide/svelte";
	import AppIcon from "./AppIcon.svelte";
	import FavoriteButton from "./FavoriteButton.svelte";
	import HealthDot from "./HealthDot.svelte";
	import type { Resource } from "./types";

	let {
		app,
		dozzleUrl = "",
		onClose,
	}: { app: Resource; dozzleUrl?: string; onClose: () => void } = $props();

	let containers = $derived(app.Containers ?? []);
	// Dozzle merges the logs of several containers: /show?name=app,db
	let logsUrl = $derived(
		dozzleUrl && containers.length
			? `${dozzleUrl}/show?name=${containers.map((c) => encodeURIComponent(c.Name)).join(",")}`
			: "",
	);
	const kinds: Record<string, string> = {
		service: "Service sans interface web",
		task: "Lancé à la demande",
	};

	const states: Record<string, string> = { healthy: "Accessible", unreachable: "Injoignable" };

	// Move the focus into the panel when it opens or changes, so that the
	// keyboard and screen readers follow.
	let closeButton: HTMLButtonElement;
	$effect(() => {
		app.ID;
		closeButton.focus({ preventScroll: true });
	});
</script>

<svelte:window onkeydown={(e) => e.key === "Escape" && onClose()} />

<aside aria-label="Détails de {app.Name}">
	<div class="top">
		<AppIcon {app} size={64} />
		<button bind:this={closeButton} type="button" class="icon-button" aria-label="Fermer les détails" onclick={onClose}>
			<X size={20} />
		</button>
	</div>

	<div>
		<h2>{app.Name}</h2>
		{#if app.Description}<p class="muted">{app.Description}</p>{/if}
	</div>

	{#if app.URL || logsUrl}
		<div class="actions">
			{#if app.URL}
				<a class="action primary" href={app.URL} target="_blank" rel="noopener noreferrer">
					<ExternalLink size={17} /> Ouvrir
				</a>
			{/if}
			{#if logsUrl}
				<a class="action" href={logsUrl} target="_blank" rel="noopener noreferrer">
					<ScrollText size={17} /> Journaux
				</a>
			{/if}
			{#if app.URL}<span class="favorite"><FavoriteButton {app} /></span>{/if}
		</div>
	{/if}

	<dl>
		{#if kinds[app.Kind]}
			<div><dt>Type</dt><dd>{kinds[app.Kind]}</dd></div>
		{/if}
		{#if app.URL}
			<div>
				<dt>État</dt>
				<dd class="state">
					<HealthDot health={app.Health} />
					{states[app.Health] ?? "Non vérifié"}
				</dd>
			</div>
			<div><dt>Adresse</dt><dd>{app.URL.replace(/^https?:\/\//, "")}</dd></div>
		{/if}
		{#if app.Group}
			<div><dt>Groupe</dt><dd>{app.DisplayName}</dd></div>
		{/if}
		<div><dt>Quadlet</dt><dd>{app.Source}</dd></div>
	</dl>

	{#if containers.length}
		<section>
			<h3>{containers.length > 1 ? "Conteneurs" : "Conteneur"}</h3>
			<ul>
				{#each containers as container}
					<li>
						<span>{container.Name}</span>
						<span class="muted">{container.Image}</span>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</aside>

<style>
	aside {
		position: fixed;
		z-index: 20;
		inset: 0 0 0 auto;
		width: 400px;
		max-width: 100%;
		overflow-y: auto;
		padding: 20px 24px 28px;
		background: var(--card-bg);
		border-left: 1px solid var(--border-color);
		display: flex;
		flex-direction: column;
		gap: 22px;
	}
	.top {
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
	}
	h2 {
		font-size: 22px;
		letter-spacing: -0.02em;
		overflow-wrap: anywhere;
	}
	h3 {
		font-size: 14px;
		margin-bottom: 4px;
	}
	.muted {
		color: var(--text-muted);
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
	}
	.action {
		flex: 1 1 130px;
		height: 46px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		border: 1px solid var(--border-color);
		border-radius: 10px;
		color: inherit;
		font-weight: 600;
		text-decoration: none;
	}
	.action:hover {
		background: var(--hover-bg);
	}
	.action.primary {
		background: var(--primary-color);
		border-color: var(--primary-color);
		color: var(--on-primary);
	}
	.favorite {
		border: 1px solid var(--border-color);
		border-radius: 10px;
	}
	dl > div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		padding: 9px 0;
	}
	dt {
		color: var(--text-muted);
	}
	dd {
		text-align: right;
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.state {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	ul {
		list-style: none;
	}
	li {
		display: flex;
		flex-direction: column;
		padding: 9px 0;
		overflow-wrap: anywhere;
	}
	li .muted {
		font-size: 13px;
	}
</style>
