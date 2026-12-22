<script lang="ts">
  import { untrack } from "svelte"
  import { flip } from "svelte/animate"
  import { fly } from "svelte/transition"
  import { SvelteSet } from "svelte/reactivity"
  import Plus from "@lucide/svelte/icons/plus"
  import Play from "@lucide/svelte/icons/play"
  import Inbox from "@lucide/svelte/icons/inbox"
  import Find from "@lucide/svelte/icons/search"
  import Check from "@lucide/svelte/icons/check"
  import X from "@lucide/svelte/icons/x"
  import type { Story } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { ms } from "@/lib/motion"
  import { useInfiniteQuery, useQuery, useQueryClient } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { jobsQuery } from "@/queries/jobs"
  import { keys } from "@/queries/keys"
  import { pipelinesQuery } from "@/queries/pipelines"
  import { storiesQuery, storyWindowQuery, windowCount } from "@/queries/stories"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import More from "@/ui/More.svelte"
  import Note from "@/ui/Note.svelte"
  import Search from "@/ui/Search.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import { decidable, rejectAll, reviewTargets, startBatchApproval } from "./approvals"
  import { STORY_TABS, TAB_STATUSES, type StoryTab } from "./model"
  import Poster from "./Poster.svelte"
  import { validateStoriesSearch } from "./search"
  const w = useWorkspace()
  const qc = useQueryClient()
  const search = $derived(validateStoriesSearch(route.search))
  const tab = $derived(search.tab ?? "review")
  const q = $derived(search.q ?? "")
  const list = useInfiniteQuery(() => storiesQuery(w.id, { status: TAB_STATUSES[tab], q }))
  const review = useQuery(() => storyWindowQuery(w.id, TAB_STATUSES.review))
  const recent = useQuery(() => storyWindowQuery(w.id, TAB_STATUSES.all))
  const pipelines = useQuery(() => pipelinesQuery(w.id))
  const names = $derived(new Map((pipelines.data ?? []).map((p) => [p.id, p.definition.name])))
  const count = (t: StoryTab) => (t === "review" && review.data ? windowCount(review.data) : recent.data && windowCount(recent.data, TAB_STATUSES[t].length ? recent.data.stories.filter((s) => TAB_STATUSES[t].includes(s.status)).length : recent.data.stories.length))
  const first = $derived(review.data?.stories[0])

  // Requests and runs being planned have no story yet; when one ends its stories exist.
  const jobs = useInfiniteQuery(() => ({ ...jobsQuery(w.id, { status: ["queued", "running"], kind: ["story.adhoc", "pipeline.run"] }), refetchInterval: (query: { state: { data?: { pages: { jobs: unknown[] }[] } } }) => (query.state.data?.pages.some((p) => p.jobs.length) ? 5000 : false) }))
  const planning = $derived((jobs.data ?? []).filter((j) => ["story.adhoc", "pipeline.run"].includes(j.kind) && ["queued", "running"].includes(j.status)).length)
  let before = 0
  $effect(() => {
    if (planning < before) void qc.invalidateQueries({ queryKey: keys.storyLists(w.id) })
    before = planning
  })

  const picked = new SvelteSet<string>()
  let anchor: string | undefined
  $effect(() => {
    void tab
    void q
    untrack(() => picked.clear())
    anchor = undefined
  })
  const open = $derived(w.canEdit ? (list.data ?? []).filter(decidable) : [])
  const chosen = $derived(open.filter((s) => picked.has(s.id)))
  const targets = $derived(reviewTargets(chosen))
  function toggle(s: Story, range: boolean) {
    const on = !picked.has(s.id)
    const from = range && anchor ? open.findIndex((x) => x.id === anchor) : -1
    const to = open.findIndex((x) => x.id === s.id)
    for (const x of from >= 0 ? open.slice(Math.min(from, to), Math.max(from, to) + 1) : [s]) if (on) picked.add(x.id)
      else picked.delete(x.id)
    anchor = s.id
  }
  let rejecting = $state(false)
  function approve() {
    startBatchApproval({ qc, workspaceId: w.id, targets, onUndo: (back) => { for (const t of back) picked.add(t.story.id) } })
    picked.clear()
  }
  function key(e: KeyboardEvent) {
    if (e.key !== "Escape" || e.defaultPrevented || rejecting || (e.target as Element).closest?.("input, textarea, [role=dialog], [role=menu]")) return
    picked.clear()
  }
</script>

<svelte:head><title>{m.stories.title} · {w.ws.name}</title></svelte:head>
<svelte:window onkeydown={key} />
{#snippet make()}<a class={["btn", first ? "btn-quiet" : "btn-ink"]} href={w.href("stories/new")}><Plus />{m.stories.newRequest}</a>{/snippet}
{#snippet actions()}{#if w.canEdit}{@render make()}{#if first}<a class="btn btn-ink" href={w.href(`stories/${first.id}`)}><Play fill="currentColor" />{m.stories.startSitting}</a>{/if}{/if}{/snippet}

<div class="page">
  <Head title={m.stories.title} description={m.stories.description} {actions} />
  {#if !w.canEdit}<Note text={m.stories.readOnlyHint} />{/if}
  <div class="mb-6 flex flex-wrap items-center justify-between gap-3">
    <Segmented name={m.stories.title} value={tab} onpick={(t) => setSearch({ tab: t === "review" ? undefined : t })} items={STORY_TABS.map((t) => ({ id: t, text: m.stories.tabs[t], count: count(t) }))} />
    <Search value={q} onchange={(v) => setSearch({ q: v || undefined })} label={m.stories.search} placeholder={m.stories.searchPlaceholder} />
  </div>
  {#if planning && tab !== "done" && tab !== "failed"}<div class="mb-6"><Banner tone="work" title={m.stories.planning(planning)}>{m.stories.planningBody}</Banner></div>{/if}
  {#if list.isPending}<div class="posters" aria-busy="true" aria-label={m.common.loading}>{#each { length: 5 } as _, i (i)}<div><div class="skel aspect-[4/5]! h-auto! rounded-2xl!" style="animation-delay:{i * 90}ms"></div><div class="skel mt-3 h-5"></div></div>{/each}</div>
  {:else if list.isLoadingError}<Failed error={list.error} retry={() => list.refetch()} />
  {:else if !list.data?.length}
    {#if q}<Empty icon={Find} title={m.common.noMatch(q)} body={m.common.noMatchBody} />
    {:else}<Empty icon={Inbox} title={m.stories.empty[tab].title} body={m.stories.empty[tab].body}>{#if w.canEdit && (tab === "review" || tab === "all")}{@render make()}{/if}</Empty>{/if}
  {:else}
    <ul class={["posters transition-opacity", list.isPlaceholderData && "opacity-60"]} aria-label={m.stories.tabs[tab]}>{#each list.data as s (s.id)}<li animate:flip={{ duration: ms(380) }}><Poster story={s} pipeline={s.pipelineId ? names.get(s.pipelineId) : undefined} picked={picked.has(s.id)} ontoggle={w.canEdit && decidable(s) ? (r) => toggle(s, r) : undefined} /></li>{/each}</ul>
    <More query={list} />
  {/if}
</div>
{#if chosen.length}
  <div class="pointer-events-none sticky inset-x-0 bottom-5 z-20 -mt-20 flex justify-center px-4" transition:fly={{ y: 24, duration: ms(240) }}>
    <div class="float pointer-events-auto flex flex-wrap items-center gap-2 py-2 pr-2 pl-4" role="region" aria-label={m.stories.batch.label}>
      <p class="mr-2" aria-live="polite"><span class="font-medium">{m.stories.batch.selected(chosen.length)}</span> <span class="text-sm text-muted">· {m.stories.batch.drafts(targets.length)}</span></p>
      {#if chosen.length < open.length}<button class="btn btn-bare btn-sm" onclick={() => { for (const s of open) picked.add(s.id) }}>{m.stories.batch.selectAll(open.length)}</button>{/if}
      <button class="btn btn-quiet btn-sm" onclick={() => (rejecting = true)}>{m.stories.batch.reject}</button>
      <button class="btn btn-blue btn-sm" onclick={approve}><Check />{m.stories.batch.approve}</button>
      <button class="btn btn-bare btn-icon btn-sm" aria-label={m.stories.batch.clear} title={m.stories.batch.hint} onclick={() => picked.clear()}><X /></button>
    </div>
  </div>
{/if}
<Confirm bind:open={rejecting} title={m.stories.batch.rejectTitle(targets.length)} body={m.stories.batch.rejectBody(targets.length)} action={m.review.reject} run={async () => { await rejectAll({ qc, workspaceId: w.id, targets }); picked.clear() }}>
  <ul class="grid gap-1 rounded-xl bg-fill px-4 py-3 text-sm">{#each chosen.slice(0, 5) as s (s.id)}<li class="truncate" lang={s.language}>{s.title}</li>{/each}{#if chosen.length > 5}<li class="text-muted">{m.stories.batch.more(chosen.length - 5)}</li>{/if}</ul>
</Confirm>

<style>
  .posters {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(13.5rem, 100%), 1fr));
    gap: 2rem 1.5rem;
  }
  @media (width < 32rem) {
    .posters {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 1.5rem 0.9rem;
    }
  }
</style>
