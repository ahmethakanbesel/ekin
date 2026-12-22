<script lang="ts" generics="T extends object">
  import { untrack } from "svelte"
  import Plus from "@lucide/svelte/icons/plus"
  import Trash from "@lucide/svelte/icons/trash-2"
  import type { Document } from "@/api/client"
  import SectionPick from "@/features/knowledge/SectionPick.svelte"
  import { tokensLabel, useTokenEstimates, type RangeRequest } from "@/features/knowledge/tokens"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import type { Form } from "@/lib/form.svelte"
  import { useQuery } from "@/lib/query"
  import { allDocumentsQuery } from "@/queries/documents"
  import Num from "@/ui/Num.svelte"
  import Pick from "@/ui/Pick.svelte"
  import { emptyRef, LIMITS, toInt, type RefValues } from "./model"
  /** Documents a story may draw on, whole or by page range. `path` is where the rows' errors are keyed. */
  let { form, refs, path, label, hint, readOnly = false }: { form: Form<T>; refs: () => RefValues[]; path: string; label: string; hint: string; readOnly?: boolean } = $props()
  const w = useWorkspace()
  const t = m.pipelineForm
  const documents = useQuery(() => allDocumentsQuery(w.id))
  const byId = $derived(new Map<string, Document>((documents.data ?? []).map((d) => [d.id.toLowerCase(), d])))
  const rows = $derived(refs())
  const request = (r: RefValues): RangeRequest => {
    const doc = byId.get(r.documentId.trim().toLowerCase())
    if (!r.fromPage.trim() && !r.toPage.trim()) return { doc }
    const from = toInt(r.fromPage), to = toInt(r.toPage)
    return from === undefined || to === undefined ? { doc: undefined } : { doc, from, to }
  }
  const estimate = untrack(() => useTokenEstimates(w.id, () => refs().map(request)))
  const estimates = $derived(estimate())
  const known = $derived(estimates.filter((e) => e !== undefined))
  const options = (value: string) => {
    const ready = (documents.data ?? []).filter((d) => d.status === "ready").map((d) => ({ value: d.id, text: d.title, hint: t.documentOption(m.knowledge.pages(d.pageCount), tokensLabel(d.tokens)) }))
    return value && !ready.some((o) => o.value === value) ? [{ value, text: byId.get(value.toLowerCase())?.title ?? t.unknownDocument, hint: "" }, ...ready] : ready
  }
  const error = $derived(form.error(path))
</script>

<div role="group" aria-label={label}>
  <p class="font-medium">{label}</p>
  <p class="mt-0.5 text-sm text-muted">{hint}</p>
  {#if rows.length}
    <ul class="rows mt-3">
      {#each rows as r, i (i)}
        {const doc = $derived(byId.get(r.documentId.toLowerCase()))}
        {const key = $derived(`${path}[${i}]`)}
        {const docError = $derived(form.error(`${key}.documentId`))}
        {const range = $derived(form.error(`${key}.fromPage`))}
        {const est = $derived(estimates[i])}
        <li class="grid gap-2 py-4">
          <div class="flex flex-wrap items-center gap-2">
            <Pick find class="min-w-56 flex-1" label={t.document} value={r.documentId} options={options(r.documentId)} placeholder={t.documentPlaceholder} empty={documents.data?.length ? t.documentEmpty : t.noDocuments} disabled={readOnly} invalid={!!docError} onpick={(v) => (r.documentId = v)} onblur={() => form.touch(`${key}.documentId`)} />
            <Num class="w-28" label={t.fromPage} placeholder={t.fromPage} min={1} max={doc?.pageCount} value={r.fromPage} invalid={!!range} onchange={(v) => (r.fromPage = v)} onblur={() => form.touch(`${key}.fromPage`)} />
            <Num class="w-28" label={t.toPage} placeholder={t.toPage} min={1} max={doc?.pageCount} value={r.toPage} invalid={!!range} onchange={(v) => (r.toPage = v)} onblur={() => form.touch(`${key}.fromPage`)} />
            {#if !readOnly}<button type="button" class="btn btn-bare btn-icon text-muted" aria-label={t.removeRef} title={t.removeRef} onclick={() => rows.splice(i, 1)}><Trash /></button>{/if}
          </div>
          <SectionPick {doc} from={toInt(r.fromPage)} to={toInt(r.toPage)} disabled={readOnly} onpick={(s) => { r.fromPage = String(s.fromPage); r.toPage = String(s.toPage) }} />
          {#if docError || range}<p class="text-sm text-red">{docError ?? range}</p>{/if}
          {#if est}<p class="text-sm text-muted" title={t.tokensHint}>{est.whole ? t.wholeDocument(m.knowledge.pages(est.pages), tokensLabel(est.tokens)) : t.refEstimate(`${m.knowledge.viewer.rangeSummary(est.from, est.to)} · ${m.knowledge.pages(est.pages)}`, tokensLabel(est.tokens, est.approximate))}</p>{/if}
        </li>
      {/each}
    </ul>
  {/if}
  {#if documents.data && !documents.data.some((d) => d.status === "ready") && !readOnly}<p class="mt-3 text-sm">{t.noDocuments} <a class="link" href={w.href("knowledge")}>{t.uploadDocuments}</a></p>{/if}
  <div class="mt-3 flex flex-wrap items-center gap-4">
    {#if !readOnly}<button type="button" class="btn btn-quiet btn-sm" disabled={rows.length >= LIMITS.refs} onclick={() => rows.push(emptyRef())}><Plus />{t.addRef}</button>{/if}
    {#if known.length}<p class="num text-sm text-muted" title={t.tokensHint} aria-live="polite">{t.refsTotal(tokensLabel(known.reduce((n, e) => n + e.tokens, 0), known.some((e) => e.approximate)))}</p>{/if}
  </div>
  {#if error}<p class="mt-2 text-sm text-red">{error}</p>{/if}
</div>
