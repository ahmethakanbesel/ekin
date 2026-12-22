<script lang="ts">
  import { untrack } from "svelte"
  import type { Language, OpenSEOStatus, SEOProfile } from "@/api/client"
  import { toInt } from "@/features/pipelines/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { formatInteger } from "@/lib/format"
  import { toast } from "@/lib/toast.svelte"
  import { useSaveSeoProfile } from "@/queries/seo"
  import Banner from "@/ui/Banner.svelte"
  import Chips from "@/ui/Chips.svelte"
  import Note from "@/ui/Note.svelte"
  import Num from "@/ui/Num.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Slide from "@/ui/Slide.svelte"
  import Text from "@/ui/Text.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  import { countryOf, DEFAULT_MAX_DIFFICULTY, estimateCredits, isDomain, marketLabel, MAX_COMPETITORS, MAX_SEEDS, normalizeDomain } from "./openseo"
  let { profile: p, status }: { profile: SEOProfile; status: OpenSEOStatus | undefined } = $props()
  const w = useWorkspace()
  const t = m.seo
  const save = untrack(() => useSaveSeoProfile(w.id))
  const direct = $derived(!!status?.configured && !status.error)
  const projects = $derived(status?.projects ?? [])
  const clean = (s: string) => s.trim().replace(/^https?:\/\//, "").replace(/\/+$/, "")
  const form = untrack(() => useForm({
    initial: { domain: p.domain, country: p.country, language: p.language, topics: p.topics, projectId: p.projectId ?? "", seeds: p.seeds ?? [], competitors: p.competitors ?? [], maxDifficulty: p.maxDifficulty || DEFAULT_MAX_DIFFICULTY, minVolume: p.minVolume ? String(p.minVolume) : "", weekly: p.weekly ?? false },
    validate: (v) => ({
      projectId: direct && !v.projectId ? t.projectRequired : undefined,
      country: /^[A-Za-z]{2}$/.test(v.country.trim()) ? undefined : t.countryInvalid,
      minVolume: v.minVolume.trim() === "" || toInt(v.minVolume) !== undefined ? undefined : t.minVolumeInvalid,
    }),
    async submit(v) {
      try {
        await save.mutateAsync({ ...v, domain: clean(v.domain), country: v.country.trim().toUpperCase(), topics: v.topics.trim(), minVolume: toInt(v.minVolume) ?? 0 })
        toast.success(t.profileSaved)
      } catch {
        // shown in the form
      }
    },
  }))
  const v = form.values
  const options = $derived([...projects.map((x) => ({ value: x.id, text: x.name, hint: [x.domain, marketLabel(x)].filter(Boolean).join(" · ") })), ...(v.projectId && !projects.some((x) => x.id === v.projectId) ? [{ value: v.projectId, text: t.projectUnknown(v.projectId) }] : [])])
  /** A project fills in what is still empty. */
  function pick(id: string) {
    v.projectId = id
    const x = projects.find((y) => y.id === id)
    if (!x) return
    if (!v.domain.trim() && x.domain) v.domain = clean(x.domain)
    const country = countryOf(x.locationCode)
    if (!v.country.trim() && country) v.country = country
  }
  const credits = $derived.by(() => {
    const live = estimateCredits(v.seeds, v.topics, v.competitors)
    return form.dirty ? live : (p.estimatedCredits ?? live)
  })
</script>

{#if !w.canManage}<Note text={t.profileReadOnly} />{/if}
<form novalidate onsubmit={form.submit}>
  <fieldset disabled={!w.canManage} class="grid gap-5">
    {#if direct}<Row label={t.project} hint={projects.length ? t.projectHint : t.projectsNone} error={form.error("projectId")}>{#snippet children(x)}<Pick {...x} value={v.projectId} {options} placeholder={t.projectPlaceholder} disabled={!w.canManage || !options.length} onpick={pick} onblur={() => form.touch("projectId")} />{/snippet}</Row>{/if}
    <Text {form} name="domain" label={t.domain} hint={t.domainHint} placeholder={t.domainPlaceholder} autocomplete="off" spellcheck="false" />
    <div class="grid items-start gap-5 sm:grid-cols-2">
      <Text {form} name="country" label={t.country} hint={t.countryHint} maxlength={2} autocomplete="off" class="input uppercase" />
      <Row label={t.language}>{#snippet children({ id })}<Pick {id} value={v.language} disabled={!w.canManage} options={(["en", "tr"] as const).map((l) => ({ value: l, text: m.values.language[l] }))} onpick={(l) => (v.language = l as Language)} />{/snippet}</Row>
    </div>
    <Text {form} name="topics" rows={4} label={t.topics} hint={t.topicsHint} placeholder={t.topicsPlaceholder} />
    <div class="border-t border-line pt-6"><h3>{t.directTitle}</h3>{#if status && !direct}<p class="mt-0.5 text-sm text-muted">{t.directInactive}</p>{/if}</div>
    <Row label={t.seeds} hint={t.seedsHint(MAX_SEEDS)}>{#snippet children({ id, describedby })}<Chips {id} {describedby} value={v.seeds} onchange={(s) => (v.seeds = s)} normalize={(s) => s.trim().split(/\s+/).join(" ")} max={MAX_SEEDS} disabled={!w.canManage} placeholder={t.seedsPlaceholder} />{/snippet}</Row>
    <Row label={t.competitors} hint={t.competitorsHint(MAX_COMPETITORS)}>{#snippet children({ id, describedby })}<Chips {id} {describedby} value={v.competitors} onchange={(s) => (v.competitors = s)} normalize={normalizeDomain} validate={(d) => (isDomain(d) ? undefined : t.competitorInvalid)} max={MAX_COMPETITORS} disabled={!w.canManage} placeholder={t.competitorsPlaceholder} />{/snippet}</Row>
    <div class="grid items-start gap-x-10 gap-y-5 sm:grid-cols-2">
      <Row label={t.maxDifficulty} hint={t.maxDifficultyHint}>{#snippet children({ id, describedby })}<Slide {id} {describedby} label={t.maxDifficulty} text={String(v.maxDifficulty)} min={1} max={100} step={1} value={v.maxDifficulty} disabled={!w.canManage} onchange={(n) => (v.maxDifficulty = Math.round(n))} />{/snippet}</Row>
      <Row label={t.minVolume} hint={t.minVolumeHint} error={form.error("minVolume")}>{#snippet children(x)}<Num {...x} min={0} step={10} placeholder="0" value={v.minVolume} onchange={(s) => (v.minVolume = s)} onblur={() => form.touch("minVolume")} />{/snippet}</Row>
    </div>
    <Row line label={t.weekly} hint={t.weeklyHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} disabled={!w.canManage} checked={v.weekly} onchange={(on) => (v.weekly = on)} />{/snippet}</Row>
    {#if !status || direct}<p aria-live="polite" class="text-sm">{credits > 0 ? t.estimate(formatInteger(credits)) : t.estimateNone}</p>{/if}
    {#if save.error}<Banner title={errorMessage(save.error)} />{/if}
    {#if w.canManage}<Save dirty={form.dirty} saving={form.submitting} />{/if}
  </fieldset>
</form>
