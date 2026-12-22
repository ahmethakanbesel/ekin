<script lang="ts" generics="T extends OutputsValues">
  import { slide } from "svelte/transition"
  import type { Language } from "@/api/client"
  import { m } from "@/i18n"
  import type { Form } from "@/lib/form.svelte"
  import { ms } from "@/lib/motion"
  import Choice from "@/ui/Choice.svelte"
  import Num from "@/ui/Num.svelte"
  import Row from "@/ui/Row.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Tick from "@/ui/Tick.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  import { LANGUAGES, LIMITS, ORIENTATIONS, toInt, type OutputsValues, type VideoFormat } from "./model"
  /** What gets made: a video, an article or both, and which one leads. */
  let { form, language, readOnly = false }: { form: Form<T>; language: Language; readOnly?: boolean } = $props()
  const t = m.pipelineForm
  // svelte-ignore state_referenced_locally
  const v = form.values as OutputsValues
  const targets = $derived(LANGUAGES.filter((l) => l !== language))
  const seconds = $derived(v.video.format === "short" ? LIMITS.shortSeconds : LIMITS.longSeconds)
  function format(f: string) {
    v.video.format = f as VideoFormat
    // Keep what still fits the new format; replace what does not.
    if (!ORIENTATIONS[v.video.format].includes(v.video.orientation)) v.video.orientation = ORIENTATIONS[v.video.format][0]!
    const d = toInt(v.video.durationSeconds)
    if (d === undefined || d < seconds[0] || d > seconds[1]) v.video.durationSeconds = f === "short" ? "60" : "600"
  }
</script>

{#snippet head(title: string, hint: string, on: boolean, set: (on: boolean) => void)}
  <div class="flex items-center gap-4 py-4"><div class="flex-1"><p class="font-medium">{title}</p><p class="text-sm text-muted">{hint}</p></div><Toggle checked={on} onchange={set} label={title} disabled={readOnly} /></div>
{/snippet}

<div class="rows">
  <div>
    {@render head(t.video, t.videoHint, v.videoEnabled, (on) => (v.videoEnabled = on))}
    {#if v.videoEnabled}
      <div class="grid gap-5 pb-6" transition:slide={{ duration: ms(260) }}>
        <div><p class="mb-1.5 font-medium">{t.format}</p><Segmented name={t.format} value={v.video.format} disabled={readOnly} items={(["short", "long"] as const).map((f) => ({ id: f, text: m.values.format[f]! }))} onpick={format} /></div>
        <div><p class="mb-2 font-medium">{t.orientation}</p><Choice name={t.orientation} disabled={readOnly} value={v.video.orientation} onpick={(o) => (v.video.orientation = o)} options={ORIENTATIONS.long.map((o) => ({ value: o, text: m.values.orientation[o]!, disabled: !ORIENTATIONS[v.video.format].includes(o) }))} />{#if form.error("video.orientation")}<p class="mt-1.5 text-sm text-red">{form.error("video.orientation")}</p>{/if}</div>
        <div class="grid gap-5 sm:grid-cols-2">
          <Row label={t.durationSeconds} hint={v.video.format === "short" ? t.durationHintShort : t.durationHintLong} error={form.error("video.durationSeconds")}>{#snippet children(a)}<Num {...a} min={seconds[0]} max={seconds[1]} value={v.video.durationSeconds} onchange={(n) => (v.video.durationSeconds = n)} onblur={() => form.touch("video.durationSeconds")} />{/snippet}</Row>
          {#if v.video.format === "long"}<Row label={t.shortsPerVideo} hint={t.shortsPerVideoHint} error={form.error("video.shortsPerVideo")}>{#snippet children(a)}<Num {...a} min={LIMITS.shortsPerVideo[0]} max={LIMITS.shortsPerVideo[1]} value={v.video.shortsPerVideo} onchange={(n) => (v.video.shortsPerVideo = n)} onblur={() => form.touch("video.shortsPerVideo")} />{/snippet}</Row>{/if}
        </div>
      </div>
    {/if}
  </div>
  <div>
    {@render head(t.article, t.articleHint, v.articleEnabled, (on) => (v.articleEnabled = on))}
    {#if v.articleEnabled}
      <div class="grid gap-5 pb-6 sm:grid-cols-2" transition:slide={{ duration: ms(260) }}>
        <Row label={t.words} hint={t.wordsHint} error={form.error("article.words")}>{#snippet children(a)}<Num {...a} min={LIMITS.words[0]} max={LIMITS.words[1]} step={100} value={v.article.words} onchange={(n) => (v.article.words = n)} onblur={() => form.touch("article.words")} />{/snippet}</Row>
        <div role="group" aria-label={t.translations}><p class="mb-2 font-medium">{t.translations}</p>
          {#if targets.length}<div class="flex flex-wrap gap-x-6 gap-y-2">{#each targets as l (l)}<Tick text={m.values.language[l]} disabled={readOnly} checked={v.article.translations.includes(l)} onchange={(on) => (v.article.translations = [...v.article.translations.filter((x) => x !== l), ...(on ? [l] : [])])} />{/each}</div>{:else}<p class="text-sm text-muted">{t.noTranslationTargets}</p>{/if}
          <p class="mt-1.5 text-sm text-muted">{t.translationsHint}</p>
        </div>
      </div>
    {/if}
  </div>
</div>
{#if form.error("form")}<p class="mt-3 text-sm text-red" role="alert">{form.error("form")}</p>{/if}
{#if v.videoEnabled && v.articleEnabled}
  <div class="mt-5"><p class="mb-2 font-medium">{t.lead}</p><Choice column name={t.lead} disabled={readOnly} value={v.lead} onpick={(l) => (v.lead = l)} options={[{ value: "video", text: t.leadVideo }, { value: "article", text: t.leadArticle }]} /><p class="mt-1.5 text-sm text-muted">{t.leadHint}</p></div>
{/if}
