<script lang="ts" module>
  import { SvelteSet } from "svelte/reactivity"
  const KEY = "ekin.review-panel.collapsed"
  function read(): string[] {
    try {
      const names: unknown = JSON.parse(localStorage.getItem(KEY) ?? "[]")
      return Array.isArray(names) ? names.filter((n) => typeof n === "string") : []
    } catch {
      return []
    }
  }
  // Which parts are folded away, for every story and remembered.
  const folded = new SvelteSet(read())
  function fold(name: string, closed: boolean) {
    if (closed) folded.add(name)
    else folded.delete(name)
    try {
      localStorage.setItem(KEY, JSON.stringify([...folded]))
    } catch {
      // Not remembered; this page still folds.
    }
  }
  /** Opens the history and brings it into view. */
  export function showHistory() {
    fold("history", false)
    requestAnimationFrame(() => {
      const el = document.getElementById("story-history")
      el?.scrollIntoView({ block: "start", behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" })
      el?.querySelector<HTMLElement>("button")?.focus({ preventScroll: true })
    })
  }
</script>

<script lang="ts">
  import type { Snippet } from "svelte"
  import { slide } from "svelte/transition"
  import Down from "@lucide/svelte/icons/chevron-down"
  import { ms } from "@/lib/motion"
  let { name, title, aside, children }: { name: string; title: string; aside?: string; children: Snippet } = $props()
  const open = $derived(!folded.has(name))
</script>

<section id="story-{name}" class="scroll-mt-4 border-t border-line py-4">
  <h2><button class="group flex w-full items-center gap-2 text-left" aria-expanded={open} onclick={() => fold(name, open)}><span class="flex-1 font-semibold">{title}</span>{#if aside}<span class="truncate text-sm font-normal text-muted">{aside}</span>{/if}<Down class={["text-muted transition-transform duration-300 group-hover:text-ink", open ? "" : "-rotate-90"]} /></button></h2>
  {#if open}<div class="pt-3.5" transition:slide={{ duration: ms(240) }}>{@render children()}</div>{/if}
</section>
