<script lang="ts">
  import { untrack } from "svelte"
  import Users from "@lucide/svelte/icons/users"
  import Sync from "@lucide/svelte/icons/refresh-cw"
  import Trash from "@lucide/svelte/icons/trash-2"
  import type { Competitor, CompetitorChange } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { useInfiniteQuery, useQuery } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { formatAgo, formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useImportOpportunities } from "@/queries/seo"
  import { competitorChangesQuery, competitorsQuery, useAddCompetitor, useCheckCompetitor, useRemoveCompetitor } from "@/queries/site"
  import Badge from "@/ui/Badge.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import More from "@/ui/More.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { keywordOf } from "./keyword"
  import RequestChange from "./RequestChange.svelte"
  import { shortURL } from "./rules"
  /** Other sites watched for pages that appear and go. */
  const w = useWorkspace()
  const t = m.site.competitors
  type Kind = "added" | "removed" | "all"
  let kind = $state<Kind>("added")
  const query = useQuery(() => competitorsQuery(w.id))
  const all = $derived(query.data?.competitors ?? [])
  const changes = useInfiniteQuery(() => ({ ...competitorChangesQuery(w.id, kind), enabled: all.length > 0 }))
  const [add, check, remove, keywords] = untrack(() => [useAddCompetitor(w.id), useCheckCompetitor(w.id), useRemoveCompetitor(w.id), useImportOpportunities(w.id)] as const)
  let url = $state("")
  let name = $state("")
  let removing = $state.raw<Competitor | null>(null)
  const target = useRetained(() => removing)
  let answering = $state(false)
  let answer = $state("")
  async function attempt(run: () => Promise<unknown>, done: string) {
    try {
      await run()
      toast.success(done)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
  async function submit(e: Event) {
    e.preventDefault()
    if ((await attempt(() => add.mutateAsync({ url: url.trim(), name: name.trim() || undefined }), t.added)) !== false) url = name = ""
  }
  async function keep(ch: CompetitorChange, who: string, keyword: string) {
    try {
      const added = await keywords.mutateAsync([{ keyword, note: t.keywordNote(who, ch.url) }])
      toast.success(added ? t.keywordAdded(keyword) : t.keywordKnown(keyword))
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

{#if query.isPending}<Skel rows={3} />
{:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
{:else}
  <h2 class="text-[1.0625rem]">{t.title}</h2>
  <p class="mt-0.5 mb-4 max-w-[46rem] text-sm text-muted">{t.hint}</p>
  {#if all.length}
    <ul class="panel divide-y divide-line px-5">
      {#each all as c (c.id)}
        <li class="flex flex-wrap items-center gap-x-4 gap-y-2 py-3.5">
          <div class="min-w-0 flex-1 basis-64"><p class="font-medium">{c.name}</p><p class="truncate text-sm text-muted"><a class="hover:underline" href={c.url} target="_blank" rel="noopener noreferrer">{c.url}</a> · {#if c.lastCheckAt}<span title={formatDateTime(c.lastCheckAt, w.ws.timezone)}>{t.checked(c.pages, formatAgo(c.lastCheckAt, now()))}</span>{:else}{t.firstCheck}{/if}</p>{#if c.lastError}<p class="text-sm break-words text-red">{c.lastError}</p>{/if}</div>
          {#if w.canEdit}<button class="btn btn-quiet btn-sm" disabled={check.isPending} onclick={() => attempt(() => check.mutateAsync(c.id), t.checking)}><Sync />{t.checkNow}</button>{/if}
          {#if w.canManage}<button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.remove}: {c.name}" title={t.remove} onclick={() => (removing = c)}><Trash /></button>{/if}
        </li>
      {/each}
    </ul>
  {:else}<Empty icon={Users} title={t.emptyTitle} body={w.canManage ? t.emptyBody : t.emptyViewer} />{/if}
  {#if w.canManage && all.length < 10}
    <form onsubmit={submit} class="mt-4 flex flex-wrap gap-2"><input class="input max-w-64 flex-1 basis-48" aria-label={t.url} placeholder="competitor.com" bind:value={url} /><input class="input max-w-52 flex-1 basis-40" aria-label={t.name} placeholder={t.name} bind:value={name} /><button class="btn btn-quiet" disabled={!url.trim() || add.isPending}>{t.add}</button></form>
  {/if}
  {#if all.length}
    <div class="mt-11 mb-4 flex flex-wrap items-end justify-between gap-3"><div><h2 class="text-[1.0625rem]">{t.changes}</h2><p class="mt-0.5 text-sm text-muted">{t.changesHint}</p></div><Segmented name={t.changes} value={kind} items={(["added", "removed", "all"] as const).map((k) => ({ id: k, text: t.kinds[k] }))} onpick={(k) => (kind = k as Kind)} /></div>
    {#if changes.isPending}<Skel rows={3} />
    {:else if changes.isLoadingError}<Failed error={changes.error} retry={() => changes.refetch()} />
    {:else if !changes.data?.length}<p class="text-muted">{t.noChanges}</p>
    {:else}
      <ul class="panel divide-y divide-line px-5">
        {#each changes.data as ch (ch.id)}
          {const c = $derived(all.find((x) => x.id === ch.competitorId))}
          {const who = $derived(c?.name ?? t.unknown)}
          {const keyword = $derived(keywordOf(ch, c))}
          <li class="flex flex-wrap items-center gap-x-4 gap-y-2 py-3.5">
            <div class="min-w-0 flex-1 basis-72"><p class="mb-0.5 flex items-center gap-2 text-sm text-muted"><Badge text={t.kind[ch.kind]} tone={ch.kind === "added" ? "info" : "muted"} />{who}<span title={formatDateTime(ch.at, w.ws.timezone)}>{formatAgo(ch.at, now())}</span></p>{#if ch.title}<p class="font-medium">{ch.title}</p>{/if}<a class="block truncate text-sm text-muted hover:underline" href={ch.url} target="_blank" rel="noopener noreferrer" title={ch.url}>{shortURL(ch.url, c?.url)}</a></div>
            {#if w.canEdit && ch.kind === "added"}<div class="flex gap-1.5"><button class="btn btn-quiet btn-sm" disabled={!keyword || keywords.isPending} title={t.keywordHint(keyword)} onclick={() => keep(ch, who, keyword)}>{t.addKeyword}</button><button class="btn btn-quiet btn-sm" onclick={() => { answer = t.answerInstructions(who, ch.title || ch.url, ch.url); answering = true }}>{t.answer}</button></div>{/if}
          </li>
        {/each}
      </ul>
      <More query={changes} />
    {/if}
  {/if}
{/if}
<RequestChange bind:open={answering} initial={answer} />
<Confirm open={!!removing} title="{t.remove}: {target.current?.name ?? ''}" action={t.remove} run={() => attempt(() => remove.mutateAsync(target.current!.id), t.removed)} onclose={() => (removing = null)} />
