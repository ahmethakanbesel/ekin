import { tick } from "svelte"

export type Search = Record<string, unknown>
type Guard = () => string | null

/** Values as the React router wrote them: JSON where it parses, text otherwise. */
function parse(raw: string): Search {
  const out: Search = {}
  for (const [k, v] of new URLSearchParams(raw)) {
    try {
      out[k] = JSON.parse(v)
    } catch {
      out[k] = v
    }
  }
  return out
}
/** "?tab=failed", leaving out empty values. Text that would read back as JSON is quoted. */
export function query(search: Search): string {
  const p = new URLSearchParams()
  for (const [k, v] of Object.entries(search)) {
    if (v === undefined || v === null || v === "") continue
    let text = typeof v === "string" ? v : JSON.stringify(v)
    if (typeof v === "string") {
      try {
        JSON.parse(v)
        text = JSON.stringify(v)
      } catch {
        // plain text reads back as itself
      }
    }
    p.set(k, text)
  }
  const s = p.toString()
  return s ? `?${s}` : ""
}

export const route = $state({ path: location.pathname, search: parse(location.search) })
export const here = () => location.pathname + location.search

const guards = new Set<Guard>()
/** Asks before leaving while `why` returns a question. Call during component init. */
export function guardLeave(why: Guard) {
  $effect(() => {
    guards.add(why)
    const unload = (e: BeforeUnloadEvent) => {
      if (why()) e.preventDefault()
    }
    addEventListener("beforeunload", unload)
    return () => {
      guards.delete(why)
      removeEventListener("beforeunload", unload)
    }
  })
}
/** Set by the app: shows the question and resolves to the answer. */
export const asker: { ask?: (question: string) => Promise<boolean> } = {}
async function mayLeave(): Promise<boolean> {
  for (const g of guards) {
    const q = g()
    if (q && asker.ask && !(await asker.ask(q))) return false
  }
  return true
}

function sync() {
  const moved = route.path !== location.pathname
  route.path = location.pathname
  route.search = parse(location.search)
  if (moved) {
    void tick().then(() => {
      document.getElementById("main")?.scrollTo({ top: 0 })
      document.querySelector<HTMLElement>("main h1")?.focus({ preventScroll: true })
    })
  }
}
export async function go(href: string, { replace = false, force = false } = {}) {
  const url = new URL(href, location.href)
  if (!force && url.pathname !== location.pathname && !(await mayLeave())) return
  history[replace ? "replaceState" : "pushState"](null, "", url)
  sync()
}
/** Changes the current page's search, keeping the rest. */
export const setSearch = (patch: Search) => go(route.path + query({ ...route.search, ...patch }), { replace: true })

let current = here()
addEventListener("popstate", async () => {
  const target = here()
  if (new URL(target, location.href).pathname !== route.path && !(await mayLeave())) {
    history.pushState(null, "", current)
    return
  }
  sync()
})
$effect.root(() => {
  $effect(() => {
    current = route.path + query(route.search)
  })
})
// Every in-app link is a plain <a href>, so it opens in tabs and copies as usual.
addEventListener("click", (e) => {
  if (e.defaultPrevented || e.button || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
  const a = (e.target as Element).closest?.("a")
  if (!a || a.target || a.hasAttribute("download") || a.origin !== location.origin || a.pathname.startsWith("/api/")) return
  if (a.hash && a.pathname === location.pathname) return
  e.preventDefault()
  void go(a.href)
})

/** Matches "/w/:ws/stories/:id" against the path. */
export function match(pattern: string, path = route.path): Record<string, string> | null {
  const a = pattern.split("/")
  const b = (path.replace(/\/$/, "") || "/").split("/")
  if (a.length !== b.length) return null
  const params: Record<string, string> = {}
  for (const [i, part] of a.entries()) {
    if (part.startsWith(":")) params[part.slice(1)] = decodeURIComponent(b[i]!)
    else if (part !== b[i]) return null
  }
  return params
}
