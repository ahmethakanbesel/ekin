<script lang="ts">
  import { untrack } from "svelte"
  import Dices from "@lucide/svelte/icons/dices"
  import type { VoiceConfig, VoiceEngine, VoiceSettings } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { toast } from "@/lib/toast.svelte"
  import { useSaveVoiceSettings } from "@/queries/voice"
  import Group from "@/ui/Group.svelte"
  import Inherit from "@/ui/Inherit.svelte"
  import SaveBar from "@/ui/SaveBar.svelte"
  import Setting from "@/ui/Setting.svelte"
  import Slide from "@/ui/Slide.svelte"
  import ElevenLabs from "./ElevenLabs.svelte"
  import Lexicon from "./Lexicon.svelte"
  import { defaultConfig, ELEVENLABS_DEFAULTS, engineFor, formatDecimal, fromLexicon, QUALITIES, switchEngine, toLexicon, validateLexicon, VOICE_LIMITS, type LexiconRow } from "./model"
  import Sample from "./Sample.svelte"
  import VoicePick from "./VoicePick.svelte"
  /** How the workspace narrates one language. */
  let { lang, engines, settings }: { lang: string; engines: VoiceEngine[]; settings: VoiceSettings } = $props()
  const w = useWorkspace()
  const t = m.voice
  const built = m.settings.layers.builtIn
  const save = untrack(() => useSaveVoiceSettings(w.id))
  const stored = untrack(() => settings.languages[lang] ?? defaultConfig(engines[0]!))
  const words = untrack(() => fromLexicon(settings.lexicon[lang]))
  const seedText = stored.seed === undefined ? "" : String(stored.seed)
  let config = $state.raw<VoiceConfig>(stored)
  let seed = $state(seedText)
  let rows = $state.raw<LexiconRow[]>(words)
  let submitted = $state(false)
  const find = (id?: string) => engineFor(engines, lang, id)!
  const engine = $derived(find(config.engine))
  const first = $derived(engines[0]!)
  const theirs = $derived(find(stored.engine))
  const base = $derived(defaultConfig(engine))
  const name = $derived(t.languages[lang] ?? lang)
  const off = $derived(!w.canManage || save.isPending)
  const said = (e: VoiceEngine) => (e.cloud ? t.cloudEngine(e.name) : e.name)
  const set = (patch: Partial<VoiceConfig>) => (config = { ...config, ...patch })
  const seedError = $derived(!seed.trim() || (/^\d+$/.test(seed.trim()) && Number(seed) <= VOICE_LIMITS.seed[1]) ? undefined : t.seedInvalid)
  const effective = $derived<VoiceConfig>({
    engine: engine.id,
    voice: config.voice,
    speed: config.speed,
    sentencePause: config.sentencePause,
    paragraphPause: config.paragraphPause,
    seed: engine.hasSeed && seed.trim() && !seedError ? Number(seed) : undefined,
    quality: engine.hasQuality ? (config.quality ?? "fp32") : undefined,
    elevenlabs: engine.id === "elevenlabs" ? (config.elevenlabs ?? ELEVENLABS_DEFAULTS) : undefined,
  })
  const problems = $derived(validateLexicon(rows))
  const same = (a: unknown, b: unknown) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null)
  const quality = $derived(config.quality ?? "fp32")
  const oldQuality = stored.quality ?? "fp32"
  const reworded = $derived(rows.length !== words.length || !same(toLexicon(rows), toLexicon(words)))
  const changed = $derived(
    [
      engine.id !== theirs.id && t.engineLabel,
      config.voice !== stored.voice && t.voice,
      engine.hasQuality && quality !== oldQuality && t.quality,
      seed.trim() !== seedText && t.seed,
      config.speed !== stored.speed && t.speed,
      config.sentencePause !== stored.sentencePause && t.sentencePause,
      config.paragraphPause !== stored.paragraphPause && t.paragraphPause,
      !same(config.elevenlabs, stored.elevenlabs) && t.elevenlabs.title,
      reworded && t.lexiconTitle,
    ].filter(Boolean) as string[]
  )
  async function submit(e: Event) {
    e.preventDefault()
    submitted = true
    if (seedError || problems.rows.size || problems.list) return
    try {
      await save.mutateAsync({ languages: { ...settings.languages, [lang]: effective }, lexicon: { ...settings.lexicon, [lang]: toLexicon(rows) } })
      toast.success(t.saved(name))
    } catch {
      // shown in the bar
    }
  }
  const seconds = (n: number) => t.seconds(formatDecimal(n))
  const paces = $derived([
    { key: "speed", label: t.speed, hint: t.speedHint(formatDecimal(engine.minSpeed), formatDecimal(engine.maxSpeed)), show: (n: number) => t.speedValue(formatDecimal(n)), min: engine.minSpeed, max: engine.maxSpeed },
    { key: "sentencePause", label: t.sentencePause, hint: engine.id === "elevenlabs" ? t.elevenlabs.sentencePauseHint : t.pauseHint, show: seconds, min: VOICE_LIMITS.pause[0], max: VOICE_LIMITS.pause[1] },
    { key: "paragraphPause", label: t.paragraphPause, hint: t.pauseHint, show: seconds, min: VOICE_LIMITS.pause[0], max: VOICE_LIMITS.pause[1] },
  ] as const)
</script>

<form novalidate onsubmit={submit} class="border-t border-line py-9 first:border-t-0 first:pt-0">
  <h2 class="text-xl">{name}</h2>
  <p class="mt-0.5 mb-6 text-sm text-muted">{t.engine(said(theirs))}</p>
  <Group title={t.groups.narrator}>
    <Setting label={t.engineLabel} hint={engine.cloud ? t.cloudHint : t.localHint} inherited={{ value: said(first), source: built }} set={engine.id !== first.id} dirty={engine.id !== theirs.id} readOnly={off} onreset={() => (config = switchEngine(config, first))}>
      {#snippet children({ id, describedby })}<Inherit {id} {describedby} value={engine.id === first.id ? "" : engine.id} from={said(first)} options={engines.slice(1).map((e) => ({ value: e.id, text: said(e) }))} disabled={off || engines.length < 2} onpick={(v) => (config = switchEngine(config, v ? find(v) : first))} />{/snippet}
    </Setting>
    <Setting label={t.voice} inherited={{ value: engine.voices.find((v) => v.id === base.voice)?.label ?? (base.voice || "…"), source: built }} set={config.voice !== base.voice} dirty={config.voice !== stored.voice} readOnly={off} onreset={() => set({ voice: base.voice })}>
      {#snippet children({ id, describedby })}<VoicePick {id} {describedby} {engine} language={lang} value={config.voice} disabled={off} onpick={(v) => v && set({ voice: v })} />{/snippet}
    </Setting>
    {#if engine.hasQuality}
      <Setting label={t.quality} hint={t.qualityHint} inherited={{ value: t.qualities.fp32!, source: built }} set={quality !== "fp32"} dirty={quality !== oldQuality} readOnly={off} onreset={() => set({ quality: "fp32" })}>
        {#snippet children({ id, describedby })}<Inherit {id} {describedby} value={quality === "fp32" ? "" : quality} from={t.qualities.fp32!} options={QUALITIES.slice(1).map((q) => ({ value: q, text: t.qualities[q]! }))} disabled={off} onpick={(q) => set({ quality: (q || "fp32") as VoiceConfig["quality"] })} />{/snippet}
      </Setting>
    {/if}
    {#if engine.hasSeed}
      <Setting label={t.seed} hint={t.seedHint} error={seedError} inherited={{ value: t.seedDefault, source: built }} set={seed.trim() !== ""} dirty={seed.trim() !== seedText} readOnly={off} onreset={() => (seed = "")}>
        {#snippet children({ id, describedby })}<div class="flex gap-2"><input {id} class="input num" inputmode="numeric" placeholder={t.seedDefault} disabled={off} aria-describedby={describedby} aria-invalid={!!seedError || undefined} bind:value={seed} /><button type="button" class="btn btn-quiet" disabled={off} onclick={() => (seed = String(Math.floor(Math.random() * (VOICE_LIMITS.seed[1] + 1))))}><Dices />{t.newTake}</button></div>{/snippet}
      </Setting>
    {/if}
  </Group>
  <Group title={t.groups.pace}>
    {#each paces as p (p.key)}
      <Setting label={p.label} hint={p.hint} inherited={{ value: p.show(base[p.key]), source: built }} set={config[p.key] !== base[p.key]} dirty={config[p.key] !== stored[p.key]} readOnly={off} onreset={() => set({ [p.key]: base[p.key] })}>
        {#snippet children({ id, describedby })}<Slide {id} {describedby} label={p.label} text={p.show(config[p.key])} min={p.min} max={p.max} value={config[p.key]} disabled={off} onchange={(n) => set({ [p.key]: n })} />{/snippet}
      </Setting>
    {/each}
  </Group>
  {#if engine.id === "elevenlabs"}<ElevenLabs language={lang} value={config.elevenlabs ?? ELEVENLABS_DEFAULTS} onchange={(elevenlabs) => set({ elevenlabs })} disabled={off} />{/if}
  <div class="mt-9 grid gap-x-12 gap-y-9 2xl:grid-cols-2">
    <Sample {lang} config={effective} disabled={!w.canEdit || !!seedError} />
    <Lexicon {rows} onchange={(r) => (rows = r)} errors={problems} show={submitted} disabled={off} />
  </div>
  {#if w.canManage}<SaveBar {changed} saving={save.isPending} text={t.save} error={save.error ? errorMessage(save.error) : undefined} ondiscard={() => { config = stored; seed = seedText; rows = words; submitted = false }} />{/if}
</form>
