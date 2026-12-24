<script lang="ts">
	import { onMount, onDestroy } from "svelte";
	import Header from "./lib/Header.svelte";
	import Tile from "./lib/Tile.svelte";
	import AppIcon from "./lib/AppIcon.svelte";
	import DetailPanel from "./lib/DetailPanel.svelte";
	import { ChevronDown, ListTodo, Lock, PackageOpen, Search, SearchX, TriangleAlert } from "@lucide/svelte";
	import { favorites } from "./lib/favorites.svelte";
	import type { Me, Resource } from "./lib/types";
	import { api, SessionExpiredError } from "./lib/api";

	let resources = $state<Resource[]>([]);
	// "loading" until the first answer: skeletons are only shown then.
	let status = $state<"loading" | "ready" | "error">("loading");
	let searchTerm = $state("");
	let isGrouped = $state(false);
	let username = $state("");
	let isAdmin = $state(false);
	let dozzleUrl = $state("");
	// Technical group (app.Group, "" for none) to show, null for all: with
	// group_labels, the label shown on the chip differs from the group.
	let groupFilter = $state<string | null>(null);
	let selectedId = $state("");
	let showBackground = $state(false);
	let refreshing = $state(false);
	let notice = $state("");
	let noticeTimer: ReturnType<typeof setTimeout> | undefined;

	// Same pace as the default server scan: polling faster would not show anything new.
	const POLL_INTERVAL_MS = 30_000;
	let pollTimer: ReturnType<typeof setInterval> | undefined;

	function showNotice(message: string) {
		notice = message;
		clearTimeout(noticeTimer);
		noticeTimer = setTimeout(() => (notice = ""), 6000);
	}

	// plural(2, "ajout") gives "2 ajouts"; the plural form is given when it is not just "+s".
	function plural(n: number, singular: string, pluralForm = singular + "s") {
		return `${n} ${n > 1 ? pluralForm : singular}`;
	}

	async function fetchCatalog(): Promise<Resource[]> {
		const res = await api("/api/v1/catalog");
		if (!res.ok) throw new Error(`HTTP ${res.status}`);
		return await res.json();
	}

	async function loadCatalog() {
		status = "loading";
		try {
			resources = await fetchCatalog();
			status = "ready";
		} catch (e) {
			if (e instanceof SessionExpiredError) return;
			console.error(e);
			status = "error";
		}
	}

	// Replaces the resources without going back to the skeletons: search,
	// grouping and group filter are separate state and stay as they are.
	async function updateCatalog() {
		const previous = new Set(resources.map((r) => r.ID));
		const next = await fetchCatalog();
		resources = next;
		status = "ready";
		return next.filter((r) => !previous.has(r.ID)).length;
	}

	async function poll() {
		if (document.visibilityState !== "visible" || status === "loading") return;
		try {
			const added = await updateCatalog();
			if (added > 0) showNotice(plural(added, "nouvelle application", "nouvelles applications"));
		} catch (e) {
			// Keep the current catalog: the next poll will try again.
			if (!(e instanceof SessionExpiredError)) console.warn("Catalog poll failed", e);
		}
	}

	function onVisibilityChange() {
		// Catch up as soon as the tab is shown again.
		if (document.visibilityState === "visible") poll();
	}

	async function refresh() {
		if (refreshing) return;
		refreshing = true;
		try {
			const res = await api("/api/v1/catalog/refresh", { method: "POST" });
			if (res.status === 429) {
				const wait = res.headers.get("Retry-After");
				showNotice(`Catalogue déjà rafraîchi, réessayez dans ${wait || "quelques"} s.`);
				return;
			}
			if (!res.ok) throw new Error(`HTTP ${res.status}`);

			const diff = await res.json();
			await updateCatalog();
			const changes = [
				diff.added && plural(diff.added, "ajout"),
				diff.updated && plural(diff.updated, "modification"),
				diff.removed && plural(diff.removed, "suppression"),
			].filter(Boolean);
			showNotice(changes.length ? changes.join(", ") : "Catalogue à jour");
		} catch (e) {
			if (e instanceof SessionExpiredError) return;
			console.error(e);
			showNotice("Échec du rafraîchissement");
		} finally {
			refreshing = false;
		}
	}

	onMount(() => {
		pollTimer = setInterval(poll, POLL_INTERVAL_MS);
		document.addEventListener("visibilitychange", onVisibilityChange);
	});

	onDestroy(() => {
		clearInterval(pollTimer);
		clearTimeout(noticeTimer);
		document.removeEventListener("visibilitychange", onVisibilityChange);
	});

	onMount(async () => {
		// 1. Récupération des infos utilisateur et config
		try {
			const meRes = await api("/api/v1/me");
			if (meRes.ok) {
				const meData: Me = await meRes.json();
				username = meData.username || "";
				isGrouped = meData.groupByDefault;
				isAdmin = meData.admin;
				dozzleUrl = meData.dozzleUrl;
			}
		} catch (e) {
			if (e instanceof SessionExpiredError) return;
			console.error(e);
		}

		// 2. Récupération du catalogue
		await loadCatalog();
	});

	const normalize = (text: string) =>
		text.toLowerCase().normalize("NFD").replace(/\p{Diacritic}/gu, "");
	const byName = (a: Resource, b: Resource) => a.Name.localeCompare(b.Name, "fr");
	const isBackground = (r: Resource) => r.Kind === "service" || r.Kind === "task";

	let background = $derived(resources.filter(isBackground).sort(byName));
	let restricted = $derived(resources.filter((r) => !r.Authorized).sort(byName));
	// Favorites first, then by name.
	let apps = $derived(
		resources
			.filter((r) => r.Authorized && !isBackground(r))
			.sort((a, b) => Number(favorites.has(b.ID)) - Number(favorites.has(a.ID)) || byName(a, b)),
	);
	let found = $derived.by(() => {
		const words = normalize(searchTerm).split(/\s+/).filter(Boolean);
		return apps.filter((app) => {
			const text = normalize(`${app.Name} ${app.Description} ${app.DisplayName}`);
			return words.every((word) => text.includes(word));
		});
	});

	const groupLabel = (app: Resource) => (app.Group ? app.DisplayName : "Général");
	// Every group stays listed during a search, with the number of matches.
	let groups = $derived(
		[...new Map(apps.map((app) => [app.Group, groupLabel(app)]))]
			.map(([group, label]) => ({ group, label, apps: found.filter((app) => app.Group === group) }))
			.sort((a, b) => a.label.localeCompare(b.label, "fr")),
	);
	// The group may disappear after a refresh: do not keep filtering on it.
	let activeGroup = $derived(groups.some((g) => g.group === groupFilter) ? groupFilter : null);
	let shown = $derived(activeGroup === null ? found : found.filter((app) => app.Group === activeGroup));

	let selected = $derived(isAdmin ? resources.find((r) => r.ID === selectedId && r.Authorized) : undefined);

	function toggleDetails(app: Resource) {
		selectedId = selectedId === app.ID ? "" : app.ID;
	}

	function showAll() {
		searchTerm = "";
		groupFilter = null;
	}
</script>

{#snippet grid(list: Resource[], showGroup = true)}
	<div class="grid">
		{#each list as app (app.ID)}
			<Tile {app} {showGroup} selected={selected?.ID === app.ID} onDetails={isAdmin ? () => toggleDetails(app) : undefined} />
		{/each}
	</div>
{/snippet}

<div class="page" class:with-panel={selected}>
	<Header bind:isGrouped {username} {refreshing} onRefresh={refresh} />

	<main>
		{#if status === "loading"}
			<div class="grid" aria-busy="true" aria-label="Chargement des applications">
				{#each Array(10) as _}
					<div class="skeleton"><span></span><span></span></div>
				{/each}
			</div>
		{:else if status === "error"}
			<div class="empty">
				<TriangleAlert size={48} />
				<p>Impossible de charger le catalogue.</p>
				<button type="button" onclick={loadCatalog}>Réessayer</button>
			</div>
		{:else if resources.length === 0}
			<div class="empty">
				<PackageOpen size={48} />
				<p>Aucune application découverte.</p>
			</div>
		{:else}
			<label class="search">
				<Search size={18} />
				<input type="search" bind:value={searchTerm} aria-label="Rechercher une application" placeholder="Rechercher une application" autocomplete="off" />
			</label>

			{#if groups.length > 1}
				<div class="chips" role="group" aria-label="Filtrer par groupe">
					<button type="button" aria-pressed={activeGroup === null} onclick={() => (groupFilter = null)}>
						Toutes <span>{found.length}</span>
					</button>
					{#each groups as g (g.group)}
						<button type="button" aria-pressed={activeGroup === g.group} onclick={() => (groupFilter = g.group)}>
							{g.label} <span>{g.apps.length}</span>
						</button>
					{/each}
				</div>
			{/if}

			{#if shown.length === 0}
				<div class="empty">
					<SearchX size={48} />
					<p>Aucune application ne correspond.</p>
					{#if searchTerm || activeGroup !== null}
						<button type="button" onclick={showAll}>Tout afficher</button>
					{/if}
				</div>
			{:else if isGrouped && activeGroup === null}
				{#each groups.filter((g) => g.apps.length) as g (g.group)}
					<section>
						<h2>{g.label}</h2>
						{@render grid(g.apps, false)}
					</section>
				{/each}
			{:else}
				{@render grid(shown)}
			{/if}

			{#if restricted.length || background.length}
				<footer>
					{#if restricted.length}
						<p class="line"><Lock size={17} /> <span>Accès restreint : {restricted.map((r) => r.Name).join(", ")}</span></p>
					{/if}
					{#if background.length}
						<button type="button" class="line" aria-expanded={showBackground} onclick={() => (showBackground = !showBackground)}>
							<span class="chevron" class:open={showBackground}><ChevronDown size={17} /></span>
							{plural(background.length, "service sans interface web", "services sans interface web")}
						</button>
						{#if showBackground}
							{#each background as service (service.ID)}
								<button type="button" class="service" class:selected={selected?.ID === service.ID} onclick={() => toggleDetails(service)}>
									<AppIcon app={service} size={40} />
									<span class="service-text">
										<strong>{service.Name}</strong>
										{#if service.Description}<span class="muted">{service.Description}</span>{/if}
									</span>
									{#if service.Kind === "task"}
										<span class="task muted"><ListTodo size={17} /> Lancé à la demande</span>
									{/if}
								</button>
							{/each}
						{/if}
					{/if}
				</footer>
			{/if}
		{/if}
	</main>
</div>

{#if selected}
	<DetailPanel app={selected} {dozzleUrl} onClose={() => (selectedId = "")} />
{/if}

{#if notice}
	<div class="notice" role="status">{notice}</div>
{/if}

<style>
	main {
		max-width: 1080px;
		margin: 0 auto;
		padding: 20px clamp(16px, 4vw, 40px) 32px;
		display: flex;
		flex-direction: column;
		gap: 32px;
	}
	.search {
		position: relative;
		display: flex;
		align-items: center;
		width: 100%;
		max-width: 620px;
		margin: 0 auto;
		color: var(--text-muted);
	}
	.search :global(svg) {
		position: absolute;
		left: 14px;
		pointer-events: none;
	}
	.search input {
		width: 100%;
		height: 48px;
		padding: 0 16px 0 44px;
		border: 1px solid var(--border-color);
		border-radius: 12px;
		background: var(--card-bg);
		color: var(--text-color);
		font-size: 16px;
	}
	.search input::placeholder {
		color: var(--text-muted);
		opacity: 1;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 8px;
	}
	.chips button {
		flex: none;
		display: flex;
		align-items: center;
		gap: 8px;
		height: 44px;
		padding: 0 16px;
		border: 1px solid var(--border-color);
		border-radius: 22px;
		background: var(--card-bg);
		font-size: 14px;
		font-weight: 500;
	}
	.chips button:hover {
		background: var(--hover-bg);
	}
	.chips button[aria-pressed="true"] {
		background: var(--text-color);
		border-color: var(--text-color);
		color: var(--bg-color);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(150px, 1fr));
		gap: 12px;
	}
	h2 {
		margin-bottom: 8px;
		font-size: 17px;
	}
	.muted {
		color: var(--text-muted);
		font-size: 13px;
	}

	footer {
		border-top: 1px solid var(--border-color);
		padding-top: 8px;
	}
	.line {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		border: 0;
		background: none;
		color: var(--text-muted);
		font-size: 14px;
		text-align: left;
	}
	.line :global(svg) {
		flex: none;
	}
	.chevron {
		display: flex;
		transform: rotate(-90deg);
	}
	.chevron.open {
		transform: none;
	}
	.service {
		width: 100%;
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 6px 14px;
		padding: 10px 12px;
		border: 0;
		border-radius: 12px;
		background: none;
		text-align: left;
	}
	.service:hover,
	.service.selected {
		background: var(--hover-bg);
	}
	.service-text {
		flex: 1 1 180px;
		min-width: 0;
		display: flex;
		flex-direction: column;
		overflow-wrap: anywhere;
	}
	.service strong {
		font-weight: 600;
	}
	.task {
		display: flex;
		align-items: center;
		gap: 6px;
	}

	.skeleton {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 16px;
		padding: 24px 12px 38px;
	}
	.skeleton span {
		width: 72px;
		height: 72px;
		border-radius: 17px;
		background: var(--border-color);
		animation: pulse 1.5s infinite ease-in-out;
	}
	.skeleton span + span {
		width: 90px;
		height: 12px;
		border-radius: 4px;
	}
	@keyframes pulse {
		50% {
			opacity: 0.4;
		}
	}
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 16px;
		padding: 56px 0;
		color: var(--text-muted);
		text-align: center;
	}
	.empty button {
		height: 44px;
		padding: 0 18px;
		border: 1px solid var(--border-color);
		border-radius: 10px;
		background: var(--card-bg);
		color: var(--text-color);
	}
	.notice {
		position: fixed;
		z-index: 30;
		bottom: 24px;
		left: 50%;
		transform: translateX(-50%);
		width: max-content;
		max-width: calc(100% - 32px);
		padding: 12px 18px;
		border-radius: 10px;
		background: var(--text-color);
		color: var(--bg-color);
		box-shadow: var(--shadow);
		font-size: 14px;
	}

	@media (min-width: 1000px) {
		/* The panel is fixed: leave it its width */
		.with-panel {
			padding-right: 400px;
		}
	}
	@media (max-width: 700px) {
		/* One scrolling line instead of a wall of chips */
		.chips {
			flex-wrap: nowrap;
			justify-content: flex-start;
			overflow-x: auto;
			scrollbar-width: none;
			margin: 0 -16px;
			padding: 3px 16px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.skeleton span {
			animation: none;
		}
	}
</style>
