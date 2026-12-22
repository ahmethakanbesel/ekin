<script lang="ts">
  import type { Deliverable, Story } from "@/api/client"
  import { m } from "@/i18n"
  import { now } from "@/lib/now.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import Banner from "@/ui/Banner.svelte"
  import { failureSummary, sourceOf } from "./model"
  import NoteLines from "./NoteLines.svelte"
  /** What is happening to the deliverable, in plain words. */
  let { story, deliverable: d, canEdit, timezone }: { story: Story; deliverable: Deliverable; canEdit: boolean; timezone: string } = $props()
  const t = m.banner
  const when = (iso: string | undefined) => (iso ? `${formatRelative(iso, now())} (${formatDateTime(iso, timezone)})` : "")
  const pr = $derived(d.publication?.pullRequest)
  const look = $derived.by((): { tone: "danger" | "warning" | "work" | "ok" | "muted"; title: string; body?: string } => {
    switch (d.status) {
      case "waiting": return { tone: "muted", title: t.waiting((m.values.kind[sourceOf(story, d)?.kind ?? "video"] ?? "").toLowerCase()), body: t.waitingBody }
      case "queued": return { tone: "work", title: d.revision === 0 ? t.queuedFirst : t.queuedRevision(d.revision + 1), body: d.pendingFeedback ? undefined : t.updates }
      case "drafting": return { tone: "work", title: d.role === "translation" ? t.translating(d.language.toUpperCase()) : t.drafting(d.revision + 1), body: t.draftingBody }
      case "rendering": return { tone: "work", title: t.rendering(d.revision), body: t.renderingBody }
      case "review": return { tone: "warning", title: t.review(d.revision), body: canEdit ? t.reviewBodyEditor : t.reviewBodyViewer }
      case "finalizing": return { tone: "work", title: t.finalizing, body: t.finalizingBody }
      case "ready": return { tone: "ok", title: t.ready, body: d.approvedAt ? t.approvedAt(when(d.approvedAt)) : undefined }
      case "publishing": return { tone: "work", title: t.publishing, body: t.updates }
      case "merging": return { tone: "warning", title: pr ? t.merging(pr.number) : t.publishing }
      case "published": return { tone: "ok", title: t.published }
      case "rejected": return { tone: "muted", title: t.rejected, body: t.rejectedBody }
      default: return { tone: "danger", title: t.failed(t.steps[d.failedStep ?? ""] ?? t.steps.unknown!) }
    }
  })
  const failure = $derived(d.status === "failed" ? failureSummary(d) : undefined)
</script>

<div role="status">
  <Banner title={look.title} tone={look.tone}>
    {look.body ?? ""}
    {#if d.status === "queued" && d.pendingFeedback}<NoteLines feedback={d.pendingFeedback} kind={d.kind} lang={story.language} />
    {:else if d.status === "merging" && d.publication && pr}{t.mergingBody} <span class="break-all">{d.publication.url}</span>. {t.mergingChecks(when(d.publication.at))} <a class="link" href={pr.url} target="_blank" rel="noopener noreferrer">{t.openPullRequest(pr.number)}</a>
    {:else if d.status === "published" && d.publication}{t.publishedAt(when(d.publication.at))} <a class="link break-all" href={d.publication.url} target="_blank" rel="noopener noreferrer">{d.publication.url}</a>{#if pr}{" · "}<a class="link" href={pr.url} target="_blank" rel="noopener noreferrer">{t.viaPullRequest(pr.number)}</a>{/if}
    {:else if failure}{failure.what} {canEdit ? failure.next : ""}
      <details class="mt-1.5"><summary class="cursor-pointer font-medium">{t.technicalDetails}</summary><p class="mt-1 font-mono text-xs break-words whitespace-pre-wrap">{d.failure || t.noFailure}</p></details>
    {/if}
  </Banner>
</div>
