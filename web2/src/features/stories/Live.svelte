<script lang="ts">
  import type { Story } from "@/api/client"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { storyConversionsQuery } from "@/queries/conversions"
  import { storySearchQuery } from "@/queries/search"
  /** How the story's live pages do in search and, with PostHog, for the goals: the 28 days before against the days since, per day. */
  let { workspaceId, story }: { workspaceId: string; story: Story } = $props()
  const search = useQuery(() => storySearchQuery(workspaceId, story.id))
  const goals = useQuery(() => storyConversionsQuery(workspaceId, story.id))
  const s = m.search
  const c = m.conversions
  type Line = { label: string; before: string; after: string; better?: boolean }
  function better(a: number, b: number) {
    if (!b) return a ? true : undefined
    const r = (a - b) / b
    return Math.abs(r) < 0.05 ? undefined : r > 0
  }
  const rate = (n: number, days: number) => (days ? n / days : 0)
  function line(label: string, before: number, bDays: number, after: number, aDays: number, say: (n: number) => string): Line {
    const b = rate(before, bDays)
    const a = rate(after, aDays)
    return { label, before: say(b), after: say(a), better: better(a, b) }
  }
</script>

{#snippet table(url: string, fresh: boolean, note: string, rows: Line[], before: string, since: string)}
  <li class="py-3 first:pt-0"><a class="link block truncate" href={url} target="_blank" rel="noopener noreferrer" title={url}>{url}</a><p class="text-xs text-muted">{note}</p>
    <table class="num mt-1.5 w-full"><thead class="text-xs text-muted"><tr><td></td><th class="text-right font-normal">{before}</th><th class="text-right font-normal">{since}</th></tr></thead>
      <tbody>{#each rows as r (r.label)}<tr><th class="max-w-32 truncate py-0.5 text-left font-normal text-muted" title={r.label}>{r.label}</th><td class="text-right">{r.before}</td><td class={["text-right font-medium", !fresh && r.better === true && "text-green", !fresh && r.better === false && "text-red"]}>{fresh ? "—" : r.after}</td></tr>{/each}</tbody></table></li>
{/snippet}

<div class="grid gap-4 text-sm">
  {#if search.data}
    {#if !search.data.pages.length}<p class="text-muted">{s.noPages}</p>
    {:else}<ul class="rows">{#each search.data.pages as p (p.url)}{@render table(p.url, p.after.days === 0, p.after.days === 0 ? s.storyFresh : `${s.storyBody(p.after.days)} ${formatInteger(p.before.clicks)} → ${formatInteger(p.after.clicks)} ${s.clicks.toLowerCase()}`, [
      line(s.clicks, p.before.clicks, p.before.days, p.after.clicks, p.after.days, s.perDay),
      line(s.impressions, p.before.impressions, p.before.days, p.after.impressions, p.after.days, s.perDay),
      { label: s.position, before: p.before.position ? p.before.position.toFixed(1) : "—", after: p.after.position ? p.after.position.toFixed(1) : "—", better: p.before.position && p.after.position ? better(p.before.position, p.after.position) : undefined },
    ], s.before, s.since)}{/each}</ul>{/if}
  {/if}
  {#if goals.data?.pages.length}
    <div><h3 class="mb-2 font-medium">{c.storyTitle}</h3><ul class="rows">{#each goals.data.pages as p (p.url)}{@render table(p.url, p.afterDays === 0, p.afterDays === 0 ? c.storyFresh : c.storyBody(p.afterDays), [line(c.views, p.before.views, p.beforeDays, p.after.views, p.afterDays, c.perDay), ...goals.data.goals.map((g) => line(g, p.before.goals[g] ?? 0, p.beforeDays, p.after.goals[g] ?? 0, p.afterDays, c.perDay))], c.before, c.since)}{/each}</ul></div>
  {/if}
</div>
