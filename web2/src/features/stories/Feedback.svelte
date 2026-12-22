<script lang="ts">
  import { tick, untrack } from "svelte"
  import { flip } from "svelte/animate"
  import { slide } from "svelte/transition"
  import X from "@lucide/svelte/icons/x"
  import Plus from "@lucide/svelte/icons/plus"
  import Send from "@lucide/svelte/icons/send"
  import Aim from "@lucide/svelte/icons/crosshair"
  import type { Deliverable, FeedbackScope, Revision, Story } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { ms } from "@/lib/motion"
  import { toast } from "@/lib/toast.svelte"
  import { useRequestChanges } from "@/queries/stories"
  import Banner from "@/ui/Banner.svelte"
  import Row from "@/ui/Row.svelte"
  import { formatTimestamp, parseTimestamp, scopeLabel, scopesFor, timedNotes } from "./model"
  import { clearDraft, draftOf, emptyNote, saveDraft, sortNotes, type NoteDraft, type PendingNote } from "./notes.svelte"
  import { recordDecision } from "./sitting-ledger.svelte"

  /**
   * Feedback for the agent, written as a list of notes: what each is about,
   * where in the video, and what should change. Send sends the list and the
   * note being written as one request.
   */
  let { workspaceId, story, deliverable: d, revisions, playhead, focus, onclose, onsent, onhistory }: { workspaceId: string; story: Story; deliverable: Deliverable; revisions: Revision[]; playhead: () => number | undefined; focus: { at?: number; scope?: FeedbackScope; n: number } | null; onclose: () => void; onsent: (s: Story) => void; onhistory: () => void } = $props()
  const MAX_TEXT = 5000
  const MAX_NOTES = 20
  const t = m.feedbackSheet
  const request = untrack(() => useRequestChanges(workspaceId, story.id))
  const video = $derived(timedNotes(d))
  const pending = $derived(draftOf(d).notes)
  const note = $derived(draftOf(d).current)
  const count = $derived(pending.length + (note.text.trim() ? 1 : 0))
  const length = $derived([...note.text].length)
  const earlier = $derived((d.pendingFeedback?.notes.length ?? 0) + revisions.reduce((n, r) => n + (r.feedback?.notes.length ?? 0), 0))
  let field = $state<HTMLTextAreaElement>()
  let shown = $state({ text: false, at: false })
  let needText = $state(false)
  let tooMany = $state(false)
  let said = $state("")
  const textError = $derived([...note.text.trim()].length > MAX_TEXT ? m.review.changes.textTooLong : needText && !note.text.trim() ? m.review.changes.textRequired : undefined)
  const atError = $derived(video && note.at.trim() && parseTimestamp(note.at) === undefined ? t.timestampInvalid : undefined)
  const mac = /Mac|iPhone|iPad/.test(navigator.userAgent)

  const write = (patch: Partial<NoteDraft>) => saveDraft(d, { current: { ...note, ...patch } })
  function entry(v: NoteDraft, list: PendingNote[]): PendingNote {
    const at = video && v.at.trim() ? parseTimestamp(v.at) : undefined
    // Seconds to one decimal, as the server keeps them.
    return { id: Math.max(0, ...list.map((n) => n.id)) + 1, text: v.text.trim(), scope: v.scope, at: at === undefined ? undefined : Math.round(at * 10) / 10 }
  }
  const focusField = () => void tick().then(() => field?.focus({ preventScroll: true }))
  /** Puts the note being written on the list. False when it cannot go yet. */
  function add(): boolean {
    shown = { text: true, at: true }
    needText = !note.text.trim()
    if (needText || textError || atError) {
      focusField()
      return false
    }
    if (pending.length >= MAX_NOTES) {
      tooMany = true
      return false
    }
    saveDraft(d, { notes: [...pending, entry(note, pending)], current: emptyNote() })
    shown = { text: false, at: false }
    tooMany = false
    said = t.added(pending.length)
    focusField()
    return true
  }
  /** Loads a listed note back into the form; the one being written takes its place. */
  function edit(n: PendingNote) {
    if (note.text.trim() && !add()) return
    saveDraft(d, { notes: draftOf(d).notes.filter((x) => x.id !== n.id), current: { text: n.text, scope: n.scope, at: n.at !== undefined ? formatTimestamp(n.at) : "" } })
    tooMany = false
    focusField()
  }
  function remove(n: PendingNote) {
    saveDraft(d, { notes: pending.filter((x) => x.id !== n.id) })
    tooMany = false
    said = t.removed(pending.length)
    focusField()
  }
  async function send(e: SubmitEvent) {
    e.preventDefault()
    shown = { text: true, at: true }
    needText = !note.text.trim() && pending.length === 0
    if (needText || textError || atError || request.isPending) return focusField()
    const notes = [...pending]
    if (note.text.trim()) notes.push(entry(note, notes))
    if (notes.length > MAX_NOTES) return void (tooMany = true)
    let updated: Story
    try {
      updated = await request.mutateAsync({ deliverableId: d.id, body: { notes: sortNotes(notes).map((n) => ({ text: n.text, scope: n.scope, atSeconds: n.at })) } })
    } catch {
      return // shown in the banner
    }
    recordDecision(story.id, d.id, d.revision, { kind: "sent", notes: notes.length })
    toast.success(m.review.changes.sent(notes.length))
    clearDraft(d)
    onsent(updated)
  }
  // Asked for a note at the time the player paused, or about one part. What is already written goes on the list first.
  $effect(() => {
    const f = focus
    if (!f) return
    untrack(() => {
      const at = video && f.at ? formatTimestamp(f.at) : undefined
      const written = !!note.text.trim() && ((at !== undefined && note.at.trim() !== at) || (!!f.scope && note.scope !== f.scope))
      if ((at !== undefined || f.scope) && (!written || add())) write({ ...(at !== undefined ? { at } : {}), ...(f.scope ? { scope: f.scope, at: "" } : {}) })
      focusField()
    })
  })
</script>

<form class="flex h-full min-h-0 flex-col" novalidate onsubmit={send}>
  <header class="flex items-start gap-3 px-6 pt-6 pb-4">
    <div class="flex-1"><h2 class="text-lg">{t.title}</h2><p class="mt-0.5 text-sm text-muted">{t.description(d.revision)}</p></div>
    <button type="button" class="btn btn-bare btn-icon btn-sm -mr-1.5" aria-label={t.close} onclick={onclose}><X /></button>
  </header>
  <div class="scroll grid min-h-0 flex-1 content-start gap-5 px-6 pb-6">
    <fieldset><legend class="mb-1.5 font-medium">{m.review.changes.scope}</legend>
      <div class="flex flex-wrap gap-1.5">{#each scopesFor(d, !!revisions.at(-1)?.thumbnails) as s (s)}<button type="button" aria-pressed={note.scope === s} class="min-h-8 rounded-full border border-line px-3 text-sm transition-colors hover:bg-fill aria-pressed:border-blue-ink aria-pressed:bg-blue-soft aria-pressed:font-medium aria-pressed:text-blue-ink" onclick={() => write({ scope: s })}>{scopeLabel(s, d.kind)}</button>{/each}</div>
    </fieldset>
    {#if video}
      <Row label={t.timestamp} hint={t.timestampHint} error={shown.at ? atError : undefined}>
        {#snippet children({ id, describedby, invalid })}<div class="flex gap-2"><input {id} class="input num w-24!" inputmode="numeric" autocomplete="off" placeholder={t.timestampPlaceholder} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={() => note.at, (at) => write({ at })} onblur={() => (shown.at = true)} />
          <button type="button" class="btn btn-quiet" onclick={() => { const p = playhead(); if (p !== undefined) write({ at: formatTimestamp(p) }) }}><Aim />{t.usePlayhead}</button></div>{/snippet}
      </Row>
    {/if}
    <Row label={t.note} error={shown.text ? textError : undefined}>
      {#snippet children({ id, describedby, invalid })}
        <textarea {id} bind:this={field} class="input" rows="4" lang={story.language} aria-describedby={describedby} aria-invalid={invalid || undefined} placeholder={video ? m.review.changes.placeholderVideo : m.review.changes.placeholderArticle} bind:value={() => note.text, (text) => { needText = false; write({ text }) }} onblur={() => (shown.text = true)} onkeydown={(e) => { if (e.key === "Enter" && (e.metaKey || e.ctrlKey)) { e.preventDefault(); add() } }}></textarea>
        <div class="mt-2 flex items-center justify-between"><button type="button" class="btn btn-quiet btn-sm" aria-keyshortcuts={mac ? "Meta+Enter" : "Control+Enter"} onclick={add}><Plus />{t.add}<kbd class="font-sans text-xs text-muted">{mac ? "⌘" : "Ctrl"} ↵</kbd></button><span class="num text-xs text-muted">{t.count(length, MAX_TEXT)}</span></div>
      {/snippet}
    </Row>
    {#if tooMany}<Banner title={t.tooMany(MAX_NOTES)} />{/if}
    {#if pending.length}
      <section><h3 class="mb-1 text-sm text-muted">{t.pendingTitle} · {t.pendingCount(pending.length)}</h3>
        <ul class="rows">{#each pending as n (n.id)}{const time = $derived(n.at !== undefined ? formatTimestamp(n.at) : undefined)}<li class="flex items-start gap-2 py-2.5" animate:flip={{ duration: ms(260) }} transition:slide={{ duration: ms(200) }}>
          <button type="button" class="min-w-0 flex-1 text-left" aria-label={t.editNote(time, scopeLabel(n.scope, d.kind), n.text)} onclick={() => edit(n)}><span class="num text-xs text-muted">{[time, scopeLabel(n.scope, d.kind)].filter(Boolean).join(" · ")}</span><span class="line-clamp-3 block" lang={story.language}>{n.text}</span></button>
          <button type="button" class="btn btn-bare btn-icon btn-sm text-muted" aria-label={t.removeNote(time, scopeLabel(n.scope, d.kind))} onclick={() => remove(n)}><X /></button></li>{/each}</ul>
      </section>
    {/if}
    <p class="sr-only" aria-live="polite">{said}</p>
    {#if earlier}<p class="text-sm text-muted">{t.earlier(earlier)} · <button type="button" class="link" onclick={onhistory}>{t.seeHistory}</button></p>{/if}
    {#if request.error}<Banner title={errorMessage(request.error)} />{/if}
  </div>
  <footer class="border-t border-line px-6 py-4">
    <button class="btn btn-blue min-h-10.5 w-full" disabled={request.isPending}>{#if request.isPending}<span class="spinner"></span>{:else}<Send />{/if}{request.isPending ? m.review.changes.sending : t.submit(count)}</button>
    <p class="mt-2 text-center text-xs text-muted">{t.hint(d.revision)}</p>
  </footer>
</form>
