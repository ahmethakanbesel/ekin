<script lang="ts">
  import { untrack } from "svelte"
  import type { Document, DocumentSection } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import Pick from "@/ui/Pick.svelte"
  import { sectionFor, useContents } from "./contents"
  /** Fills a page range from one of the document's chapters or sections; nothing when it has none. */
  let { doc, from, to, onpick, disabled = false }: { doc: Document | undefined; from: number | undefined; to: number | undefined; onpick: (s: DocumentSection) => void; disabled?: boolean } = $props()
  const w = useWorkspace()
  const contents = untrack(() => useContents(w.id, () => doc))
  const sections = $derived(contents())
  const current = $derived(sectionFor(sections, from, to))
  const t = m.knowledge.contents
</script>

{#if sections.length}
  <Pick find {disabled} label={t.search} value={current ? String(sections.indexOf(current)) : ""} placeholder={t.pick(sections.length)} empty={t.noMatch} options={sections.map((s, i) => ({ value: String(i), text: s.title, hint: m.knowledge.viewer.rangeSummary(s.fromPage, s.toPage) }))} onpick={(i) => { const s = sections[Number(i)]; if (s) onpick(s) }} />
{/if}
