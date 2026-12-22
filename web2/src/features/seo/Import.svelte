<script lang="ts">
  import { untrack } from "svelte"
  import type { Language } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { toast } from "@/lib/toast.svelte"
  import { seoProfileQuery, useImportOpportunities } from "@/queries/seo"
  import Banner from "@/ui/Banner.svelte"
  import Choice from "@/ui/Choice.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Row from "@/ui/Row.svelte"
  import { parseKeywords } from "./parse"
  /** Keywords pasted from anywhere: one a line, or a table with headings. */
  let { open = $bindable(false) }: { open: boolean } = $props()
  const w = useWorkspace()
  const t = m.seo
  const profile = useQuery(() => seoProfileQuery(w.id))
  const add = untrack(() => useImportOpportunities(w.id))
  let text = $state("")
  let chosen = $state<Language>()
  let submitted = $state(false)
  const language = $derived<Language>(chosen ?? profile.data?.language ?? "en")
  const parsed = $derived(parseKeywords(text))
  const count = $derived(parsed.items.length)
  const summary = $derived([text.trim() && t.importPreview(count), parsed.columns && t.importColumns(parsed.columns.map((c) => t.columns[c].toLowerCase()).join(", ")), parsed.skipped > 0 && t.importSkipped(parsed.skipped)].filter(Boolean).join(" · "))
  $effect(() => { if (open) untrack(() => { text = ""; chosen = undefined; submitted = false; add.reset() }) })
  async function submit(e: Event) {
    e.preventDefault()
    submitted = true
    if (!count) return
    try {
      const added = await add.mutateAsync(parsed.items.map((i) => ({ ...i, language })))
      toast.success(t.imported(added, count - added))
      open = false
    } catch {
      // shown in the dialog
    }
  }
</script>

<Dialog bind:open title={t.importTitle} description={t.importDescription} hold={!!text.trim()}>
  <form id="import" novalidate onsubmit={submit} class="grid gap-5">
    <Row label={t.importText} error={submitted && !count ? t.importEmpty : undefined}>{#snippet children({ id, describedby, invalid })}<textarea {id} rows="10" class="input font-mono text-sm" spellcheck="false" placeholder={t.importPlaceholder} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={text}></textarea><p class="mt-1.5 text-sm text-muted" aria-live="polite">{summary}</p>{/snippet}</Row>
    <Row label={t.importLanguage} hint={t.importLanguageHint}><Choice name={t.importLanguage} value={language} options={(["en", "tr"] as const).map((l) => ({ value: l, text: m.values.language[l] }))} onpick={(l) => (chosen = l)} /></Row>
    {#if add.error}<Banner title={errorMessage(add.error)} />{/if}
  </form>
  {#snippet footer()}<button class="btn btn-bare" onclick={() => (open = false)}>{m.common.cancel}</button><button class="btn btn-ink" form="import" disabled={add.isPending}>{add.isPending ? t.importing : t.importSubmit(count)}</button>{/snippet}
</Dialog>
