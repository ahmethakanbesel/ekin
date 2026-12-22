<script lang="ts">
  import Check from "@lucide/svelte/icons/check"
  import Pencil from "@lucide/svelte/icons/pencil-line"
  import X from "@lucide/svelte/icons/x"
  import type { Story } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { isWorking } from "@/queries/stories"
  import { decisions } from "./sitting-ledger.svelte"
  /** The end of a sitting: what was decided, and what is still open. */
  let { stories, onback }: { stories: Story[]; onback: () => void } = $props()
  const w = useWorkspace()
  const look = { approved: { icon: Check, tone: "bg-green-soft text-green" }, sent: { icon: Pencil, tone: "bg-blue-soft text-blue-ink" }, rejected: { icon: X, tone: "bg-red-soft text-red" } }
  const byId = $derived(new Map(stories.map((s) => [s.id, s])))
  const mine = $derived(decisions().filter((e) => byId.has(e.storyId)))
  const count = (k: string) => mine.filter((e) => e.kind === k).length
  const notes = $derived(mine.reduce((n, e) => (e.kind === "sent" ? n + e.notes : n), 0))
  const waiting = $derived(stories.filter((s) => s.deliverables.some((d) => d.status === "review" && !mine.some((e) => e.deliverableId === d.id && e.revision === d.revision))).length)
  const working = $derived(stories.filter((s) => s.deliverables.some(isWorking)).length)
</script>

<div class="m-auto w-full max-w-xl px-4 py-10">
  <h1 class="text-3xl outline-none" tabindex="-1">{m.feed.endTitle}</h1>
  <p class="mt-2 text-lg text-muted">{mine.length ? m.feed.summary(count("approved"), count("sent"), notes, count("rejected")) : m.feed.nothingDecided}</p>
  {#if mine.length}
    <ul class="panel rows mt-6 px-5" aria-label={m.feed.decisions}>{#each mine as e, i (e.deliverableId + e.revision)}{const s = $derived(byId.get(e.storyId))}{const o = $derived(look[e.kind])}{const kind = $derived(s?.deliverables.find((d) => d.id === e.deliverableId)?.kind)}
      <li class="pop flex items-center gap-3.5 py-3" style="animation-delay:{i * 60}ms"><span class={["grid size-8 shrink-0 place-items-center rounded-full", o.tone]}><o.icon /></span><span class="min-w-0 flex-1"><span class="block truncate font-medium" lang={s?.language}>{s?.title}</span><span class="text-sm text-muted">{m.feed.outcome[e.kind]} · {kind ? `${m.values.kind[kind] ?? kind} · ` : ""}{m.stories.revisionShort(e.revision)}{e.kind === "sent" ? ` · ${m.feedbackSheet.pendingCount(e.notes)}` : ""}</span></span></li>{/each}</ul>
  {/if}
  <p class="mt-5 text-muted">{[waiting && m.feed.stillWaiting(waiting), working && m.feed.agentWorking(working)].filter(Boolean).join(" ") || m.feed.endBody}</p>
  <div class="mt-6 flex gap-2"><a class="btn btn-ink" href={w.href("stories")}>{m.feed.backToReview}</a><button class="btn btn-quiet" onclick={onback}>{m.feed.previous}</button></div>
</div>

<style>
  @media (prefers-reduced-motion: no-preference) {
    .pop { animation: fade 0.4s both; }
  }
</style>
