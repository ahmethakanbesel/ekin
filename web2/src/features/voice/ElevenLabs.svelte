<script lang="ts">
  import type { ElevenLabsSettings } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { elevenLabsAccountQuery } from "@/queries/voice"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Slide from "@/ui/Slide.svelte"
  import Tick from "@/ui/Tick.svelte"
  import { formatDecimal } from "./model"
  let { language, value, onchange, disabled }: { language: string; value: ElevenLabsSettings; onchange: (v: ElevenLabsSettings) => void; disabled: boolean } = $props()
  const w = useWorkspace()
  const t = m.voice.elevenlabs
  const account = useQuery(() => elevenLabsAccountQuery(w.id))
  const models = $derived((account.data?.models ?? []).filter((x) => !x.languages.length || x.languages.includes(language)))
  const model = $derived(models.find((x) => x.id === value.model))
  const options = $derived([...(model ? [] : [{ value: value.model, text: value.model }]), ...models.map((x) => ({ value: x.id, text: x.name || x.id }))])
  const a = $derived(account.data)
  const sliders = $derived([
    { key: "stability", label: t.stability, hint: t.stabilityHint, off: false },
    { key: "similarityBoost", label: t.similarity, hint: t.similarityHint, off: false },
    { key: "style", label: t.style, hint: t.styleHint, off: !!model && !model.canStyle },
  ] as const)
</script>

<section class="mt-7 rounded-2xl bg-fill p-5">
  <h3>{t.title}</h3>
  <p class="mt-0.5 text-sm text-muted">{t.billing}{#if a?.characterLimit !== undefined && a.characterCount !== undefined}{" "}{t.usage(formatInteger(a.characterCount), formatInteger(a.characterLimit), a.tier ?? "")}{/if}</p>
  <div class="mt-5 grid gap-x-10 gap-y-6 md:grid-cols-2">
    <Row label={t.model} hint={model ? t.modelHint(formatDecimal(model.costMultiplier), formatInteger(model.maxCharacters)) : undefined}>{#snippet children({ id, describedby })}<Pick {id} {describedby} value={value.model} {options} {disabled} onpick={(x) => onchange({ ...value, model: x })} />{/snippet}</Row>
    <div class="md:pt-8"><Tick text={t.speakerBoost} checked={value.speakerBoost} disabled={disabled || (!!model && !model.canSpeakerBoost)} onchange={(on) => onchange({ ...value, speakerBoost: on })} /></div>
    {#each sliders as s (s.key)}<Row label={s.label} hint={s.hint}>{#snippet children({ id, describedby })}<Slide {id} {describedby} label={s.label} text={formatDecimal(value[s.key])} min={0} max={1} value={value[s.key]} disabled={disabled || s.off} onchange={(n) => onchange({ ...value, [s.key]: n })} />{/snippet}</Row>{/each}
  </div>
</section>
