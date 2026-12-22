<script lang="ts">
  import Find from "@lucide/svelte/icons/search"
  import type { Schemas } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { searchConsoleQuery, searchOverviewQuery } from "@/queries/search"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Figures from "@/ui/Figures.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { shortURL } from "./rules"
  /** How the site does in Google, from Search Console. */
  let { root }: { root: string } = $props()
  const w = useWorkspace()
  const t = m.search
  let days = $state(28)
  const status = useQuery(() => searchConsoleQuery(w.id))
  const overview = useQuery(() => ({ ...searchOverviewQuery(w.id, days), enabled: !!status.data?.syncedThrough }))
  const o = $derived(overview.data)
  const ctr = (x: { clicks: number; impressions: number }) => (x.impressions ? x.clicks / x.impressions : 0)
  const percent = (x: number) => `${(x * 100).toFixed(1)}%`
  const change = (now: number, before: number) => (before ? (now - before) / before : undefined)
  const place = (n: number) => (n ? n.toFixed(1) : "—")
</script>

{#snippet keys(title: string, rows: Schemas["SearchKey"][], head: string, link: boolean)}
  <section class="min-w-0">
    <h2 class="mb-3 text-[1.0625rem]">{title}</h2>
    {#if rows.length}
      <div class="panel scroll px-5"><table class="table [&_tr:last-child_td]:border-b-0"><thead><tr><th>{head}</th><th class="n">{t.clicks}</th><th class="n max-sm:hidden">{t.impressions}</th><th class="n">{t.position}</th></tr></thead><tbody>
        {#each rows as r (r.key)}<tr><td class="max-w-64 truncate" title={r.key}>{#if link}<a class="hover:underline" href={r.key} target="_blank" rel="noopener noreferrer">{shortURL(r.key, root)}</a>{:else}{r.key}{/if}</td><td class="n">{formatInteger(r.totals.clicks)}</td><td class="n max-sm:hidden">{formatInteger(r.totals.impressions)}</td><td class="n">{place(r.totals.position)}</td></tr>{/each}
      </tbody></table></div>
    {:else}<p class="text-muted">{t.noRows}</p>{/if}
  </section>
{/snippet}

{#if status.isPending}<Skel />
{:else if status.isError}<Failed error={status.error} retry={() => status.refetch()} />
{:else if !status.data.connected || !status.data.syncedThrough}<Empty icon={Find} title={status.data.connected ? t.waitingTitle : t.notConnectedTitle} body={status.data.connected ? t.waitingBody : t.notConnectedBody}>{#if w.canManage && !status.data.connected}<a class="btn btn-quiet" href={w.href("settings/publishing")}>{t.connect}</a>{/if}</Empty>
{:else}
  <div class="mb-5 flex flex-wrap items-center justify-between gap-3"><p class="text-sm text-muted">{o?.start && o.end ? t.range(o.start, o.end) : ""}</p><Segmented name={t.window} value={String(days)} items={[7, 28, 90].map((d) => ({ id: String(d), text: t.days(d) }))} onpick={(d) => (days = Number(d))} /></div>
  {#if overview.isPending}<Skel />
  {:else if overview.isError}<Failed error={overview.error} retry={() => overview.refetch()} />
  {:else if o?.current && o.previous}
    <div class="grid gap-9">
      <Figures against={t.versusBefore} items={[
        { label: t.clicks, value: formatInteger(o.current.clicks), delta: change(o.current.clicks, o.previous.clicks) },
        { label: t.impressions, value: formatInteger(o.current.impressions), delta: change(o.current.impressions, o.previous.impressions) },
        { label: t.ctr, value: percent(ctr(o.current)), delta: change(ctr(o.current), ctr(o.previous)) },
        { label: t.position, value: place(o.current.position), delta: change(o.current.position, o.previous.position), down: true },
      ]} />
      <section><h2 class="text-[1.0625rem]">{t.aiTitle}</h2><p class="mt-0.5 mb-3 text-sm text-muted">{t.aiHint}</p>{#if o.generativeAi}<Figures items={[{ label: t.clicks, value: formatInteger(o.generativeAi.clicks) }, { label: t.impressions, value: formatInteger(o.generativeAi.impressions) }, { label: t.ctr, value: percent(ctr(o.generativeAi)) }]} />{:else}<p>{t.aiUnavailable}</p>{/if}</section>
      <div class="grid items-start gap-x-8 gap-y-9 xl:grid-cols-2">{@render keys(t.topPages, o.pages, t.page, true)}{@render keys(t.topQueries, o.queries, t.query, false)}</div>
    </div>
  {/if}
{/if}
