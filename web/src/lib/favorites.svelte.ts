// Favorites are kept in this browser only: QuadBoard has no database.
const KEY = "quadboard-favorites";

function read(): string[] {
  try {
    const ids = JSON.parse(localStorage.getItem(KEY) || "[]");
    return Array.isArray(ids) ? ids.filter((id) => typeof id === "string") : [];
  } catch {
    return [];
  }
}

let ids = $state(read());

export const favorites = {
  has: (id: string) => ids.includes(id),
  toggle(id: string) {
    ids = ids.includes(id) ? ids.filter((other) => other !== id) : [...ids, id];
    try {
      localStorage.setItem(KEY, JSON.stringify(ids));
    } catch (e) {
      console.warn("Favorites could not be saved", e);
    }
  },
};
