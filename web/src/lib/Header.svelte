<script lang="ts">
	import { CircleUser, Group, RefreshCw, SunMoon } from "@lucide/svelte";

	let {
		isGrouped = $bindable(false),
		username = "",
		refreshing = false,
		onRefresh = () => {},
	} = $props();

	let currentTheme = $state(localStorage.getItem("quadboard-theme") || "light");

	$effect(() => {
		document.documentElement.setAttribute("data-theme", currentTheme);
		const favicon = document.getElementById("favicon") as HTMLLinkElement | null;
		if (favicon) {
			favicon.href =
				currentTheme === "dark"
					? "/assets/img/quadboard-bw.svg"
					: "/assets/img/quadboard-color.svg";
		}
	});

	function toggleTheme() {
		currentTheme = currentTheme === "light" ? "dark" : "light";
		localStorage.setItem("quadboard-theme", currentTheme);
	}
</script>

<header>
	<div class="brand">
		<span class="logo"><img src="/assets/img/quadboard-color.svg" alt="" width="30" height="30" /></span>
		<h1>QuadBoard</h1>
	</div>

	<div class="actions">
		{#if username}
			<span class="user"><CircleUser size={20} /> <span>{username}</span></span>
		{/if}
		<button type="button" class="icon-button" class:active={isGrouped} aria-pressed={isGrouped} aria-label="Afficher par groupe" title="Afficher par groupe" onclick={() => (isGrouped = !isGrouped)}>
			<Group size={20} />
		</button>
		<button type="button" class="icon-button" class:spinning={refreshing} disabled={refreshing} aria-label="Actualiser le catalogue" title="Actualiser le catalogue" onclick={onRefresh}>
			<RefreshCw size={20} />
		</button>
		<button type="button" class="icon-button" aria-label="Changer de thème" title="Changer de thème" onclick={toggleTheme}>
			<SunMoon size={20} />
		</button>
	</div>
</header>

<style>
	header {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
		padding: 20px clamp(16px, 4vw, 56px);
	}
	.brand,
	.actions,
	.user {
		display: flex;
		align-items: center;
	}
	.brand {
		gap: 12px;
	}
	.actions,
	.user {
		gap: 8px;
	}
	.user {
		margin-right: 8px;
		font-size: 14px;
		font-weight: 500;
		color: var(--text-muted);
	}
	.logo {
		display: flex;
		padding: 4px;
		border-radius: 9px;
	}
	:global([data-theme="dark"]) .logo {
		background: var(--tile-bg);
	}
	h1 {
		font-size: 20px;
		letter-spacing: -0.02em;
	}
	.active,
	.active:hover {
		background: var(--text-color);
		border-color: var(--text-color);
		color: var(--bg-color);
	}
	.icon-button:disabled {
		cursor: wait;
		opacity: 0.7;
	}
	.spinning :global(svg) {
		animation: spin 1s linear infinite;
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}
	@media (max-width: 480px) {
		/* The name would push the buttons to a second line */
		.user span {
			display: none;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.spinning :global(svg) {
			animation: none;
		}
	}
</style>
