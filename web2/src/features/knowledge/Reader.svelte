<script lang="ts">
  import { untrack } from "svelte"
  import Left from "@lucide/svelte/icons/chevron-left"
  import Right from "@lucide/svelte/icons/chevron-right"
  import type { Document } from "@/api/client"
  import { toInt } from "@/features/pipelines/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatCompact } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { chunkOf, documentFileQuery, documentPagesQuery, PAGE_CHUNK } from "@/queries/documents"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Num from "@/ui/Num.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { sectionFor, sectionsAt, sectionTree, useContents } from "./contents"
  import { validateDocumentSearch } from "./search"
  import { tokensLabel, useTokenEstimates } from "./tokens"
  /** Reads a document page by page, and weighs a page range the way a pipeline would refer to it. */
  let { doc }: { doc: Document } = $props()
  const w = useWorkspace()
  const t = m.knowledge.viewer
  const c = m.knowledge.contents
  const total = $derived(doc.pageCount)
  const search = $derived(validateDocumentSearch(route.search))
  const page = $derived(Math.min(Math.max(search.page ?? 1, 1), Math.max(total, 1)))
  const pdf = $derived(doc.format === "pdf" && search.view === "pdf")
  const chunk = $derived(chunkOf(page))
  const pages = useQuery(() => documentPagesQuery(w.id, doc.id, chunk))
  const current = $derived(pages.data?.find((p) => p.number === page))
  const contents = untrack(() => useContents(w.id, () => doc))
  const sections = $derived(contents())
  const tree = $derived(sectionTree(sections))
  const trail = $derived(sectionsAt(sections, page))
  const turn = (n: number) => setSearch({ page: n === 1 ? undefined : n })

  let from = $state("1")
  let to = $state(untrack(() => String(doc.pageCount)))
  const a = $derived(toInt(from)), z = $derived(toInt(to))
  const valid = $derived(a !== undefined && z !== undefined && a >= 1 && a <= z && z <= total)
  const weigh = untrack(() => useTokenEstimates(w.id, () => [valid ? { doc, from: a, to: z } : { doc: undefined }]))
  const estimate = $derived(weigh()[0])
  const matched = $derived(valid ? sectionFor(sections, a, z) : undefined)
  const range = (x: number, y: number) => { from = String(x); to = String(y) }

  let chosen = $state<string>()
  const list = $derived(chosen ?? (sections.length ? "contents" : "pages"))
  let folds = $state<Record<number, boolean>>({})
  const open = (i: number) => folds[i] ?? trail.includes(sections[i]!)
  const visible = $derived.by(() => {
    const out: boolean[] = []
    sections.forEach((_, i) => { const p = tree.parent[i]!; out.push(p < 0 || (out[p]! && open(p))) })
    return out
  })
  const first = $derived(chunk * PAGE_CHUNK + 1)
  const last = $derived(Math.min(total, first + PAGE_CHUNK - 1))
  let nav = $state<HTMLElement>()
  $effect(() => {
    void [page, list, pages.data]
    nav?.querySelector<HTMLElement>("[aria-current]")?.scrollIntoView({ block: "nearest" })
  })

  const file = useQuery(() => ({ ...documentFileQuery(w.id, doc.id), enabled: pdf }))
  let url = $state<string>()
  $effect(() => {
    if (!file.data) return
    const u = URL.createObjectURL(file.data)
    url = u
    return () => URL.revokeObjectURL(u)
  })
</script>

{#if total === 0}<Empty title={t.emptyPage} />
{:else}
  <section aria-label={t.range} class="mb-6 flex flex-wrap items-end gap-x-3 gap-y-3 border-y border-line py-4">
    <label class="grid text-sm">{t.from}<Num class="mt-1 w-24" min={1} max={total} value={from} invalid={!valid} onchange={(v) => (from = v)} /></label>
    <label class="grid text-sm">{t.to}<Num class="mt-1 w-24" min={1} max={total} value={to} invalid={!valid} onchange={(v) => (to = v)} /></label>
    <div class="flex flex-1 flex-wrap gap-1.5">
      <button class="btn btn-quiet btn-sm" onclick={() => (from = String(page))}>{t.startHere(page)}</button>
      <button class="btn btn-quiet btn-sm" onclick={() => (to = String(page))}>{t.endHere(page)}</button>
      {#each trail.length > 1 ? [trail[0]!, trail.at(-1)!] : trail as s (s)}<button class="btn btn-quiet btn-sm max-w-64" title={c.rangeHint(t.rangeSummary(s.fromPage, s.toPage))} onclick={() => range(s.fromPage, s.toPage)}><span class="truncate">{c.apply(s.title)}</span></button>{/each}
      <button class="btn btn-bare btn-sm" onclick={() => range(1, total)}>{t.allPages}</button>
    </div>
    <div aria-live="polite" class="text-sm sm:text-right">{#if estimate}<p>{matched ? `${matched.title} · ` : ""}{t.rangeSummary(estimate.from, estimate.to)} · {m.knowledge.pages(estimate.pages)}</p><p class="num font-medium">{tokensLabel(estimate.tokens, estimate.approximate)}</p>{:else}<p class="text-red">{t.rangeInvalid(total)}</p>{/if}</div>
  </section>
  <div class="grid items-start gap-x-10 gap-y-6 lg:grid-cols-[17rem_minmax(0,1fr)]">
    <nav aria-label={t.pagesTitle} class="lg:sticky lg:top-6">
      <div class="mb-3 flex items-center justify-between gap-2">
        {#if sections.length}<Segmented name={t.pagesTitle} value={list} onpick={(v) => (chosen = v)} items={[{ id: "contents", text: c.title }, { id: "pages", text: t.pagesTitle }]} />{:else}<span class="font-medium">{t.pagesTitle}</span>{/if}
        {#if list === "pages" && total > PAGE_CHUNK}<span class="flex items-center"><button class="btn btn-bare btn-icon btn-sm" aria-label={t.previousChunk} disabled={chunk === 0} onclick={() => turn((chunk - 1) * PAGE_CHUNK + 1)}><Left /></button><span class="num text-xs text-muted">{t.chunk(first, last)}</span><button class="btn btn-bare btn-icon btn-sm" aria-label={t.nextChunk} disabled={last >= total} onclick={() => turn((chunk + 1) * PAGE_CHUNK + 1)}><Right /></button></span>{/if}
      </div>
      <div bind:this={nav} class="scroll max-h-56 lg:max-h-[calc(100dvh-12rem)]">
        {#if list === "contents"}
          <ul>
            {#each sections as s, i (i)}
              {#if visible[i]}
                <li class="flex items-start" style="padding-left:{(Math.min(s.level, 4) - 1) * 0.875}rem">
                  {#if tree.hasChildren[i]}<button class="mt-1 grid size-6 shrink-0 place-items-center rounded text-muted hover:text-ink [&_svg]:size-3.5!" aria-expanded={open(i)} aria-label={open(i) ? c.collapse(s.title) : c.expand(s.title)} onclick={() => (folds[i] = !open(i))}><Right class={["transition-transform", open(i) && "rotate-90"]} /></button>{:else}<span class="w-6 shrink-0"></span>{/if}
                  <button class={["flex min-w-0 flex-1 items-baseline gap-2 rounded-lg px-2 py-1.5 text-left text-sm hover:bg-fill", s === trail.at(-1) ? "bg-blue-soft font-medium text-blue-ink" : trail.includes(s) && "font-medium"]} aria-current={s === trail.at(-1) ? "location" : undefined} onclick={() => turn(s.fromPage)}><span class="line-clamp-2 flex-1">{s.title}</span><span class="num text-xs text-muted">{s.fromPage}</span></button>
                </li>
              {/if}
            {/each}
          </ul>
        {:else if pages.isError}<Failed error={pages.error} retry={() => pages.refetch()} />
        {:else if pages.isPending}<Skel rows={8} h="1.75rem" />
        {:else}
          <ul class="grid grid-cols-[repeat(auto-fill,minmax(4rem,1fr))] gap-1 pr-1">
            {#each pages.data as p (p.number)}<li><button class={["w-full rounded-lg px-1.5 py-1 text-center text-sm hover:bg-fill", p.number === page ? "bg-blue-soft font-medium text-blue-ink" : !(valid && p.number >= a! && p.number <= z!) && "text-muted"]} aria-current={p.number === page ? "page" : undefined} aria-label={t.pageButton(p.number, tokensLabel(p.tokens))} title={valid && p.number >= a! && p.number <= z! ? t.inRange : undefined} onclick={() => turn(p.number)}><span class="num block">{p.number}</span><span class="num block text-[0.6875rem] text-muted">{formatCompact(p.tokens)}</span></button></li>{/each}
          </ul>
        {/if}
      </div>
    </nav>
    <div class="min-w-0">
      <div class="mb-4 flex flex-wrap items-center gap-3">
        {#if doc.format === "pdf"}<Segmented name={t.original} value={pdf ? "pdf" : "text"} onpick={(v) => setSearch({ view: v === "pdf" ? "pdf" : undefined })} items={[{ id: "text", text: t.text }, { id: "pdf", text: t.original }]} />{/if}
        <p class="num flex-1 text-sm">{t.pageOf(page, total)}<span class="text-muted">{current ? ` · ${m.knowledge.words(current.words)} · ${tokensLabel(current.tokens)}` : ""}</span></p>
        <button class="btn btn-quiet btn-icon btn-sm" aria-label={t.previousPage} title={t.previousPage} disabled={page <= 1} onclick={() => turn(page - 1)}><Left /></button>
        <button class="btn btn-quiet btn-icon btn-sm" aria-label={t.nextPage} title={t.nextPage} disabled={page >= total} onclick={() => turn(page + 1)}><Right /></button>
      </div>
      {#if pdf}
        {#if file.isError}<Failed error={file.error} retry={() => file.refetch()} />
        {:else if url}{#key page}<embed src="{url}#page={page}" type="application/pdf" title={t.pdfTitle(doc.title)} class="h-[78dvh] w-full rounded-xl border border-line" />{/key}
        {:else}<p class="flex items-center gap-2 text-muted"><span class="spinner"></span>{t.loadingPdf}</p>{/if}
      {:else if pages.isPending}<Skel rows={8} h="1.25rem" />
      {:else if pages.isError}<Failed error={pages.error} retry={() => pages.refetch()} />
      {:else if current?.text.trim()}<div class="panel px-6 py-8 text-[1.0625rem] leading-[1.7] break-words whitespace-pre-wrap sm:px-10"><div class="mx-auto max-w-[42rem]">{current.text}</div></div>
      {:else}<p class="text-muted">{t.emptyPage}</p>{/if}
    </div>
  </div>
{/if}
