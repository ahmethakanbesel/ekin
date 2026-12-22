<script lang="ts">
  import { untrack } from "svelte"
  import type { SiteFinding } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { formatAgo, formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useSetFindingStatus } from "@/queries/site"
  import Badge from "@/ui/Badge.svelte"
  import { ruleText, severityTone, shortURL, SITE_WIDE } from "./rules"
  let { finding: f, root, named = false }: { finding: SiteFinding; root?: string; named?: boolean } = $props()
  const w = useWorkspace()
  const t = m.site
  const set = untrack(() => useSetFindingStatus(w.id))
  async function change(status: "open" | "ignored") {
    try {
      await set.mutateAsync({ id: f.id, status })
      toast.success(status === "ignored" ? t.ignored : t.reopened)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

<li class="flex items-start gap-4 py-3">
  <div class="min-w-0 flex-1">
    <p class="flex flex-wrap items-center gap-x-3 gap-y-1">
      {#if named}<Badge text={ruleText(f.rule).title} tone={severityTone[f.severity]} />{/if}
      {#if SITE_WIDE.has(f.rule)}<span class="font-medium">{t.siteWide}</span>{:else}<a class="link min-w-0 break-all" href={f.url} target="_blank" rel="noopener noreferrer" title={f.url}>{shortURL(f.url, root)}</a>{/if}
      {#if f.claimedBy}<a href={w.href(`stories/${f.claimedBy}`)}><Badge text={t.change.beingFixed} tone="info" busy /></a>{/if}
    </p>
    {#if f.evidence.length}<ul class="mt-1 text-sm text-muted">{#each f.evidence as e, i (i)}<li class="break-words">{e}</li>{/each}</ul>{/if}
    {#if f.status === "resolved" && f.resolvedAt}<p class="mt-0.5 text-[0.8125rem] text-muted" title={formatDateTime(f.resolvedAt, w.ws.timezone)}>{t.resolvedAt(formatAgo(f.resolvedAt, now()))}</p>
    {:else}<p class="mt-0.5 text-[0.8125rem] text-muted" title={formatDateTime(f.firstSeen, w.ws.timezone)}>{t.firstSeen(formatAgo(f.firstSeen, now()))}</p>{/if}
  </div>
  {#if w.canEdit && f.status !== "resolved"}<button class="btn btn-bare btn-sm text-muted" disabled={set.isPending} onclick={() => change(f.status === "open" ? "ignored" : "open")}>{f.status === "open" ? t.ignore : t.reopen}</button>{/if}
</li>
