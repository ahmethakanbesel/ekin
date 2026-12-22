<script lang="ts">
  import { untrack } from "svelte"
  import type { Language } from "@/api/client"
  import { chosenKinds, LANGUAGES } from "@/features/pipelines/model"
  import Outputs from "@/features/pipelines/Outputs.svelte"
  import Refs from "@/features/pipelines/Refs.svelte"
  import ProductionCard from "@/features/settings/ProductionCard.svelte"
  import TemplatePick from "@/features/templates/TemplatePick.svelte"
  import { emptyOverride } from "@/features/voice/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { formatInteger } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { go, guardLeave } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { allDocumentsQuery } from "@/queries/documents"
  import { useCreateStories } from "@/queries/stories"
  import Back from "@/ui/Back.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Head from "@/ui/Head.svelte"
  import Num from "@/ui/Num.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  import { defaultRequestValues, REQUEST_LIMITS, toAdHocInput, validateRequest, type RequestFormValues } from "./model"
  /** Asks for stories on one idea, outside any pipeline. */
  const w = useWorkspace()
  const t = m.request
  const create = untrack(() => useCreateStories(w.id))
  const documents = useQuery(() => allDocumentsQuery(w.id))
  const known = $derived(documents.data && new Map(documents.data.map((d) => [d.id.toLowerCase(), d])))
  const form = useForm<RequestFormValues>({
    initial: defaultRequestValues(),
    validate: (v) => { const r = validateRequest(v, known); return { ...r.fields, form: r.form } },
    async submit(v) {
      try {
        await create.mutateAsync(toAdHocInput(v))
      } catch (err) {
        toast.error(errorMessage(err))
        return
      }
      toast.success(t.queued, { description: t.queuedBody })
      void go(`${w.href("stories")}?tab=progress`, { force: true })
    },
  })
  const v = form.values
  guardLeave(() => (v.idea.trim() && !create.isSuccess ? m.editor.discardTitle : null))
  function speak(l: string) {
    v.language = l as Language
    v.article.translations = v.article.translations.filter((x) => x !== l)
    v.voice = emptyOverride()
  }
</script>

<div class="page page-narrow">
  <Back href={w.href("stories")} text={m.nav.review} />
  {#if !w.canEdit}<Empty title={t.forbidden} />
  {:else}
    <Head title={t.title} description={t.description} />
    <form novalidate onsubmit={form.submit}>
      <Panel title={t.sections.idea}>
        <div class="grid gap-5">
          <Row label={t.idea} hint={t.ideaHint} error={form.error("idea")}>
            {#snippet after()}<span class="num ml-auto text-xs text-muted">{t.ideaCount(formatInteger([...v.idea].length), formatInteger(REQUEST_LIMITS.idea))}</span>{/snippet}
            {#snippet children({ id, describedby, invalid })}<textarea {id} rows="7" class="input min-h-40 text-[1.0625rem]" placeholder={t.ideaPlaceholder} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={v.idea} onblur={() => form.touch("idea")}></textarea>{/snippet}
          </Row>
          <div class="grid gap-5 sm:grid-cols-2">
            <Row label={t.count} hint={t.countHint} error={form.error("count")}>{#snippet children(a)}<Num {...a} min={REQUEST_LIMITS.count[0]} max={REQUEST_LIMITS.count[1]} value={v.count} onchange={(n) => (v.count = n)} onblur={() => form.touch("count")} />{/snippet}</Row>
            <Row label={t.language}>{#snippet children({ id })}<Pick {id} value={v.language} options={LANGUAGES.map((l) => ({ value: l, text: m.values.language[l]! }))} onpick={speak} />{/snippet}</Row>
          </div>
        </div>
      </Panel>
      <Panel title={t.sections.outputs} description={t.outputsHint}><Outputs {form} language={v.language} /></Panel>
      <Panel title={t.sections.extras} description={t.extrasHint}>
        <div class="grid gap-6">
          <Text {form} name="style" rows={3} label={t.style} hint={t.styleHint} placeholder={t.stylePlaceholder} />
          <div class="@container"><TemplatePick value={v.templateId} onchange={(id) => (v.templateId = id)} kinds={chosenKinds(v)} /></div>
          <Refs {form} refs={() => v.refs} path="refs" label={t.refs} hint={t.refsHint} />
        </div>
      </Panel>
      <ProductionCard layer="request" value={v.production} onchange={(p) => (v.production = p)} voice={v.voice} onvoice={(o) => (v.voice = o)} language={v.language} video={v.videoEnabled} longVideo={v.videoEnabled && v.video.format === "long"} />
      {#if create.error}<Banner title={t.serverError}>{errorMessage(create.error)}</Banner>{/if}
      <div class="mt-6 flex justify-end gap-2"><a class="btn btn-quiet" href={w.href("stories")}>{m.common.cancel}</a><button class="btn btn-ink" disabled={form.submitting}>{form.submitting ? t.submitting : t.submit}</button></div>
    </form>
  {/if}
</div>
