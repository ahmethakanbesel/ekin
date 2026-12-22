<script lang="ts">
  import { untrack } from "svelte"
  import Find from "@lucide/svelte/icons/search"
  import Gear from "@lucide/svelte/icons/settings"
  import Up from "@lucide/svelte/icons/upload"
  import Undo from "@lucide/svelte/icons/rotate-ccw"
  import X from "@lucide/svelte/icons/x"
  import type { Opportunity } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { formatInteger } from "@/lib/format"
  import { now } from "@/lib/now.svelte"
  import { useInfiniteQuery } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { formatAgo, formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { opportunitiesQuery, useSetOpportunityStatus } from "@/queries/seo"
  import Badge from "@/ui/Badge.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import More from "@/ui/More.svelte"
  import Note from "@/ui/Note.svelte"
  import Search from "@/ui/Search.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Import from "./Import.svelte"
  import Refresh from "./Refresh.svelte"
  import { useRefreshPlan } from "./plan.svelte"
  import { OPPORTUNITY_TABS, validateSeoSearch } from "./search"
  const w = useWorkspace()
  const t = m.seo
  const search = $derived(validateSeoSearch(route.search))
  const tab = $derived(search.status ?? "open")
  const q = $derived(search.q ?? "")
  const list = useInfiniteQuery(() => opportunitiesQuery(w.id, { status: tab, q }))
  const plan = useRefreshPlan()
  const set = untrack(() => useSetOpportunityStatus(w.id))
  let importing = $state(false)
  let refreshing = $state(false)
  const top = $derived(Math.max(1, ...(list.data ?? []).map((o) => o.score)))
  async function change(o: Opportunity, status: "open" | "dismissed") {
    try {
      await set.mutateAsync({ id: o.id, status })
      const undo = status === "dismissed" ? { label: t.reopen, onClick: () => void change(o, "open") } : undefined
      toast.success(status === "open" ? t.reopened(o.keyword) : t.dismissed(o.keyword), { action: undo })
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  const tone = (d: number) => (d < 30 ? "success" : d < 60 ? "neutral" : "danger")
</script>

<div class="page">
  <Head title={t.title} description={t.description}>
    {#snippet actions()}
      <a class="btn btn-quiet" href={w.href("settings/seo")}><Gear />{t.siteProfile}</a>
      {#if w.canEdit}<button class="btn btn-quiet" onclick={() => (importing = true)}><Up />{t.import}</button><button class="btn btn-ink" onclick={() => (refreshing = true)}>{t.refresh}{#if plan.credits}<span class="num font-normal opacity-75">{t.estimateShort(formatInteger(plan.credits))}</span>{/if}</button>{/if}
    {/snippet}
  </Head>
  {#if !w.canEdit}<Note text={t.readOnlyHint} />{/if}
  <div class="mb-5 flex flex-wrap items-center gap-x-5 gap-y-3">
    <Segmented name={t.opportunitiesTitle} value={tab} onpick={(s) => setSearch({ status: s === "open" ? undefined : s })} items={OPPORTUNITY_TABS.map((s) => ({ id: s, text: t.tabs[s] }))} />
    <div class="w-72 max-w-full"><Search value={q} onchange={(s) => setSearch({ q: s || undefined })} label={t.search} placeholder={t.searchPlaceholder} /></div>
  </div>
  {#if list.isPending}<Skel />
  {:else if list.isLoadingError}<Failed error={list.error} retry={() => list.refetch()} />
  {:else if !list.data?.length && q}<Empty icon={Find} title={m.common.noMatch(q)} body={m.common.noMatchBody} />
  {:else if !list.data?.length}<Empty icon={Find} title={t.empty[tab].title} body={t.empty[tab].body}>{#if w.canEdit && (tab === "open" || tab === "all")}<button class="btn btn-ink" onclick={() => (importing = true)}><Up />{t.import}</button>{/if}</Empty>
  {:else}
    <div class={["panel scroll px-5 transition-opacity", list.isPlaceholderData && "opacity-60"]} aria-busy={list.isPlaceholderData || undefined}>
      <table class="table [&_tr:last-child_td]:border-b-0">
        <thead><tr><th>{t.columns.keyword}</th>{#if tab === "all"}<th>{t.columns.status}</th>{/if}<th class="n" title={t.volumeHint}>{t.columns.volume}</th><th class="n max-sm:hidden" title={t.difficultyHint}>{t.columns.difficulty}</th><th class="max-lg:hidden">{t.columns.intent}</th><th class="max-md:hidden" title={t.scoreHint}>{t.columns.score}</th><th class="max-xl:hidden">{t.columns.source}</th><th class="max-lg:hidden">{t.columns.added}</th><th><span class="sr-only">{m.common.actions}</span></th></tr></thead>
        <tbody>
          {#each list.data as o (o.id)}
            <tr class={o.status === "dismissed" ? "text-muted" : ""}>
              <td class="max-w-[30rem] min-w-44"><p class="font-medium"><span lang={o.language}>{o.keyword}</span> <span class="ml-1 text-xs font-normal text-muted uppercase" title={m.values.language[o.language]}>{o.language}</span></p>{#if o.note}<p class="truncate text-sm text-muted" title={o.note}>{o.note}</p>{/if}</td>
              {#if tab === "all"}<td><Badge text={t.status[o.status]} tone={o.status === "open" ? "info" : "muted"} /></td>{/if}
              <td class="n">{o.volume > 0 ? formatInteger(o.volume) : m.common.none}</td>
              <td class="n max-sm:hidden">{#if o.difficulty >= 0}<Badge text={String(o.difficulty)} tone={tone(o.difficulty)} />{:else}{m.common.none}{/if}</td>
              <td class="max-lg:hidden">{o.intent || m.common.none}</td>
              <td class="max-md:hidden" title={t.scoreHint}><span class="flex items-center gap-2.5"><span class="h-1.5 w-16 overflow-hidden rounded-full bg-fill"><span class="block h-full rounded-full bg-blue" style="width:{(o.score / top) * 100}%"></span></span><span class="num">{formatInteger(o.score)}</span></span></td>
              <td class="max-xl:hidden">{t.sources[o.source] ?? o.source}</td>
              <td class="whitespace-nowrap max-lg:hidden" title={formatDateTime(o.createdAt, w.ws.timezone)}>{formatAgo(o.createdAt, now())}</td>
              <td class="w-10 text-right">
                {#if o.status === "used" && o.storyId}<a class="btn btn-quiet btn-sm" href={w.href(`stories/${o.storyId}`)}>{t.openStory}</a>
                {:else if w.canEdit && o.status === "open"}<button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.dismiss}: {o.keyword}" title={t.dismiss} disabled={set.isPending} onclick={() => change(o, "dismissed")}><X /></button>
                {:else if w.canEdit && o.status === "dismissed"}<button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.reopen}: {o.keyword}" title={t.reopen} disabled={set.isPending} onclick={() => change(o, "open")}><Undo /></button>{/if}
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <More query={list} />
  {/if}
</div>
<Import bind:open={importing} />
<Refresh bind:open={refreshing} />
