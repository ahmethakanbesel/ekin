<script lang="ts">
  import { untrack } from "svelte"
  import Play from "@lucide/svelte/icons/play"
  import { isApiError, type Language, type VoiceConfig } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { usePreviewVoice } from "@/queries/voice"
  import Banner from "@/ui/Banner.svelte"
  import Row from "@/ui/Row.svelte"
  import { VOICE_LIMITS } from "./model"
  /** Hear the settings as they are on the page, before saving them. */
  let { lang, config, disabled }: { lang: string; config: VoiceConfig; disabled: boolean } = $props()
  const w = useWorkspace()
  const t = m.voice
  const preview = untrack(() => usePreviewVoice(w.id))
  let text = $state("")
  let audio = $state<string>()
  let stop: AbortController | undefined
  const long = $derived([...text.trim()].length > VOICE_LIMITS.sample)
  $effect(() => () => stop?.abort())
  $effect(() => { const u = audio; return () => { if (u) URL.revokeObjectURL(u) } })
  async function run() {
    stop?.abort()
    stop = new AbortController()
    try {
      audio = URL.createObjectURL(await preview.mutateAsync({ language: lang as Language, config, text: text.trim(), signal: stop.signal }))
    } catch {
      // shown below
    }
  }
  const failure = $derived.by(() => {
    const e = preview.error
    if (!e || e instanceof DOMException) return
    if (isApiError(e, "PreviewTimeout")) return t.previewTimeout
    if (isApiError(e, "PreviewFailed")) return e.message || t.previewFailed
    return errorMessage(e)
  })
</script>

<section class="grid content-start gap-3">
  <h3>{t.previewTitle}</h3>
  <Row label={t.sampleLabel} hint={t.sampleHint} error={long ? t.sampleTooLong : undefined}>{#snippet children({ id, describedby })}<textarea {id} rows="3" class="input" placeholder={t.samples[lang]} aria-describedby={describedby} aria-invalid={long || undefined} bind:value={text}></textarea>{/snippet}</Row>
  <div class="flex flex-wrap items-center gap-3">
    <button type="button" class="btn btn-quiet" disabled={disabled || long || preview.isPending} title={w.canEdit ? undefined : t.previewForbidden} onclick={run}>{#if preview.isPending}<span class="spinner"></span>{t.previewing}{:else}<Play />{t.preview}{/if}</button>
    {#if preview.isPending}<span class="text-sm text-muted" role="status">{t.previewWaiting}</span>{:else if audio}<!-- They asked to hear it. --><audio controls src={audio} class="h-10 max-w-full" {@attach (a) => void a.play().catch(() => {})}></audio>{/if}
  </div>
  {#if failure}<Banner title={t.previewFailed}>{failure}</Banner>{/if}
</section>
