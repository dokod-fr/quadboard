// Lucide icons named by the quadboard.icon label, loaded on demand: the browser
// only fetches the icon table and the icons the cards actually use.
import type { Component } from "svelte";

/** "CloudUpload", "cloud_upload" or "cloud upload" give the Lucide name "cloud-upload". */
export function iconName(label: string): string {
  return label
    .trim()
    .replace(/([a-z0-9])([A-Z])/g, "$1-$2")
    .replace(/[\s_]+/g, "-")
    .toLowerCase();
}

const cache = new Map<string, Promise<Component<any> | null>>();

/** Resolves to the icon component, or null when Lucide has no icon of this name. */
export function loadIcon(label: string): Promise<Component<any> | null> {
  const name = iconName(label);
  let pending = cache.get(name);
  if (!pending) {
    pending = import("./icon-registry")
      .then(({ loaders, prefix }) => {
        const loader = loaders[`${prefix}${name}.svelte`];
        return loader ? loader().then((m) => m.default) : null;
      })
      .catch((e) => {
        console.warn(`Icon "${label}" could not be loaded`, e);
        return null;
      });
    cache.set(name, pending);
  }
  return pending;
}
