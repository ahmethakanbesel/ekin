<script lang="ts">
  import type { Pipeline } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { now } from "@/lib/now.svelte"
  import { useQuery } from "@/lib/query"
  import { pipelineHue } from "@/lib/tones"
  import { upcomingRunsQuery } from "@/queries/pipelines"
  import Failed from "@/ui/Failed.svelte"
  /** The scheduled runs of the next seven days, in the workspace's timezone. */
  let { pipelines }: { pipelines: Pipeline[] } = $props()
  const w = useWorkspace()
  const t = m.pipelines.week
  const zone = $derived(w.ws.timezone)
  const upcoming = useQuery(() => ({ ...upcomingRunsQuery(w.id, 7), enabled: pipelines.some((p) => p.definition.schedule) }))
  const keyOf = $derived(new Intl.DateTimeFormat("en-CA", { timeZone: zone, year: "numeric", month: "2-digit", day: "2-digit" }))
  const clock = $derived(new Intl.DateTimeFormat(m.locale, { timeZone: zone, hour: "2-digit", minute: "2-digit", hourCycle: "h23" }))
  const weekday = new Intl.DateTimeFormat(m.locale, { weekday: "short", timeZone: "UTC" })
  const days = $derived.by(() => {
    const [y, mo, d] = keyOf.format(new Date(now())).split("-").map(Number) as [number, number, number]
    return Array.from({ length: 7 }, (_, i) => {
      const date = new Date(Date.UTC(y, mo - 1, d + i))
      const key = date.toISOString().slice(0, 10)
      return { key, day: date.getUTCDate(), name: weekday.format(date), today: i === 0, runs: (upcoming.data?.runs ?? []).filter((r) => keyOf.format(new Date(r.at)) === key) }
    })
  })
  const names = $derived(new Map(pipelines.map((p) => [p.id, p.definition.name])))
  const ran = $derived(pipelines.filter((p) => p.lastRunAt && keyOf.format(new Date(p.lastRunAt)) === days[0]!.key).toSorted((a, b) => (b.lastRunAt ?? "").localeCompare(a.lastRunAt ?? ""))[0])
</script>

{#if pipelines.some((p) => p.definition.schedule)}
  <section class="mt-12" aria-labelledby="week">
    <h2 id="week" class="text-[1.0625rem]">{t.title}</h2>
    <p class="mt-1 mb-4 text-sm text-muted">{t.description(zone)}</p>
    {#if upcoming.isError}<Failed error={upcoming.error} retry={() => upcoming.refetch()} />
    {:else}
      <ol class="grid gap-px overflow-hidden rounded-2xl border border-line bg-line lg:grid-cols-7">
        {#each days as d (d.key)}
          <li class={["min-w-0 bg-surface p-3.5 max-lg:flex max-lg:gap-4 lg:min-h-36", d.today && "bg-blue-soft/60"]}>
            <h3 class="mb-2.5 flex items-baseline gap-1.5 text-sm max-lg:w-20 max-lg:shrink-0"><span class="num text-base">{d.day}</span><span class="font-normal text-muted">{d.today ? t.today : d.name}</span></h3>
            {#if upcoming.isPending}<div class="skel h-5 flex-1"></div>
            {:else if d.runs.length}
              <ul class="grid min-w-0 flex-1 content-start gap-2">
                {#each d.runs as r (r.pipelineId + r.at)}<li class="text-sm"><p class="flex items-center gap-1.5 text-muted"><span class={["size-2 rounded-[0.1875rem]", pipelineHue(r.pipelineId).bg]}></span><time datetime={r.at}>{clock.format(new Date(r.at))}</time>{#if r.count > 1}<span title={m.pipelines.batch(r.count)}>×{r.count}</span>{/if}</p><p class="line-clamp-2 leading-snug">{names.get(r.pipelineId) ?? m.common.none}</p></li>{/each}
              </ul>
            {:else}<p class="text-sm text-muted">{d.today ? t.noMoreToday : t.nothing}{d.today && ran?.lastRunAt ? ` ${t.ranAt(ran.definition.name, clock.format(new Date(ran.lastRunAt)))}` : ""}</p>{/if}
          </li>
        {/each}
      </ol>
    {/if}
  </section>
{/if}
