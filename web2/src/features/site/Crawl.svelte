<script lang="ts">
  import Ok from "@lucide/svelte/icons/circle-check"
  import Bad from "@lucide/svelte/icons/circle-alert"
  import type { SiteOverview } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { now } from "@/lib/now.svelte"
  import { formatAgo, formatDateTime, formatRelative } from "@/lib/time"
  /** How the last crawl went, when the next one is, and what the site says to crawlers. */
  let { overview: o }: { overview: SiteOverview } = $props()
  const w = useWorkspace()
  const t = m.site
  const latest = $derived(o.latestCrawl)
  const done = $derived(o.lastDoneCrawl)
  const f = $derived(done?.facts)
  const working = $derived(latest?.status === "queued" || latest?.status === "running")
  const failed = $derived(latest?.status === "failed")
  const when = (iso?: string) => (!iso ? "" : now() - Date.parse(iso) < 60_000 ? t.crawl.justNow : formatAgo(iso, now()))
  const title = $derived(latest?.status === "queued" ? t.crawl.queued : latest?.status === "running" ? t.crawl.running(latest.pages) : failed ? t.crawl.failed : done ? t.crawl.done(done.pages, when(done.finishedAt)) : t.crawl.never)
  const next = $derived(o.site?.nextCrawlAt ? t.crawl.next(formatRelative(o.site.nextCrawlAt, now())) : t.crawl.scheduleOff)
  const detail = $derived([working && t.crawl.runningBody, failed && latest?.failure, failed && t.crawl.failedBody, f?.truncated && t.crawl.truncated(o.site!.maxPages), f && f.disallowed > 0 && t.facts.disallowed(f.disallowed), next].filter(Boolean).join(" "))
  const facts = $derived(
    f
      ? [
          { label: t.facts.robots, ok: f.robotsFound, value: f.robotsFound ? t.facts.found : t.facts.missing },
          { label: t.facts.sitemap, ok: f.sitemaps.length > 0, value: f.sitemaps.length ? t.facts.sitemapUrls(f.sitemapUrls) : t.facts.missing },
          { label: t.facts.llms, ok: f.llmsTxt, value: f.llmsTxt ? t.facts.found : t.facts.missing },
          { label: t.facts.ai, ok: !f.aiBlocked.length, value: f.aiBlocked.length ? t.facts.aiBlocked(f.aiBlocked.length) : t.facts.aiAllowed, title: f.aiBlocked.join(", ") },
        ]
      : []
  )
</script>

<div class="panel mb-8 px-5">
  <div class="flex gap-3 py-4" role="status" aria-live="polite">
    <span class={["mt-0.5", failed ? "text-red" : working ? "text-work" : "text-green"]}>{#if working}<span class="spinner"></span>{:else if failed}<Bad />{:else}<Ok />{/if}</span>
    <div><p class="font-medium" title={done?.finishedAt ? formatDateTime(done.finishedAt, w.ws.timezone) : undefined}>{title}</p><p class="text-sm text-muted">{detail}</p></div>
  </div>
  {#if facts.length}<dl class="grid grid-cols-2 gap-x-6 gap-y-3 border-t border-line py-4 lg:grid-cols-4">{#each facts as x (x.label)}<div title={x.title || undefined}><dt class="text-sm text-muted">{x.label}</dt><dd class={["font-medium", !x.ok && "text-amber"]}>{x.value}</dd></div>{/each}</dl>{/if}
</div>
