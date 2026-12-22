<script lang="ts">
  import { untrack, type Snippet } from "svelte"
  import type { Language, PipelineDefinition } from "@/api/client"
  import ProductionCard from "@/features/settings/ProductionCard.svelte"
  import TemplatePick from "@/features/templates/TemplatePick.svelte"
  import { emptyOverride } from "@/features/voice/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useForm } from "@/lib/form.svelte"
  import { useQuery } from "@/lib/query"
  import { guardLeave } from "@/lib/router.svelte"
  import { allDocumentsQuery } from "@/queries/documents"
  import Choice from "@/ui/Choice.svelte"
  import Num from "@/ui/Num.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  import Zone from "@/ui/Zone.svelte"
  import { chosenKinds, LANGUAGES, LIMITS, makesChanges, toDefinition, validatePipeline, type PipelineFormValues, type SourceKind } from "./model"
  import Outputs from "./Outputs.svelte"
  import Refs from "./Refs.svelte"
  let { initial, submit, text, readOnly = false, banner }: { initial: PipelineFormValues; submit: (d: PipelineDefinition) => Promise<boolean>; text: string; readOnly?: boolean; banner?: Snippet } = $props()
  const w = useWorkspace()
  const t = m.pipelineForm
  const documents = useQuery(() => allDocumentsQuery(w.id))
  const known = $derived(documents.data && new Map(documents.data.map((d) => [d.id.toLowerCase(), d])))
  let done = $state(false)
  const form = untrack(() => useForm<PipelineFormValues>({
    initial,
    validate: (v) => { const r = validatePipeline(v, known); return { ...r.fields, form: r.form } },
    submit: async (v) => { if (!readOnly) done = await submit(toDefinition(v)) },
  }))
  guardLeave(() => (form.dirty && !done && !readOnly ? m.editor.discardTitle : null))
  const v = form.values
  const KINDS: SourceKind[] = ["prompt", "knowledge", "seo", "refresh", "visibility", "findings"]
  const words: Record<SourceKind, [string, string]> = {
    prompt: [t.systemPrompt, t.systemPromptHint],
    knowledge: [t.guidance, t.guidanceHint],
    seo: [t.seoBrief, t.seoBriefHint],
    findings: [t.findingsGuidance, t.findingsGuidanceHint],
    refresh: [t.refreshGuidance, t.refreshGuidanceHint],
    visibility: [t.visibilityBrief, t.visibilityBriefHint],
  }
  const changes = $derived(makesChanges(v.source.kind))
  const video = $derived(v.videoEnabled && !changes)
  function speak(l: string) {
    v.language = l as Language
    // An article is never translated into its own language, and voices belong to one.
    v.article.translations = v.article.translations.filter((x) => x !== l)
    v.voice = emptyOverride()
  }
</script>

{#snippet area(name: string, label: string, hint: string, rows: number, get: () => string, set: (s: string) => void)}
  <Row {label} {hint} error={form.error(name)}>{#snippet children({ id, describedby, invalid })}<textarea {id} {rows} class="input" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={get, set} onblur={() => form.touch(name)}></textarea>{/snippet}</Row>
{/snippet}

<form novalidate onsubmit={form.submit}>
  <fieldset disabled={readOnly} class="min-w-0">
    <Panel title={t.sections.basics}>
      <div class="grid gap-5 sm:grid-cols-[minmax(0,1fr)_12rem]">
        <Text {form} name="name" label={t.name} placeholder={t.namePlaceholder} autocomplete="off" maxlength={LIMITS.name + 20} />
        <Row label={t.language}>{#snippet children({ id })}<Pick {id} value={v.language} options={LANGUAGES.map((l) => ({ value: l, text: m.values.language[l]! }))} onpick={speak} disabled={readOnly} />{/snippet}</Row>
      </div>
    </Panel>
    <Panel title={t.sections.source}>
      <div class="grid gap-6">
        <Choice cards name={t.sourceKind} value={v.source.kind} disabled={readOnly} onpick={(k) => (v.source.kind = k)} options={KINDS.map((k) => ({ value: k, text: t.sourceKinds[k], hint: t.sourceKindHints[k] }))} />
        {#if v.source.kind === "seo"}
          <div class="grid gap-5 sm:grid-cols-2">
            {@render area("source.includeKeywords", t.includeKeywords, `${t.includeHint} ${t.termLimits}`, 3, () => v.source.includeKeywords, (s) => (v.source.includeKeywords = s))}
            {@render area("source.excludeKeywords", t.excludeKeywords, `${t.excludeHint} ${t.termLimits}`, 3, () => v.source.excludeKeywords, (s) => (v.source.excludeKeywords = s))}
          </div>
        {/if}
        {@render area("source.instructions", words[v.source.kind][0], words[v.source.kind][1], 6, () => v.source.instructions, (s) => (v.source.instructions = s))}
        {#if v.source.kind === "knowledge"}<Refs {form} refs={() => v.source.refs} path="source.refs" label={t.refs} hint={t.refsHint} {readOnly} />{/if}
      </div>
    </Panel>
    <Panel title={t.sections.outputs} description={changes ? undefined : t.outputsHint}>
      {#if changes}<p class="max-w-[42rem]">{v.source.kind === "refresh" ? t.refreshOutput : t.changeOutput}</p>{:else}<Outputs {form} language={v.language} {readOnly} />{/if}
    </Panel>
    {#if !changes}<Panel title={t.sections.style} description={t.styleHint}><TemplatePick value={v.templateId} onchange={(id) => (v.templateId = id)} kinds={chosenKinds(v)} {readOnly} /></Panel>{/if}
    <Panel title={t.sections.schedule} description={t.scheduleHint}>
      <div class="grid gap-5">
        <Choice name={t.sections.schedule} value={v.scheduled ? "scheduled" : "manual"} disabled={readOnly} onpick={(s) => (v.scheduled = s === "scheduled")} options={[{ value: "manual", text: t.manualOnly }, { value: "scheduled", text: t.scheduled }]} />
        {#if v.scheduled}
          <div>
            <Row label={t.cron} hint={t.cronHint} error={form.error("schedule.cron")}>{#snippet children({ id, describedby, invalid })}<input {id} class="input max-w-72 font-mono text-sm" spellcheck="false" autocomplete="off" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={v.schedule.cron} onblur={() => form.touch("schedule.cron")} />{/snippet}</Row>
            <div class="mt-3 flex flex-wrap gap-1.5" role="group" aria-label={t.presets}>{#each m.presets as p (p.cron)}<button type="button" class={["btn btn-sm", v.schedule.cron.trim() === p.cron ? "bg-blue-soft text-blue-ink" : "btn-quiet"]} aria-pressed={v.schedule.cron.trim() === p.cron} onclick={() => (v.schedule.cron = p.cron)}>{p.label}</button>{/each}</div>
          </div>
          <div class="grid gap-5 sm:grid-cols-[minmax(0,1fr)_12rem]">
            <Row label={t.timezone} error={form.error("schedule.timezone")}>{#snippet children({ id, invalid })}<Zone {id} {invalid} value={v.schedule.timezone} disabled={readOnly} onpick={(z) => (v.schedule.timezone = z)} onblur={() => form.touch("schedule.timezone")} />{/snippet}</Row>
            <Row label={t.batch} hint={t.batchHint} error={form.error("schedule.batch")}>{#snippet children(a)}<Num {...a} min={LIMITS.batch[0]} max={LIMITS.batch[1]} value={v.schedule.batch} onchange={(n) => (v.schedule.batch = n)} onblur={() => form.touch("schedule.batch")} />{/snippet}</Row>
          </div>
        {/if}
      </div>
    </Panel>
    <ProductionCard layer="pipeline" value={v.production} onchange={(p) => (v.production = p)} voice={v.voice} onvoice={(o) => (v.voice = o)} language={v.language} {video} longVideo={video && v.video.format === "long"} {readOnly} />
  </fieldset>
  {@render banner?.()}
  <div class="mt-6 flex justify-end gap-2"><a class="btn btn-quiet" href={w.href("pipelines")}>{readOnly ? m.common.back : m.common.cancel}</a>{#if !readOnly}<button class="btn btn-ink" disabled={form.submitting}>{form.submitting ? m.common.saving : text}</button>{/if}</div>
</form>
