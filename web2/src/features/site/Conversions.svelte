<script lang="ts">
  import Click from "@lucide/svelte/icons/mouse-pointer-click"
  import type { Schemas } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { conversionOverviewQuery, postHogQuery } from "@/queries/conversions"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Figures from "@/ui/Figures.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  type Summary = Schemas["ConversionSummary"]
  const w = useWorkspace()
  const t = m.conversions
  let days = $state(28)
  const status = useQuery(() => postHogQuery(w.id))
  const overview = useQuery(() => ({ ...conversionOverviewQuery(w.id, days), enabled: !!status.data?.syncedThrough }))
  const o = $derived(overview.data)
  const visits = (s: Summary) => s.sessions || s.views
  const rate = (s: Summary, goal: string) => t.rate(s.goals[goal] ?? 0, `${(visits(s) ? ((s.goals[goal] ?? 0) / visits(s)) * 100 : 0).toFixed(1)}%`)
</script>

{#snippet block(title: string, rows: Summary[], head: string, count: "sessions" | "views", name: (k: string) => string)}
  <section class="min-w-0">
    <h2 class="mb-3 text-[1.0625rem]">{title}</h2>
    {#if rows.length}
      <div class="panel scroll px-5"><table class="table [&_tr:last-child_td]:border-b-0"><thead><tr><th>{head}</th><th class="n">{count === "sessions" ? t.sessions : t.views}</th>{#each o?.goals ?? [] as g (g)}<th class="n max-w-40 truncate" title={g}>{g}</th>{/each}</tr></thead><tbody>
        {#each rows as r (r.key)}<tr><td class="max-w-80 truncate" title={r.key}>{name(r.key)}</td><td class="n">{formatInteger(count === "sessions" ? visits(r) : r.views)}</td>{#each o?.goals ?? [] as g (g)}<td class="n whitespace-nowrap">{rate(r, g)}</td>{/each}</tr>{/each}
      </tbody></table></div>
    {:else}<p class="text-muted">{t.noRows}</p>{/if}
  </section>
{/snippet}

{#if status.isPending}<Skel />
{:else if status.isError}<Failed error={status.error} retry={() => status.refetch()} />
{:else if !status.data.connected || !status.data.syncedThrough}<Empty icon={Click} title={status.data.connected ? t.waitingTitle : t.notConnectedTitle} body={status.data.connected ? t.waitingBody : t.notConnectedBody}>{#if w.canManage && !status.data.connected}<a class="btn btn-quiet" href={w.href("settings/seo")}>{t.connect}</a>{/if}</Empty>
{:else}
  <div class="mb-5 flex flex-wrap items-center justify-between gap-3"><p class="text-sm text-muted">{o?.start && o.end ? t.range(o.start, o.end) : ""}</p><Segmented name={t.window} value={String(days)} items={[7, 28, 90].map((d) => ({ id: String(d), text: t.days(d) }))} onpick={(d) => (days = Number(d))} /></div>
  {#if overview.isPending}<Skel />
  {:else if overview.isError}<Failed error={overview.error} retry={() => overview.refetch()} />
  {:else if o}
    <div class="grid gap-9">
      {#if !o.goals.length}<p>{t.noGoals}</p>{/if}
      {#if o.ai}{const ai = $derived(o.ai)}<section><h2 class="text-[1.0625rem]">{t.aiTitle}</h2><p class="mt-0.5 mb-3 text-sm text-muted">{t.aiHint}</p><Figures items={[{ label: t.sessions, value: formatInteger(ai.sessions) }, ...o.goals.map((g) => ({ label: g, value: rate(ai, g) }))]} /></section>{/if}
      {@render block(t.channels, o.channels, t.channel, "sessions", (k) => t.names[k] ?? k)}
      {@render block(t.pages, o.pages, t.page, "views", (k) => k)}
    </div>
  {/if}
{/if}
