<script lang="ts">
  import type { VoiceEngine } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { elevenLabsAccountQuery } from "@/queries/voice"
  import Pick, { type Option } from "@/ui/Pick.svelte"
  import Skel from "@/ui/Skel.svelte"
  import ElevenLabsState from "./ElevenLabsState.svelte"
  import { elevenLabsVoiceLabel, groupVoices, shortLabel, sortElevenLabsVoices } from "./model"
  /** An engine's voices; ElevenLabs' come from the account. With `from`, the first option leaves the choice to the layer above. */
  let { engine, language, value, onpick, from, id, describedby, disabled = false }: { engine: VoiceEngine; language: string; value: string; onpick: (voice: string) => void; from?: string; id?: string; describedby?: string; disabled?: boolean } = $props()
  const w = useWorkspace()
  const t = m.voice.elevenlabs
  const listed = $derived(engine.voices.length > 0)
  const account = useQuery(() => ({ ...elevenLabsAccountQuery(w.id), enabled: !listed }))
  const NONE = "__inherit"
  const voices = $derived.by((): Option[] => {
    if (listed) {
      const groups = groupVoices(engine.voices)
      return groups.flatMap((g) => g.voices.map((v) => (groups.length > 1 ? { value: v.id, text: shortLabel(v), group: g.label } : { value: v.id, text: v.label })))
    }
    const all = sortElevenLabsVoices(account.data?.voices ?? [], language).map((v) => ({ value: v.id, text: elevenLabsVoiceLabel(v), group: v.languages.includes(language) ? t.verified(m.voice.languages[language] ?? language) : t.otherVoices }))
    return value && !all.some((o) => o.value === value) ? [{ value, text: t.unlisted(value) }, ...all] : all
  })
  const options = $derived(from === undefined ? voices : [{ value: NONE, text: m.settings.inheritOption(from) }, ...voices])
</script>

{#if !listed && account.isPending}<Skel rows={1} h="2.5rem" />
{:else if !listed && account.isError}<p class="text-sm text-red">{t.failed}</p>
{:else if !listed && account.data && (!account.data.configured || account.data.error)}<ElevenLabsState account={account.data} />
{:else}<Pick {id} {describedby} {disabled} value={value || (from === undefined ? "" : NONE)} placeholder={t.pickVoice} {options} onpick={(v) => onpick(v === NONE ? "" : v)} class={value ? "" : "text-muted"} />{/if}
