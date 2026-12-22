import { MediaQuery } from "svelte/reactivity"

type Theme = "light" | "dark"
// The same key as the React UI, so a choice made in one holds in the other.
const KEY = "ekin:theme"
const system = new MediaQuery("(prefers-color-scheme: dark)")
const state = $state<{ chosen: Theme | null }>({ chosen: null })

export const theme = {
  get current(): Theme {
    return state.chosen ?? (system.current ? "dark" : "light")
  },
}
function apply() {
  if (state.chosen) document.documentElement.dataset.theme = state.chosen
}
export function initTheme() {
  try {
    const raw = localStorage.getItem(KEY)
    if (raw === "light" || raw === "dark") state.chosen = raw
  } catch {
    // storage unavailable: follow the system
  }
  apply()
}
export function toggleTheme() {
  state.chosen = theme.current === "dark" ? "light" : "dark"
  try {
    localStorage.setItem(KEY, state.chosen)
  } catch {
    // remembered for this page only
  }
  apply()
}
