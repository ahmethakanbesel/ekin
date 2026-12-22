<script lang="ts">
  import { untrack } from "svelte"
  import Pencil from "@lucide/svelte/icons/pencil"
  import Spark from "@lucide/svelte/icons/sparkles"
  import Msg from "@lucide/svelte/icons/message-square"
  import Check from "@lucide/svelte/icons/check"
  import type { Deliverable, Revision, Story } from "@/api/client"
  import { useNarratorNames } from "@/features/voice/narrator"
  import { m } from "@/i18n"
  import { now } from "@/lib/now.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { useMemberNames } from "@/queries/members"
  import Skel from "@/ui/Skel.svelte"
  import Annotation from "./Annotation.svelte"
  import { measuredLength, measuredWords } from "./model"
  import NoteLines from "./NoteLines.svelte"
  /** What happened to the deliverable, newest first: each revision, the notes that asked for it and what the agent says it changed. */
  let { workspaceId, story, deliverable: d, revisions, loading, shown, canEdit, timezone }: { workspaceId: string; story: Story; deliverable: Deliverable; revisions: Revision[]; loading: boolean; shown?: number; canEdit: boolean; timezone: string } = $props()
  const pending = $derived(d.status !== "review" ? d.pendingFeedback : undefined)
  const nameNarrator = untrack(() => useNarratorNames(workspaceId, () => revisions.map((r) => r.measured?.narrator)))
  const nameOf = untrack(() => useMemberNames(workspaceId, () => !!pending?.by || revisions.some((r) => r.editedBy || r.feedback?.by || r.annotation)))
</script>

{#if loading}<Skel rows={2} />
{:else if !revisions.length && !pending}<p class="text-sm text-muted">{m.revisions.empty}</p>
{:else}
  <ol class="line relative grid gap-5 text-sm">
    {#if pending}<li class="entry"><span class="dot bg-work-soft text-work"><Msg /></span><div class="min-w-0"><p class="font-medium">{m.revisions.pending(d.revision + 1)}</p>{#if nameOf(pending.by)}<p class="text-xs text-muted">{m.history.from(nameOf(pending.by) ?? "")}</p>{/if}<div class="mt-1.5"><NoteLines feedback={pending} kind={d.kind} lang={story.language} /></div></div></li>{/if}
    {#each revisions.toReversed() as r (r.number)}
      {const editor = $derived(r.editedBy ? nameOf(r.editedBy) : undefined)}
      <li class="entry" aria-current={r.number === shown || undefined}>
        <span class={["dot", r.number === shown ? "bg-blue text-on" : "bg-fill text-muted"]}>{#if r.editedBy}<Pencil />{:else}<Spark />{/if}</span>
        <div class="min-w-0">
          <p><span class="font-medium">{m.stories.revisionShort(r.number)}</span> · {r.editedBy ? (editor ? m.revisions.editedBy(editor) : m.revisions.editedInPlace) : m.history.written}{r.stage === "script" ? ` · ${m.history.scriptOnly}` : ""}</p>
          <p class="text-xs text-muted"><span title={formatDateTime(r.createdAt, timezone)}>{formatRelative(r.createdAt, now())}</span>{#each [measuredLength(r.measured), measuredWords(r.measured), nameNarrator(r.measured?.narrator, d.language)].filter(Boolean) as x (x)}{` · ${x}`}{/each}</p>
          {#if r.feedback}<div class="mt-2 rounded-xl bg-fill px-3 py-2"><p class="mb-1 text-xs text-muted">{m.history.askedOn(r.number - 1, nameOf(r.feedback.by))}</p><NoteLines feedback={r.feedback} kind={d.kind} lang={story.language} /><p class="mt-1.5 flex items-center gap-1 text-xs text-green"><Check class="size-3.5!" />{m.history.addressedIn(r.number)}</p></div>{/if}
          {#if !r.editedBy}<p class="mt-1.5 whitespace-pre-wrap text-muted"><span class="sr-only">{m.revisions.notes}: </span>{r.notes.trim() || m.revisions.noNotes}</p>{/if}
          <Annotation {workspaceId} storyId={story.id} deliverableId={d.id} revision={r} {canEdit} {nameOf} {timezone} lang={story.language} />
        </div>
      </li>
    {/each}
  </ol>
{/if}

<style>
  .line::before {
    content: "";
    position: absolute;
    inset-block: 0.75rem 1rem;
    left: 0.75rem;
    width: 1px;
    background: var(--c-line);
  }
  .entry {
    display: grid;
    grid-template-columns: 1.5rem minmax(0, 1fr);
    gap: 0.75rem;
  }
  .dot {
    position: relative;
    display: grid;
    place-items: center;
    width: 1.5rem;
    height: 1.5rem;
    border-radius: 99px;
    outline: 3px solid var(--c-surface);
  }
  .dot :global(svg) {
    width: 0.8rem;
    height: 0.8rem;
  }
</style>
