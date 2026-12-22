<script lang="ts">
  import { untrack } from "svelte"
  import type { Pipeline } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useRetained } from "@/lib/retained.svelte"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useRunPipeline } from "@/queries/pipelines"
  import Banner from "@/ui/Banner.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Num from "@/ui/Num.svelte"
  import Row from "@/ui/Row.svelte"
  import { toInt } from "./model"
  /** Queues a run now, asking how many stories to make. */
  let { pipeline, onclose }: { pipeline: Pipeline | null; onclose: () => void } = $props()
  const w = useWorkspace()
  const t = m.pipelines
  const run = untrack(() => useRunPipeline(w.id))
  const shown = useRetained(() => pipeline)
  let count = $state("1")
  let touched = $state(false)
  $effect(() => {
    if (!pipeline) return
    count = String(pipeline.definition.schedule?.batch ?? 1)
    touched = false
    untrack(() => run.reset())
  })
  const n = $derived(toInt(count))
  const valid = $derived(n !== undefined && n >= 1 && n <= 20)
  async function submit(e: Event) {
    e.preventDefault()
    touched = true
    if (!valid || !pipeline || run.isPending) return
    try {
      await run.mutateAsync({ pipelineId: pipeline.id, count: n! })
    } catch {
      return // shown in the dialog
    }
    toast.success(t.runQueued, { action: { label: t.viewJobs, onClick: () => void go(w.href("jobs")) } })
    onclose()
  }
</script>

<Dialog open={!!pipeline} {onclose} size="sm" title={t.runTitle} description={t.runDescription(shown.current?.definition.name ?? "")}>
  <form id="run" novalidate onsubmit={submit} class="grid gap-4">
    <Row label={t.runCount} hint={t.runCountHint} error={touched && !valid ? t.runCountInvalid : undefined}>{#snippet children(a)}<Num {...a} min={1} max={20} value={count} onchange={(v) => (count = v)} onblur={() => (touched = true)} />{/snippet}</Row>
    {#if run.error}<Banner title={errorMessage(run.error)} />{/if}
  </form>
  {#snippet footer()}<button class="btn btn-bare" onclick={onclose}>{m.common.cancel}</button><button class="btn btn-ink" form="run" disabled={run.isPending}>{t.runNow}</button>{/snippet}
</Dialog>
