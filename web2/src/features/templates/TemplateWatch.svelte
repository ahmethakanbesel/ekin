<script lang="ts">
  import { untrack } from "svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { createQueries, useQuery, useQueryClient } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { keys } from "@/queries/keys"
  import { jobQuery, templatesQuery } from "@/queries/templates"
  import { draftsOf, POLL_MS, unwatch } from "./drafts.svelte"
  /** Waits for templates the agent is drafting, wherever in the workspace the user goes meanwhile. */
  const w = useWorkspace()
  const qc = useQueryClient()
  const t = m.templates.generate
  const pending = $derived(draftsOf(w.id))
  const list = useQuery(() => ({ ...templatesQuery(w.id), enabled: pending.length > 0, refetchInterval: pending.length ? POLL_MS : false, refetchIntervalInBackground: true }))
  const jobs = createQueries(() => ({ queries: pending.map((d) => ({ ...jobQuery(w.id, d.jobId), refetchInterval: POLL_MS, refetchIntervalInBackground: true })) }))
  $effect(() => {
    const generated = (list.data ?? []).filter((x) => x.source === "generated")
    const claimed = new Set<string>()
    for (const d of pending) {
      const fresh = generated.find((x) => !d.known.includes(x.id) && !claimed.has(x.id))
      if (!fresh) continue
      claimed.add(fresh.id)
      untrack(() => {
        unwatch(w.id, d.jobId)
        toast.success(t.arrived(fresh.name), { description: t.arrivedBody, duration: 15_000, action: { label: t.open, onClick: () => void go(w.href(`templates/${fresh.id}`)) } })
      })
    }
  })
  $effect(() => {
    pending.forEach((d, i) => {
      const job = jobs[i]?.data
      if (!job || job.id !== d.jobId) return
      if (job.status === "succeeded") void qc.invalidateQueries({ queryKey: keys.templates(w.id), exact: true })
      else if (job.status === "failed" || job.status === "cancelled")
        untrack(() => {
          unwatch(w.id, d.jobId)
          toast.error(t.failed, { description: job.lastError || undefined })
        })
    })
  })
  $effect(() => {
    if (!pending.length) return
    const timer = setTimeout(() => {
      for (const d of pending) {
        if (d.until > Date.now()) continue
        unwatch(w.id, d.jobId)
        toast(t.timedOut, { description: t.timedOutBody, action: { label: t.viewJobs, onClick: () => void go(w.href("jobs")) } })
      }
    }, Math.max(0, Math.min(...pending.map((d) => d.until)) - Date.now()))
    return () => clearTimeout(timer)
  })
</script>
