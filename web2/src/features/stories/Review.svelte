<script lang="ts" module>
  // An output to show first on a story, when coming back to it from an undone approval.
  let first: { story: string; id: string } | undefined
  const SHEET = "ekin.feedback-sheet"
  const remembered = () => { try { return sessionStorage.getItem(SHEET) === "open" } catch { return false } }
  const TYPING = 'input, textarea, select, [contenteditable=""], [contenteditable="true"], [role="slider"], [role="dialog"], [role="alertdialog"], [role="menu"], [role="listbox"]'
</script>

<script lang="ts">
  import { untrack } from "svelte"
  import { MediaQuery } from "svelte/reactivity"
  import { fly } from "svelte/transition"
  import Left from "@lucide/svelte/icons/chevron-left"
  import Up from "@lucide/svelte/icons/chevron-up"
  import Down from "@lucide/svelte/icons/chevron-down"
  import Dots from "@lucide/svelte/icons/ellipsis"
  import Pencil from "@lucide/svelte/icons/pencil"
  import Note from "@lucide/svelte/icons/pencil-line"
  import Trash from "@lucide/svelte/icons/trash-2"
  import Check from "@lucide/svelte/icons/check"
  import Undo from "@lucide/svelte/icons/undo-2"
  import X from "@lucide/svelte/icons/x"
  import Send from "@lucide/svelte/icons/send"
  import Retry from "@lucide/svelte/icons/rotate-cw"
  import Open from "@lucide/svelte/icons/external-link"
  import type { FeedbackScope, Story } from "@/api/client"
  import { isApiError } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { useNarratorNames } from "@/features/voice/narrator"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { ms } from "@/lib/motion"
  import { keepPreviousData, useQuery, useQueryClient } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { integrationsQuery } from "@/queries/integrations"
  import { revisionMediaQuery } from "@/queries/library"
  import { pipelinesQuery } from "@/queries/pipelines"
  import { revisionsQuery, storyQuery, useDeleteStory, useDeliverableAction } from "@/queries/stories"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Menu from "@/ui/Menu.svelte"
  import NoteLine from "@/ui/Note.svelte"
  import { startApproval } from "./approvals"
  import { sentence, videoFile } from "./artifacts"
  import StatusBanner from "./Banner.svelte"
  import Details from "./Details.svelte"
  import Editor from "./Editor.svelte"
  import Facts from "./Facts.svelte"
  import Feedback from "./Feedback.svelte"
  import History from "./History.svelte"
  import Live from "./Live.svelte"
  import Media from "./Media.svelte"
  import { deliverableLabel, measuredLength, measuredWords, timedNotes } from "./model"
  import { clearDraft, pinsOf, unsentOf } from "./notes.svelte"
  import Paper from "./Paper.svelte"
  import { APPROVE_DELAY_MS, cancelApproval, pendingApproval } from "./pending-approvals.svelte"
  import { Player } from "./player.svelte"
  import { destination } from "./publishing"
  import Scenes from "./Scenes.svelte"
  import Section, { showHistory } from "./Section.svelte"
  import Shorts from "./Shorts.svelte"
  import { recordDecision } from "./sitting-ledger.svelte"
  import { joinSitting, sittingOf } from "./sitting.svelte"
  import Status from "./Status.svelte"
  import Summary from "./Summary.svelte"
  import Thumbnails from "./Thumbnails.svelte"
  import Video from "./Video.svelte"

  let { story, waiting }: { story: Story; waiting: Story[] | undefined } = $props()
  const w = useWorkspace()
  const qc = useQueryClient()
  const id = untrack(() => story.id)

  // ---- Which output, which revision ----
  let pickedId = $state(untrack(() => (first?.story === id ? first.id : undefined)))
  first = undefined
  // The first output waiting for a decision, settled once: a decision must not swap the page under the reviewer.
  const opening = untrack(() => (story.deliverables.find((x) => x.status === "review") ?? story.deliverables[0]!).id)
  const d = $derived(story.deliverables.find((x) => x.id === (pickedId ?? opening)) ?? story.deliverables[0]!)
  const revisions = useQuery(() => ({ ...revisionsQuery(w.id, id, d), enabled: d.revision > 0, placeholderData: (keepPreviousData as unknown) as undefined }))
  let number = $state<number>()
  const list = $derived((revisions.data ?? []))
  const latest = $derived(list.at(-1))
  const current = $derived(list.find((r) => r.number === number) ?? latest)
  const old = $derived(!!current && !!latest && current.number !== latest.number)
  const loading = $derived(revisions.isPending && d.revision > 0)
  const a = $derived(current && { workspaceId: w.id, storyId: id, deliverableId: d.id, revision: current.number })
  const player = new Player()
  const film = $derived(d.kind === "video" && (current ? current.stage !== "script" : !(d.stage === "script" && d.revision > 0)))
  const seekable = $derived(!!videoFile(current))

  // ---- The sitting ----
  $effect.pre(() => joinSitting(w.id, id, waiting))
  const order = $derived(sittingOf(w.id, id))
  const at = $derived(order?.indexOf(id) ?? 0)
  let ended = $state(false)
  const stories = $derived((order ?? [id]).flatMap((x) => (x === id ? [story] : (waiting?.find((s) => s.id === x) ?? qc.getQueryData<Story>(storyQuery(w.id, x).queryKey) ?? []))))
  function step(by: number) {
    if (!order || editing) return
    if (ended && by < 0) return void (ended = false)
    const next = order[at + by]
    if (next) void go(w.href(`stories/${next}`), { replace: true })
    else if (by > 0) ended = true
  }
  function decided(updated: Story, not?: string) {
    const more = updated.deliverables.find((x) => x.status === "review" && x.id !== not)
    if (more) show(more.id)
    else step(1)
  }

  // ---- What can be done ----
  const pending = $derived(pendingApproval(d.id))
  const reviewing = $derived(w.canEdit && d.status === "review")
  const revisable = $derived(w.canEdit && (d.status === "published" || d.status === "merging") && d.kind === "article")
  const notable = $derived((reviewing && !pending) || revisable)
  const canWrite = $derived(reviewing && !pending && d.kind !== "change" && d.revision > 0)
  const unsent = $derived(notable ? unsentOf(d) : 0)
  let editing = $state(false)
  let dirty = $state(false)
  let toShow = $state<string>()
  function show(next: string) {
    if (next === d.id) return
    if (dirty) return void (toShow = next)
    pickedId = next
    number = undefined
    editing = false
    publish.reset()
  }

  let asking = $state<"reject" | "approve" | "publish" | "delete" | "discard">()
  const dialog = (name: typeof asking) => ({ get open() { return asking === name }, set open(o: boolean) { if (o) asking = name; else if (asking === name) asking = undefined } })
  const rejectBox = dialog("reject"), approveBox = dialog("approve"), publishBox = dialog("publish"), deleteBox = dialog("delete")
  const kind = $derived((m.values.kind[d.kind] ?? "").toLowerCase())
  const reject = useDeliverableAction(w.id, id, "reject")
  const retry = useDeliverableAction(w.id, id, "retry")
  const publish = useDeliverableAction(w.id, id, "publish")
  const del = useDeleteStory(w.id)
  const busy = $derived(!!pending || retry.isPending || publish.isPending)

  function approve() {
    const back = { story: id, id: d.id }
    const ok = startApproval({ qc, workspaceId: w.id, story, deliverable: d, onUndo: () => {
      if (location.pathname === w.href(`stories/${id}`)) { ended = false; pickedId = back.id; return }
      first = back
      void go(w.href(`stories/${id}`), { replace: location.pathname.startsWith(w.href("stories/")) })
    } })
    if (ok) decided(story, d.id)
  }
  async function doReject() {
    const revising = !!d.publication
    try {
      const updated = await reject.mutateAsync(d.id)
      recordDecision(id, d.id, d.revision, { kind: "rejected" })
      clearDraft(d)
      toast.success(revising ? m.review.discarded : m.review.rejected)
      decided(updated)
    } catch {
      return false // shown in the dialog
    }
  }
  async function act(on: typeof retry, said: string) {
    try {
      await on.mutateAsync(d.id)
      toast.success(said)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  async function doDelete() {
    try {
      await del.mutateAsync(id)
      toast.success(m.story.deleted(story.title))
      void go(w.href("stories"), { force: true })
    } catch {
      return false
    }
  }
  const integrations = useQuery(() => ({ ...integrationsQuery(w.id), enabled: asking === "publish" }))
  const where = $derived(destination(d.kind, integrations.data))

  // ---- Notes ----
  const wide = new MediaQuery("min-width: 80rem")
  let notes = $state(remembered() || untrack(() => unsentOf(story.deliverables.find((x) => x.id === opening)!) > 0))
  const notesOpen = $derived(notes && notable && !editing && !ended)
  let focus = $state.raw<{ at?: number; scope?: FeedbackScope; n: number } | null>(null)
  let notesButton = $state<HTMLButtonElement>()
  function setNotes(open: boolean) {
    notes = open
    try { sessionStorage[open ? "setItem" : "removeItem"](SHEET, "open") } catch { /* only not remembered */ }
    if (!open) notesButton?.focus()
  }
  const playhead = () => (film && !old && player.el ? player.time : undefined)
  function note(scope?: FeedbackScope) {
    const p = playhead()
    player.el?.pause()
    setNotes(true)
    focus = { at: scope ? undefined : p, scope, n: (focus?.n ?? 0) + 1 }
  }

  function key(e: KeyboardEvent) {
    if (e.defaultPrevented || e.metaKey || e.ctrlKey || e.altKey || editing) return
    if (document.querySelector('[role="dialog"], [role="alertdialog"], [role="menu"]')) return
    if (e.key === "Escape" && notesOpen) return setNotes(false)
    if ((e.target as Element).closest?.(TYPING)) return
    const k = e.key.toLowerCase()
    if (k === "j") step(1)
    else if (k === "k") step(-1)
    else if (k === "n" && !e.repeat && reviewing && !busy) note()
    else return
    e.preventDefault()
  }

  const pipelines = useQuery(() => pipelinesQuery(w.id))
  const pipeline = $derived(pipelines.data?.find((p) => p.id === story.pipelineId)?.definition.name)
  const nameNarrator = useNarratorNames(w.id, () => [current?.measured?.narrator])
  const narrator = $derived(nameNarrator(current?.measured?.narrator, d.language))
  const media = useQuery(() => ({ ...revisionMediaQuery(w.id, { storyId: id, deliverableId: d.id, number: current?.number ?? 0 }), enabled: d.kind === "video" && !!current }))
  const pins = $derived(d.kind === "video" ? pinsOf(d, list) : [])
  const live = $derived(story.deliverables.some((x) => x.status === "published" && x.kind !== "video"))
</script>

<svelte:head><title>{story.title} · {w.ws.name}</title></svelte:head>
<svelte:window onkeydown={key} />

<div class={["review", notesOpen && wide.current && "with-notes"]}>
  <section class="flex min-h-0 min-w-0 flex-col" aria-label={story.title}>
    <header class="flex min-h-14 flex-wrap items-center gap-x-3 gap-y-1 px-4 py-2 sm:px-6">
      <a class="btn btn-bare btn-sm -ml-2" href={w.href("stories")}><Left />{m.feed.back}</a>
      {#if story.deliverables.length > 1}
        <div class="scroll flex min-w-0 gap-1" role="group" aria-label={m.story.deliverables}>{#each story.deliverables as x (x.id)}<button aria-pressed={x.id === d.id} class="flex min-h-8 items-center gap-2 rounded-lg px-2.5 text-sm whitespace-nowrap text-muted transition-colors hover:text-ink aria-pressed:bg-fill aria-pressed:font-medium aria-pressed:text-ink" onclick={() => show(x.id)}>{deliverableLabel(x)}<Status status={x.status} revision={x.revision} /></button>{/each}</div>
      {:else}<Status status={d.status} revision={d.revision} />{/if}
      <span class="flex-1"></span>
      {#if order}<div class="flex items-center gap-1"><button class="btn btn-bare btn-icon btn-sm" aria-label={m.feed.previous} title="{m.feed.previous} (K)" aria-keyshortcuts="K" disabled={(at === 0 && !ended) || editing} onclick={() => step(-1)}><Up /></button><span class="num text-sm text-muted" aria-live="polite">{m.feed.position(at + 1, order.length)}</span><button class="btn btn-bare btn-icon btn-sm" aria-label={m.feed.next} title="{m.feed.next} (J)" aria-keyshortcuts="J" disabled={ended || editing} onclick={() => step(1)}><Down /></button></div>{/if}
      {#if w.canEdit}<Menu label={m.feed.more} items={[canWrite && { text: m.review.edit, icon: Pencil, run: () => (editing = true) }, { text: m.story.delete, icon: Trash, danger: true, run: () => (asking = "delete") }]}>{#snippet trigger()}<Dots />{/snippet}</Menu>{/if}
    </header>

    {#if ended}<div class="scroll grid min-h-0 flex-1"><Summary {stories} onback={() => (ended = false)} /></div>
    {:else if editing && canWrite}<div class="scroll min-h-0 flex-1 px-4 pt-2 sm:px-8">{#key d.id}<Editor workspaceId={w.id} {story} deliverable={d} onclose={() => { editing = false; dirty = false }} ondirty={(x) => (dirty = x)} />{/key}</div>
    {:else}
      {#key d.id}
        {#if film}
          <div class="stage min-h-0 flex-1 px-4 sm:px-6" in:fly={{ y: 14, duration: ms(320) }}><div style="--r:{d.video?.orientation === "horizontal" ? 1.778 : d.video?.orientation === "square" ? 1 : 0.5625}" class="stage-box grid place-items-center"><Video {story} deliverable={d} revision={current} artifacts={a} {player} {pins} {loading} /></div></div>
          <div class="px-6 pt-4 text-center"><h1 class="mx-auto max-w-3xl text-xl leading-snug text-balance outline-none" tabindex="-1" lang={story.language}>{story.title}</h1>
            <p class="mt-1 text-sm text-muted">{[current && seekable ? (videoFile(current) === "final.mp4" ? m.feed.final : m.feed.preview) : null, m.values.format[d.video?.format ?? "short"], m.stories.ratio[d.video?.orientation ?? "vertical"], measuredLength(current?.measured ?? d.measured), pipeline].filter(Boolean).join(" · ")}</p></div>
        {:else}<div class="scroll min-h-0 flex-1 px-4 pb-8 sm:px-8" in:fly={{ y: 14, duration: ms(320) }}><p class="mx-auto mb-3 max-w-[46rem] text-sm text-muted">{[d.kind === "video" ? m.feed.scriptKind : m.values.kind[d.kind], m.values.language[d.language] ?? d.language, measuredWords(current?.measured ?? d.measured), pipeline].filter(Boolean).join(" · ")}</p><Paper {story} deliverable={d} revision={current} artifacts={a} {loading} /></div>{/if}
      {/key}

      <div class="actions flex flex-wrap items-center justify-center gap-2 px-4 py-4 max-sm:gap-1.5 max-sm:px-2 max-sm:[&_.btn]:px-3" role="group" aria-label={reviewing ? m.feed.rail(d.revision) : m.feed.railOther}>
        {#if list.length > 1}<Menu label={m.feed.revisionsShowing(current?.number ?? d.revision)} class="btn btn-bare num" side="top" align="start" items={list.toReversed().map((r) => ({ text: m.feed.revisionItem(r.number), hint: r.number === latest?.number ? m.revisions.latest : undefined, on: r.number === current?.number, run: () => (number = r.number === latest?.number ? undefined : r.number) }))}>{#snippet trigger()}{m.stories.revisionShort(current?.number ?? d.revision)}<Up class="size-3.5!" />{/snippet}</Menu>{/if}
        {#if w.canEdit && (d.status === "review" || d.status === "failed")}<button class="btn btn-quiet" aria-label={m.feed.reject} disabled={busy} onclick={() => (asking = "reject")}><X /><span class="max-sm:sr-only">{m.review.reject}</span></button>{/if}
        {#if reviewing || revisable}<button bind:this={notesButton} class="btn btn-quiet" aria-expanded={notesOpen} aria-keyshortcuts="N" title="{timedNotes(d) ? m.feed.pinNote : m.feed.writeNote} (N)" aria-label={unsent ? m.feed.requestChangesUnsent(d.revision, unsent) : revisable ? m.feed.revise(d.revision) : m.feed.requestChanges(d.revision)} disabled={busy} onclick={() => note()}><Note class="max-sm:hidden" />{revisable ? m.review.revise : m.review.requestChanges}{#if unsent && !notesOpen}<span class="num grid h-5 min-w-5 place-items-center rounded-full bg-blue px-1 text-xs text-on">{unsent}</span>{/if}</button>{/if}
        {#if reviewing && pending}
          <button class="btn undo btn-quiet" disabled={pending.state !== "waiting"} aria-label={pending.state === "waiting" ? m.review.undoApprove(d.revision) : m.review.approving(d.revision)} onclick={() => { cancelApproval(d.id) }}>{#if pending.state === "waiting"}<span class="drain" style="animation-duration:{APPROVE_DELAY_MS}ms;animation-delay:{Math.max(0, pending.deadline - Date.now()) - APPROVE_DELAY_MS}ms"></span><Undo />{:else}<span class="spinner"></span>{/if}{m.review.approvingRail}{pending.state === "waiting" ? ` ${m.review.undo}` : ""}</button>
        {:else if reviewing}<button class="btn btn-blue px-5" aria-label={d.stage === "script" ? m.feed.approveScript(d.revision) : m.feed.approve(d.revision)} disabled={busy} onclick={() => (unsent ? (asking = "approve") : approve())}><Check strokeWidth={2.6} />{d.stage === "script" ? m.review.approveScript : m.review.approve}</button>
        {:else if w.canEdit && d.status === "ready"}<button class="btn btn-ink" disabled={busy} onclick={() => (asking = "publish")}><Send />{m.review.publish}</button>
        {:else if w.canEdit && d.status === "failed"}<button class="btn btn-ink" disabled={busy} onclick={() => act(retry, m.review.retried)}><Retry />{m.review.retry}</button>{/if}
        {#if d.status === "published" && d.publication?.url}<a class="btn btn-quiet" href={d.publication.url} target="_blank" rel="noopener noreferrer" aria-label={m.feed.openPublication}><Open />{m.feed.open}</a>{/if}
      </div>
    {/if}
  </section>

  {#if notesOpen}
    {#key `${d.id}/${d.revision}`}
      <aside class="notes" aria-label={m.feedbackSheet.title} transition:fly={{ x: wide.current ? 40 : 0, y: wide.current ? 0 : 300, duration: ms(280) }}>
        <Feedback workspaceId={w.id} {story} deliverable={d} revisions={list} {playhead} {focus} onclose={() => setNotes(false)} onhistory={() => { if (!wide.current) setNotes(false); showHistory() }} onsent={(s) => { setNotes(false); decided(s) }} />
      </aside>
    {/key}
  {/if}

  <aside class="side scroll min-w-0 px-5 pt-5 pb-10" aria-label={m.feed.details}>
    <div class="grid gap-3 pb-4">
      <StatusBanner {story} deliverable={d} canEdit={w.canEdit} timezone={w.ws.timezone} />
      {#if publish.error}<Banner title={m.review.publishFailed}>{sentence(errorMessage(publish.error))}{#snippet action()}{#if w.canManage && isApiError(publish.error, "ValidationFailed")}<a class="btn btn-quiet btn-sm" href={w.href("settings/publishing")}>{m.review.openSettings}</a>{/if}{/snippet}</Banner>{/if}
      {#if !w.canEdit}<NoteLine text={m.story.readOnlyHint} />{/if}
      {#if old && current && latest}<Banner tone="muted" title={m.revisions.viewingOld(current.number, latest.number)}>{#snippet action()}<button class="btn btn-quiet btn-sm" onclick={() => (number = undefined)}>{m.revisions.showLatest}</button>{/snippet}</Banner>{/if}
      {#if revisions.isError && !revisions.data}<Failed error={revisions.error} retry={() => revisions.refetch()} />{/if}
    </div>
    {#key d.id}
      {#if d.kind === "video" && film && current && a && current.artifacts.includes("script.md")}<Section name="script" title={m.panel.script} aside={narrator ? m.panel.readBy(narrator, m.values.language[d.language] ?? d.language) : m.values.language[d.language]}><Scenes {a} revision={current} lang={d.language} pins={pinsOf(d, list, current)} player={seekable ? player : undefined} /></Section>{/if}
      {#if d.kind === "video" && current?.thumbnails && a}<Section name="thumbnails" title={m.thumbnails.title} aside={m.thumbnails.count(current.thumbnails.variants.length)}><Thumbnails deliverable={d} revision={current} {a} canEdit={w.canEdit} onnote={reviewing && !pending ? () => note("thumbnail") : undefined} /></Section>{/if}
      {#if d.kind === "video" && d.video?.format === "long" && ["ready", "publishing", "published"].includes(d.status)}<Section name="shorts" title={m.shorts.title}><Shorts workspaceId={w.id} {story} deliverable={d} canEdit={w.canEdit} onseek={seekable ? player.playFrom : undefined} onpick={show} /></Section>{/if}
      {#if current && media.data?.length}<Section name="library" title={m.library.revision.title}>{#key current.number}<Media of={{ storyId: id, deliverableId: d.id, number: current.number }} media={media.data} />{/key}</Section>{/if}
      {#if d.revision > 0}<Section name="history" title={m.history.title}><History workspaceId={w.id} {story} deliverable={d} revisions={list} {loading} shown={current?.number} canEdit={w.canEdit} timezone={w.ws.timezone} /></Section>{/if}
      {#if current && a}<Section name="details" title={m.panel.details}><Details {a} deliverable={d} revision={current} {player} /></Section>{/if}
    {/key}
    {#if live}<Section name="search" title={m.search.storyTitle}><Live workspaceId={w.id} {story} /></Section>{/if}
    <Section name="story" title={m.feed.story}><Facts {story} shown={d} {pipeline} onpick={show} /></Section>
  </aside>
</div>

<Confirm bind:open={rejectBox.open} title={d.publication ? m.review.discardRevisionTitle : m.review.rejectTitle(kind)} body="{d.publication ? m.review.discardRevisionBody : m.review.rejectBody}{unsent ? ` ${m.review.discardsNotes(unsent)}` : ''}" action={d.publication ? m.review.discardRevision : m.review.reject} run={doReject} onclose={() => reject.reset()}>{#if reject.error}<Banner title={errorMessage(reject.error)} />{/if}</Confirm>
<Confirm bind:open={approveBox.open} danger={false} title={m.review.approveWithNotesTitle(unsent)} body={m.review.approveWithNotesBody(d.revision, unsent)} action={m.review.approveAnyway} cancel={m.review.keepNotes} run={approve} />
<Confirm bind:open={publishBox.open} danger={false} title={m.review.publishTitle(kind)} body="{where.text}{where.ready === false ? '' : ` ${where.pullRequest ? m.review.publishClosable : m.review.publishUndoable}`}" action={m.review.publish} run={() => act(publish, m.review.publishQueued)} />
<Confirm bind:open={deleteBox.open} title={m.story.deleteTitle} body={m.story.deleteBody(story.title)} action={m.common.delete} run={doDelete} onclose={() => del.reset()}>{#if del.error}<Banner title={errorMessage(del.error)} />{/if}</Confirm>
<Confirm bind:open={() => !!toShow, (o) => { if (!o) toShow = undefined }} title={m.editor.discardTitle} body={m.editor.discardBody} action={m.editor.discard} cancel={m.editor.keepEditing} run={() => { const next = toShow!; dirty = false; show(next) }} />

<style>
  .stage-box {
    height: min(68svh, 50rem, (100vw - 2rem) / var(--r) + 4.5rem);
    container-type: size;
  }
  .side {
    border-top: 1px solid var(--c-line);
    background: var(--c-surface);
  }
  .actions {
    position: sticky;
    bottom: 0;
    z-index: 5;
    background: linear-gradient(transparent, var(--c-page) 35%);
  }
  .notes {
    position: fixed;
    inset: auto 0 0;
    z-index: 60;
    height: min(85dvh, 46rem);
    border-radius: 1.25rem 1.25rem 0 0;
    background: var(--c-raised);
    box-shadow: var(--sh-float);
  }
  @media (width >= 40rem) and (width < 80rem) {
    .notes {
      inset: 0 0 0 auto;
      width: 26rem;
      height: auto;
      border-radius: 0;
    }
  }
  @media (width >= 80rem) {
    .review {
      display: grid;
      height: 100%;
      grid-template-columns: minmax(0, 1fr) 0rem 24rem;
      transition: grid-template-columns 0.42s var(--settle);
    }
    .review.with-notes {
      grid-template-columns: minmax(0, 1fr) 23rem 24rem;
    }
    .stage-box {
      height: 100%;
    }
    .actions {
      position: static;
      background: none;
    }
    .side {
      grid-column: 3;
      border-top: 0;
      border-left: 1px solid var(--c-line);
    }
    .notes {
      position: static;
      grid-column: 2;
      grid-row: 1;
      width: 23rem;
      height: auto;
      min-height: 0;
      border-left: 1px solid var(--c-line);
      border-radius: 0;
      background: var(--c-surface);
      box-shadow: none;
    }
  }
  .undo {
    position: relative;
    overflow: hidden;
    isolation: isolate;
  }
  .drain {
    position: absolute;
    inset: 0;
    z-index: -1;
    background: var(--c-blue-soft);
    transform-origin: left;
    animation: drain linear both;
  }
  @keyframes drain {
    to {
      transform: scaleX(0);
    }
  }
</style>
