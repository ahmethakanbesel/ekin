import { SvelteMap } from "svelte/reactivity"

// When the list was last opened, per workspace, so the dot means "new since
// you looked". Shared with web/; storage can be unavailable, and then every
// visit starts fresh.
const seen = new SvelteMap<string, number>()
const key = (id: string) => `ekin:notifications-seen:${id}`
export function readSeen(id: string): number {
  const cached = seen.get(id)
  if (cached !== undefined) return cached
  try {
    return Number(localStorage.getItem(key(id))) || 0
  } catch {
    return 0
  }
}
export function writeSeen(id: string, t: number) {
  seen.set(id, t)
  try {
    localStorage.setItem(key(id), String(t))
  } catch {
    // remembered for this page only
  }
}
