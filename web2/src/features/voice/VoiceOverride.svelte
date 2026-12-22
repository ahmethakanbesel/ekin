<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { voicesQuery, voiceSettingsQuery } from "@/queries/voice"
  import Group from "@/ui/Group.svelte"
  import Inherit from "@/ui/Inherit.svelte"
  import Setting from "@/ui/Setting.svelte"
  import Slide from "@/ui/Slide.svelte"
  import { engineFor, enginesFor, formatDecimal, type VoiceOverrideValues } from "./model"
  import VoicePick from "./VoicePick.svelte"
  /** Another narrator, voice or speed than the workspace's, for one pipeline or request. */
  let { language, value, onchange, readOnly = false }: { language: string; value: VoiceOverrideValues; onchange: (v: VoiceOverrideValues) => void; readOnly?: boolean } = $props()
  const w = useWorkspace()
  const engines = useQuery(voicesQuery)
  const settings = useQuery(() => voiceSettingsQuery(w.id))
  const t = m.voice.override
  const list = $derived(enginesFor(engines.data, language))
  const stored = $derived(settings.data?.languages[language])
  const theirs = $derived(engineFor(engines.data, language, stored?.engine))
  const engine = $derived(value.engine ? engineFor(engines.data, language, value.engine) : theirs)
  const source = $derived(stored ? w.ws.name : m.settings.layers.builtIn)
  const name = (id?: string) => {
    const e = engineFor(engines.data, language, id)
    return e ? (e.cloud ? m.voice.cloudEngine(e.name) : e.name) : "…"
  }
  const voiceIn = (e: typeof engine, id = "") => e?.voices.find((v) => v.id === id)?.label ?? (id || "…")
  // Another engine starts from its own voice, not from the workspace's.
  const voice = $derived(value.engine ? { value: voiceIn(engine, engine?.defaultVoice), source: m.settings.layers.builtIn } : { value: voiceIn(theirs, stored?.voice ?? theirs?.defaultVoice), source })
  const base = $derived(stored?.speed ?? 1)
  const speed = $derived(value.speed ? Number(value.speed) : base)
  const times = (n: number) => m.voice.speedValue(formatDecimal(n))
</script>

<Group title={t.title}>
  {#if list.length > 1}
    <Setting label={t.engine} inherited={{ value: name(stored?.engine), source }} set={!!value.engine} {readOnly} onreset={() => onchange({ ...value, engine: "", voice: "" })}>
      {#snippet children({ id, describedby })}<Inherit {id} {describedby} value={value.engine} options={list.map((e) => ({ value: e.id, text: name(e.id) }))} from={name(stored?.engine)} disabled={readOnly} onpick={(engine) => onchange({ ...value, engine, voice: "" })} />{/snippet}
    </Setting>
  {/if}
  <Setting label={t.voice} inherited={voice} set={!!value.voice} {readOnly} onreset={() => onchange({ ...value, voice: "" })}>
    {#snippet children({ id, describedby })}{#if engine}<VoicePick {id} {describedby} {engine} {language} value={value.voice} from={voice.value} disabled={readOnly} onpick={(v) => onchange({ ...value, voice: v })} />{:else}<p class="text-muted">{m.common.loading}</p>{/if}{/snippet}
  </Setting>
  <Setting label={t.speed} hint={value.speed && engine ? m.voice.speedHint(formatDecimal(engine.minSpeed), formatDecimal(engine.maxSpeed)) : undefined} inherited={{ value: times(base), source }} set={!!value.speed} {readOnly} onreset={() => onchange({ ...value, speed: "" })}>
    {#snippet children({ id, describedby })}
      {#if engine}<Slide {id} {describedby} label={t.speed} text={times(speed)} min={engine.minSpeed} max={engine.maxSpeed} value={speed} disabled={readOnly} onchange={(n) => onchange({ ...value, speed: String(n) })} />{/if}
    {/snippet}
  </Setting>
</Group>
<p class="mt-3 text-sm"><a class="link" href={w.href("settings/voice")}>{t.settingsLink}</a></p>
