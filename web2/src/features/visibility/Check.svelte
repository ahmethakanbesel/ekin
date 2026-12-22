<script lang="ts">
  import { untrack } from "svelte"
  import type { VisibilityOverview } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { toast } from "@/lib/toast.svelte"
  import { runActive, useStartRun } from "@/queries/visibility"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  /** Starts a check. It costs calls, so it says how many first. */
  let { overview: o }: { overview: VisibilityOverview } = $props()
  const w = useWorkspace()
  const t = m.visibility
  const start = untrack(() => useStartRun(w.id))
  const e = $derived(o.estimate)
  const left = $derived(Math.max(e.cap - e.used, 0))
  let open = $state(false)
  async function run() {
    try {
      await start.mutateAsync()
      toast.success(t.started)
    } catch {
      return false // shown in the dialog
    }
  }
</script>

<button class="btn btn-ink" disabled={runActive(o) || !o.ready || e.calls === 0} onclick={() => (open = true)}>{t.run}</button>
<Confirm bind:open danger={false} title={t.confirmTitle(e.calls)} body={t.confirmBody(e.prompts, e.models, e.used, e.cap)} action={t.runCalls(e.calls)} disabled={e.calls > left} {run} onclose={() => start.reset()}>
  {#if e.calls > left}<Banner title={t.overCap(left)} />{/if}
  {#if start.error}<Banner title={errorMessage(start.error)} />{/if}
</Confirm>
