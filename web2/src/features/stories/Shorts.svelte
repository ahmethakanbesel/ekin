<script lang="ts">
  import { untrack } from "svelte"
  import { SvelteSet } from "svelte/reactivity"
  import Left from "@lucide/svelte/icons/chevron-left"
  import Right from "@lucide/svelte/icons/chevron-right"
  import Spark from "@lucide/svelte/icons/sparkles"
  import type { Deliverable, Moment, Story } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery, useQueryClient } from "@/lib/query"
  import { toast } from "@/lib/toast.svelte"
  import { jobQuery } from "@/queries/templates"
  import { keys } from "@/queries/keys"
  import { momentsQuery, useAddMoment, useAdjustMoment, useDiscardMoment, useMakeShorts, useScanMoments } from "@/queries/stories"
  import Badge from "@/ui/Badge.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { sentence } from "./artifacts"
  import { formatTimestamp } from "./model"
  /** The moments of a live long video that could stand alone as shorts: the agent's suggestions and a person's own. */
  let { workspaceId, story, deliverable: d, canEdit, onseek, onpick }: { workspaceId: string; story: Story; deliverable: Deliverable; canEdit: boolean; onseek?: (t: number) => void; onpick: (id: string) => void } = $props()
  const t = m.shorts
  const qc = useQueryClient()
  const ids = untrack(() => [workspaceId, story.id, d.id] as const)
  const made = $derived(story.deliverables.filter((x) => x.sourceId === d.id && x.clip).length)
  const moments = useQuery(() => momentsQuery(...ids, made))
  const make = useMakeShorts(...ids)
  const scan = useScanMoments(...ids)
  const adjust = useAdjustMoment(...ids)
  const discard = useDiscardMoment(...ids)
  const add = useAddMoment(...ids)
  const fail = (title: string) => ({ onError: (err: unknown) => void toast.error(title, { description: errorMessage(err) }) })
  const range = (c: { startSeconds: number; endSeconds: number }) => `${formatTimestamp(c.startSeconds)}–${formatTimestamp(c.endSeconds)}`

  let jobId = $state<string>()
  const ended = (s: string | undefined) => s === "succeeded" || s === "failed" || s === "cancelled"
  const job = useQuery(() => ({ ...jobQuery(workspaceId, jobId ?? ""), enabled: !!jobId, refetchInterval: (q: { state: { data?: { status?: string } } }) => (ended(q.state.data?.status) ? false : 2000) }))
  const finding = $derived(scan.isPending || (!!jobId && !ended(job.data?.status)))
  $effect(() => {
    const status = job.data?.status
    if (status === "succeeded") void qc.invalidateQueries({ queryKey: keys.moments(...ids) })
    else if (status === "failed" || status === "cancelled") untrack(() => toast.error(t.findFailed, { description: job.data?.lastError || undefined }))
  })

  const chosen = new SvelteSet<string>()
  const data = $derived(moments.data)
  const sentences = $derived(data?.sentences ?? [])
  const room = $derived(data ? Math.max(0, data.limits.maxPerVideo - data.shorts) : 0)
  const open = $derived(data?.moments.filter((x) => x.status === "suggested") ?? [])
  const picked = $derived(open.filter((x) => chosen.has(x.id)))
  const makeAll = () => make.mutate(picked.map((x) => x.id), { onSuccess: () => { toast.success(t.made(picked.length)); chosen.clear() }, ...fail(t.makeFailed) })

  /** The sentence a time starts or ends, by the closest boundary. */
  const nearest = (s: number, edge: "startSeconds" | "endSeconds") => sentences.reduce((best, x, i) => (Math.abs(x[edge] - s) < Math.abs(sentences[best]![edge] - s) ? i : best), 0)
  function move(x: Moment, from: number, to: number) {
    if (from < 0 || to >= sentences.length || from > to) return
    adjust.mutate({ momentId: x.id, body: { startSeconds: sentences[from]!.startSeconds, endSeconds: sentences[to]!.endSeconds } }, fail(t.adjustFailed))
  }

  let span = $state<{ from: number; to: number }>()
  let hook = $state("")
  const seconds = $derived(span ? sentences[span.to]!.endSeconds - sentences[span.from]!.startSeconds : 0)
  const problem = $derived(!span || !data ? undefined : seconds < data.limits.clipMinSeconds ? t.tooShort(data.limits.clipMinSeconds) : seconds > data.limits.clipMaxSeconds ? t.tooLong(data.limits.clipMaxSeconds) : undefined)
  function mark(i: number) {
    onseek?.(sentences[i]!.startSeconds)
    span = !span || span.from !== span.to || i < span.from ? { from: i, to: i } : { from: span.from, to: i }
  }
  function addOwn() {
    if (!span || problem) return
    add.mutate({ startSeconds: sentences[span.from]!.startSeconds, endSeconds: sentences[span.to]!.endSeconds, hook: hook.trim() || undefined }, { onSuccess: () => { span = undefined; hook = "" }, ...fail(t.addFailed) })
  }
</script>

{#snippet nudge(label: string, off: boolean, run: () => void, back: boolean)}<button class="btn btn-bare btn-icon btn-sm" aria-label={label} disabled={off || adjust.isPending} onclick={run}>{#if back}<Left />{:else}<Right />{/if}</button>{/snippet}

{#if moments.isPending}<Skel rows={2} />
{:else if moments.isError}<Failed error={moments.error} retry={() => moments.refetch()} />
{:else if data?.blocked}<p class="text-sm text-muted">{sentence(data.blocked)}</p>
{:else if data}
  <div class="grid gap-4 text-sm">
    <p class="text-muted">{t.summary(data.shorts, data.limits.maxPerVideo, data.limits.clipMinSeconds, data.limits.clipMaxSeconds)}</p>
    {#if canEdit}<div class="flex flex-wrap items-center gap-x-3 gap-y-1.5"><button class="btn btn-quiet btn-sm" disabled={finding} onclick={() => scan.mutate(undefined, { onSuccess: (j) => (jobId = j.id), ...fail(t.findFailed) })}>{#if finding}<span class="spinner"></span>{:else}<Spark />{/if}{finding ? t.finding : t.find}</button><span class="text-xs text-muted">{t.findHint}</span></div>{/if}
    {#if !data.moments.length}<p class="text-muted">{canEdit ? t.emptyEditor : t.empty}</p>
    {:else}
      <ul class="rows" aria-label={t.listLabel}>
        {#each data.moments as x (x.id)}
          {const mine = $derived(canEdit && x.status === "suggested")}
          {const first = $derived(nearest(x.clip.startSeconds, "startSeconds"))}
          {const last = $derived(nearest(x.clip.endSeconds, "endSeconds"))}
          <li class={["py-3", x.status === "discarded" && "opacity-60"]}>
            <div class="flex items-center gap-2">{#if mine}<input type="checkbox" class="size-4 accent-blue" checked={chosen.has(x.id)} aria-label={t.choose(range(x.clip))} onchange={(e) => (e.currentTarget.checked ? chosen.add(x.id) : chosen.delete(x.id))} />{/if}<button class="link num" disabled={!onseek} aria-label={t.play(range(x.clip))} onclick={() => onseek?.(x.clip.startSeconds)}>{range(x.clip)}</button><span class="num text-muted">{t.seconds(Math.round(x.clip.endSeconds - x.clip.startSeconds))}</span><span class="ml-auto">{#if x.status === "made"}<Badge text={t.status.made} tone="success" />{:else if x.status === "discarded"}<Badge text={t.status.discarded} tone="muted" />{:else}<Badge text={x.origin === "manual" ? t.yours : t.score(x.score)} />{/if}</span></div>
            {#if x.hook}<p class="mt-1 font-medium">{x.hook}</p>{/if}{#if x.reason}<p class="text-muted">{x.reason}</p>{/if}
            {#if x.status === "made" && x.shortId}<button class="link mt-1" onclick={() => onpick(x.shortId!)}>{t.openShort}</button>{/if}
            {#if mine}<div class="mt-1 flex flex-wrap items-center gap-x-3 text-xs text-muted"><span class="flex items-center">{t.start}{@render nudge(t.startEarlier, first === 0, () => move(x, first - 1, last), true)}{@render nudge(t.startLater, first >= last, () => move(x, first + 1, last), false)}</span><span class="flex items-center">{t.end}{@render nudge(t.endEarlier, last <= first, () => move(x, first, last - 1), true)}{@render nudge(t.endLater, last >= sentences.length - 1, () => move(x, first, last + 1), false)}</span><button class="btn btn-bare btn-sm ml-auto" disabled={discard.isPending} onclick={() => discard.mutate(x.id, fail(t.discardFailed))}>{t.discard}</button></div>{/if}
          </li>
        {/each}
      </ul>
    {/if}
    {#if canEdit && open.length}<div class="flex flex-wrap items-center gap-3"><button class={["btn btn-sm", picked.length ? "btn-ink" : "btn-quiet"]} disabled={!picked.length || picked.length > room || make.isPending} onclick={makeAll}>{#if make.isPending}<span class="spinner"></span>{/if}{t.make(picked.length)}</button><span class={["text-xs", picked.length > room ? "text-red" : "text-muted"]}>{picked.length > room ? t.overRoom(room) : t.room(room)}</span></div>{/if}
    {#if canEdit && room}
      <details class="rounded-xl border border-line"><summary class="cursor-pointer px-3 py-2 font-medium">{t.pickTitle}</summary>
        <div class="grid gap-3 px-3 pb-3"><p class="text-muted">{t.pickHint}</p>
          <ol class="scroll max-h-72 rounded-lg bg-fill p-1" aria-label={t.sentencesLabel}>{#each sentences as s, i (i)}<li><button class="flex w-full gap-3 rounded-md px-2 py-1 text-left aria-pressed:bg-blue-soft aria-pressed:text-blue-ink" aria-pressed={!!span && i >= span.from && i <= span.to} onclick={() => mark(i)}><span class="num w-9 shrink-0 text-muted">{formatTimestamp(s.startSeconds)}</span><span lang={d.language}>{s.text}</span></button></li>{/each}</ol>
          {#if span}<p class={problem ? "text-red" : "text-muted"}><span class="num">{formatTimestamp(sentences[span.from]!.startSeconds)}–{formatTimestamp(sentences[span.to]!.endSeconds)}</span> · {problem ?? t.seconds(Math.round(seconds))}</p>{/if}
          <div class="flex gap-2"><input class="input" maxlength="120" bind:value={hook} placeholder={t.hookPlaceholder} aria-label={t.hookLabel} /><button class="btn btn-quiet" disabled={!span || !!problem || add.isPending} onclick={addOwn}>{t.add}</button></div></div>
      </details>
    {/if}
  </div>
{/if}
