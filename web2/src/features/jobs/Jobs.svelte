<script lang="ts">
  import { untrack } from "svelte"
  import { slide } from "svelte/transition"
  import Right from "@lucide/svelte/icons/chevron-right"
  import Checks from "@lucide/svelte/icons/list-checks"
  import X from "@lucide/svelte/icons/x"
  import type { Document, Job, JobStatus, Pipeline, Story } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { ms } from "@/lib/motion"
  import { useInfiniteQuery, useQuery } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { route, setSearch } from "@/lib/router.svelte"
  import { formatDateTime, formatRelative, formatSpan } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { jobTone, phaseQueue, QUEUE_ORDER, queueFill, queueTone } from "@/lib/tones"
  import { allDocumentsQuery } from "@/queries/documents"
  import { jobsQuery, useCancelJob } from "@/queries/jobs"
  import { pipelinesQuery } from "@/queries/pipelines"
  import { storyWindowQuery } from "@/queries/stories"
  import Badge from "@/ui/Badge.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import More from "@/ui/More.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Paused from "./Paused.svelte"
  import { groupRequests, PHASES, ran, waited, type Bucket, type Request, type Step } from "./requests"
  import { JOB_STATUSES, parseQueueFilter, parseStatusFilter, QUEUE_KINDS, serializeStatusFilter, validateJobsSearch } from "./search"
  const w = useWorkspace()
  const t = m.jobs
  const r = m.jobs.request
  const search = $derived(validateJobsSearch(route.search))
  const status = $derived(parseStatusFilter(search.status))
  const queue = $derived(parseQueueFilter(search.queue))
  const jobs = useInfiniteQuery(() => ({ ...jobsQuery(w.id, { status, kind: queue ? QUEUE_KINDS[queue] : [] }), refetchInterval: 5000 }))
  const stories = useQuery(() => storyWindowQuery(w.id, []))
  const pipelines = useQuery(() => pipelinesQuery(w.id))
  const documents = useQuery(() => allDocumentsQuery(w.id))
  const storyOf = $derived(new Map<string, Story>((stories.data?.stories ?? []).map((s) => [s.id, s])))
  const pipelineOf = $derived(new Map<string, Pipeline>((pipelines.data ?? []).map((p) => [p.id, p])))
  const documentOf = $derived(new Map<string, Document>((documents.data ?? []).map((d) => [d.id, d])))
  let at = $state(Date.now())
  $effect(() => { const timer = setInterval(() => (at = Date.now()), 5000); return () => clearInterval(timer) })
  const requests = $derived(groupRequests(jobs.data ?? [], at))
  // Active requests start open; what the reader opens or closes stays that way.
  let folds = $state<Record<string, boolean>>({})
  const isOpen = (q: Request) => folds[q.id] ?? q.active
  const anyOpen = $derived(requests.some(isOpen))
  const pickStatus = (s?: JobStatus) => setSearch({ status: serializeStatusFilter(s ? (status.includes(s) ? status.filter((x) => x !== s) : [...status, s]) : []) })

  const cancel = untrack(() => useCancelJob(w.id))
  let cancelling = $state.raw<Job | null>(null)
  const target = useRetained(() => cancelling)
  async function stop() {
    try {
      await cancel.mutateAsync(target.current!.id)
      toast.success(t.cancelled)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
  const BUCKETS: Bucket[] = [...PHASES, "queued", "idle"]
  const fill = (b: Bucket) => (b === "queued" ? "waiting" : b === "idle" ? "bg-fill" : queueTone[phaseQueue[b]])
  const parts = (q: Request) => BUCKETS.flatMap((b) => { const n = q.spent.get(b) ?? 0; return n > 0 ? [{ b, n }] : [] })
  const share = (n: number, q: Request) => `${(n / Math.max(1, q.end - q.start)) * 100}%`

  function describe(q: Request) {
    const ids = [...new Set(q.steps.flatMap((s) => s.job.subject.storyId ?? []))]
    const story = ids.map((id) => storyOf.get(id)).find(Boolean)
    const root = q.root ?? q.steps[0]!.job
    const pipeline = pipelineOf.get(root.subject.pipelineId ?? story?.pipelineId ?? "")?.definition.name
    const document = documentOf.get(q.steps.find((s) => s.job.subject.documentId)?.job.subject.documentId ?? "")?.title
    const phase = t.phase[q.steps[0]!.phase]!
    const o = r.origin
    const origin = root.kind === "story.adhoc" || story?.origin === "adhoc" ? o.adhoc : pipeline ? o.run(pipeline) : root.kind === "pipeline.run" ? o.pipeline : document ? o.document(document) : phase
    return { title: story?.title ?? document ?? pipeline ?? phase, origin, story, more: Math.max(0, ids.length - 1) }
  }
  function stepName(s: Step) {
    const d = storyOf.get(s.job.subject.storyId ?? "")?.deliverables.find((x) => x.id === s.job.subject.deliverableId)
    return d ? `${t.phase[s.phase]} · ${m.values.kind[d.kind] ?? d.kind} ${d.language.toUpperCase()}` : t.phase[s.phase]!
  }
</script>

<div class="page">
  <Head title={t.title} description={t.description} />
  <Paused />
  <div class="mb-5 flex flex-wrap items-center gap-x-4 gap-y-3">
    <div class="flex flex-wrap gap-1.5" role="group" aria-label={t.columns.status}>
      <button class={["btn btn-sm", status.length ? "btn-quiet" : "bg-blue-soft text-blue-ink"]} aria-pressed={!status.length} onclick={() => pickStatus()}>{t.all}</button>
      {#each JOB_STATUSES as s (s)}<button class={["btn btn-sm", status.includes(s) ? "bg-blue-soft text-blue-ink" : "btn-quiet"]} aria-pressed={status.includes(s)} onclick={() => pickStatus(s)}>{t.status[s]}</button>{/each}
    </div>
    <Pick small class="w-44!" label={t.columns.queue} value={queue ?? "all"} options={[{ value: "all", text: `${t.columns.queue}: ${t.all}` }, ...QUEUE_ORDER.map((q) => ({ value: q, text: m.system.queues[q]! }))]} onpick={(q) => setSearch({ queue: parseQueueFilter(q) })}>
      {#snippet item(o)}<span class="flex items-center gap-2">{#if o.value !== "all"}<span class={["size-2 rounded-full", queueFill(o.value)]}></span>{/if}{o.text}</span>{/snippet}
    </Pick>
    {#if requests.length}<button class="btn btn-bare btn-sm ml-auto text-muted" onclick={() => { const open = !anyOpen; folds = Object.fromEntries(requests.map((q) => [q.id, open])) }}>{anyOpen ? r.collapseAll : r.expandAll}</button>{/if}
  </div>
  {#if jobs.isPending}<Skel rows={6} />
  {:else if jobs.isLoadingError}<Failed error={jobs.error} retry={() => jobs.refetch()} />
  {:else if !requests.length}<Empty icon={Checks} title={t.emptyTitle} body={status.length || queue ? t.emptyFiltered : t.emptyBody} />
  {:else}
    <div class="panel divide-y divide-line px-5">
      {#each requests as q (q.id)}
        {const d = $derived(describe(q))}
        {const open = $derived(isOpen(q))}
        {const started = $derived(new Date(q.start).toISOString())}
        <section>
          <div class="relative grid grid-cols-1 items-center gap-x-5 gap-y-2 py-4 md:grid-cols-[auto_minmax(0,1fr)_7rem_14rem]">
            <button class="grid size-6 place-items-center text-muted after:absolute after:inset-0 max-md:hidden" aria-expanded={open} aria-label={open ? r.collapse(d.title) : r.expand(d.title)} onclick={() => (folds[q.id] = !open)}><Right class={["transition-transform", open && "rotate-90"]} /></button>
            <div class="min-w-0"><p class="truncate font-medium">{#if d.story}<a class="relative hover:underline" href={w.href(`stories/${d.story.id}`)}>{d.title}</a>{:else}{d.title}{/if}{#if d.more}<span class="font-normal text-muted"> {r.more(d.more)}</span>{/if}</p><p class="truncate text-sm text-muted">{d.origin} · {r.steps(q.steps.length)} · <span title={formatDateTime(started, w.ws.timezone)}>{formatRelative(started, at)}</span></p></div>
            <div><Badge text={t.status[q.status]} tone={jobTone(q.status)} busy={q.status === "running"} /></div>
            <div>
              <div class="flex h-2 overflow-hidden rounded-full bg-fill" role="img" aria-label={parts(q).map((p) => `${t.phase[p.b]} ${formatSpan(p.n)}`).join(", ")}>{#each parts(q) as p (p.b)}<span class={fill(p.b)} style="width:{share(p.n, q)}" title="{t.phase[p.b]}: {formatSpan(p.n)}"></span>{/each}</div>
              <p class="num mt-1.5 text-xs text-muted">{formatSpan(q.end - q.start)} · {r.busy(formatSpan(q.busy))}</p>
            </div>
            <button class="btn btn-quiet btn-sm max-w-full min-w-0 justify-self-start md:hidden" aria-expanded={open} onclick={() => (folds[q.id] = !open)}><span class="truncate">{open ? r.collapse(d.title) : r.expand(d.title)}</span></button>
          </div>
          {#if open}
            <div class="grid grid-cols-1 gap-x-10 gap-y-6 pb-6 md:pl-11 xl:grid-cols-[17rem_minmax(0,1fr)]" transition:slide={{ duration: ms(260) }}>
              <figure>
                <figcaption class="mb-2.5 text-sm text-muted">{r.whereTimeWent}</figcaption>
                <ul class="grid gap-2 text-sm">{#each parts(q).toSorted((a, b) => b.n - a.n) as p (p.b)}<li><p class="flex justify-between gap-3"><span>{t.phase[p.b]}</span><span class="num text-muted">{formatSpan(p.n)} · {Math.round((p.n / Math.max(1, q.end - q.start)) * 100)}%</span></p><span class={["mt-1 block h-1.5 min-w-0.5 rounded-full", fill(p.b)]} style="width:{share(p.n, q)}"></span></li>{/each}</ul>
              </figure>
              <div class="scroll min-w-0">
                <table class="table text-sm [&_tr:last-child_td]:border-b-0">
                  <thead><tr><th>{r.step}</th><th>{t.columns.queue}</th><th>{t.columns.status}</th><th class="n">{t.columns.attempt}</th><th class="n">{r.waited}</th><th class="n">{r.ran}</th><th class="w-1/5 min-w-32">{r.timeline}</th><th><span class="sr-only">{m.common.actions}</span></th></tr></thead>
                  <tbody>
                    {#each q.steps as s (s.job.id)}
                      {const wait = $derived(waited(s))}
                      {const run = $derived(ran(s))}
                      {const began = $derived(s.began ?? (run !== undefined ? s.created : undefined))}
                      <tr>
                        <td class="max-w-72 min-w-40"><p title="{s.job.kind} · {s.job.id}">{stepName(s)}</p>{#if s.job.lastError}<details class="text-red"><summary class="cursor-pointer truncate">{s.job.lastError}</summary><p class="font-mono text-xs break-words whitespace-pre-wrap">{s.job.lastError}</p></details>{/if}</td>
                        <td class="whitespace-nowrap"><span class={["mr-1.5 inline-block size-2 rounded-full", queueFill(s.job.queue)]}></span>{m.system.queues[s.job.queue] ?? s.job.queue}</td>
                        <td><Badge text={t.status[s.job.status]} tone={jobTone(s.job.status)} /></td>
                        <td class="n">{s.job.attempt}/{s.job.maxAttempts}</td>
                        <td class="n whitespace-nowrap" title={wait === undefined ? r.unknown : undefined}>{wait === undefined ? m.common.none : formatSpan(wait)}</td>
                        <td class="n whitespace-nowrap" title={run === undefined ? r.unknown : undefined}>{run === undefined ? m.common.none : formatSpan(run)}</td>
                        <td><div class="relative h-2.5 rounded-full bg-fill" title="{formatDateTime(s.job.createdAt, w.ws.timezone)}{s.job.finishedAt ? ` → ${formatDateTime(s.job.finishedAt, w.ws.timezone)}` : ''}">{#if wait}<span class="waiting absolute inset-y-0 rounded-full" style="left:{share(s.created - q.start, q)};width:{share(wait, q)}" title={r.waitedFor(formatSpan(wait))}></span>{/if}{#if began !== undefined && run !== undefined}<span class={["absolute inset-y-0 min-w-0.75 rounded-full", s.job.status === "failed" ? "bg-red" : queueFill(s.job.queue)]} style="left:{share(began - q.start, q)};width:{share(run, q)}" title={r.ranFor(formatSpan(run))}></span>{/if}</div></td>
                        <td class="w-10 text-right">{#if w.canEdit && s.active}<button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.cancel}: {stepName(s)}" title={t.cancel} onclick={() => (cancelling = s.job)}><X /></button>{/if}</td>
                      </tr>
                    {/each}
                  </tbody>
                </table>
              </div>
            </div>
          {/if}
        </section>
      {/each}
    </div>
    <More query={jobs} />
  {/if}
</div>
<Confirm open={!!cancelling} title={t.cancelTitle} body={t.cancelBody(target.current?.kind ?? "")} action={t.cancelConfirm} cancel={t.keep} run={stop} onclose={() => (cancelling = null)} />

<style>
  .waiting {
    background: repeating-linear-gradient(135deg, var(--c-muted) 0 1.5px, transparent 1.5px 4px);
  }
</style>
