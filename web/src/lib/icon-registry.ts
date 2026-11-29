// Every Lucide icon, one lazily loaded chunk each. This table alone weighs about
// 200 kB, so it is itself loaded on demand by icons.ts, only when a card needs an icon.
import type { Component } from "svelte";

export const prefix = "/node_modules/@lucide/svelte/dist/icons/";

export const loaders = import.meta.glob<{ default: Component<any> }>(
  "/node_modules/@lucide/svelte/dist/icons/*.svelte",
);
