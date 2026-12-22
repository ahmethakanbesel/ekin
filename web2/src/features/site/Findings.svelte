<script lang="ts">
  import Check from "@lucide/svelte/icons/circle-check"
  import Right from "@lucide/svelte/icons/chevron-right"
  import { slide } from "svelte/transition"
  import type { SiteOverview } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { ms } from "@/lib/motion"
  import Empty from "@/ui/Empty.svelte"
  import FindingList from "./FindingList.svelte"
  import RequestChange from "./RequestChange.svelte"
  import { ruleText, SEVERITIES, SITE_WIDE } from "./rules"
  /** What the last crawl found, worst first, one row per rule. */
  let { overview: o }: { overview: SiteOverview } = $props()
  const w = useWorkspace()
  const t = m.site
  let open = $state<Record<string, boolean>>({})
  let fixing = $state(false)
  let rule = $state<string>()
  const groups = $derived(SEVERITIES.map((s) => ({ s, rules: o.open.filter((r) => r.severity === s) })).filter((g) => g.rules.length))
  const ink = { error: "text-red", warning: "text-amber", notice: "text-muted" }
</script>

{#if !groups.length}<Empty icon={Check} title={t.noFindings.open.title} body={t.noFindings.open.body} />{/if}
{#each groups as g (g.s)}
  <section class="mb-9">
    <h2 class="mb-3 flex items-baseline gap-2 text-[1.0625rem]"><span class={["num text-2xl", ink[g.s]]}>{formatInteger(g.rules.reduce((n, r) => n + r.count, 0))}</span>{t.severity[g.s]}</h2>
    <ul class="panel divide-y divide-line px-5">
      {#each g.rules as r (r.rule)}
        {const text = $derived(ruleText(r.rule))}
        <li>
          <div class="relative flex items-start gap-3 py-4">
            <button class="mt-0.5 grid size-5 place-items-center text-muted after:absolute after:inset-0" aria-expanded={!!open[r.rule]} aria-label={text.title} onclick={() => (open[r.rule] = !open[r.rule])}><Right class={["transition-transform", open[r.rule] && "rotate-90"]} /></button>
            <div class="min-w-0 flex-1"><p class="font-medium">{text.title} <span class="num ml-1 text-sm font-normal whitespace-nowrap text-muted">{SITE_WIDE.has(r.rule) ? t.siteWide : t.pagesCount(r.count)}</span></p>{#if text.why}<p class="mt-0.5 max-w-[46rem] text-sm text-muted">{text.why}</p>{/if}</div>
            {#if w.canEdit}<button class="btn btn-quiet btn-sm relative" onclick={() => { rule = r.rule; fixing = true }}>{t.change.fix}</button>{/if}
          </div>
          {#if open[r.rule]}<div class="pb-4 sm:pl-8" transition:slide={{ duration: ms(240) }}><FindingList status="open" rule={r.rule} root={o.site?.url} crawl={o.lastDoneCrawl?.id ?? ""} /></div>{/if}
        </li>
      {/each}
    </ul>
  </section>
{/each}
<RequestChange bind:open={fixing} {rule} />
