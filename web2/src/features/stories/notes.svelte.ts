import { SvelteMap } from "svelte/reactivity"
import type { Deliverable, FeedbackNote, FeedbackScope, Revision } from "@/api/client"
import { m } from "@/i18n"
import { formatTimestamp, parseTimestamp, scopeLabel } from "./model"

/** The note being written, as typed. */
export type NoteDraft = { text: string; scope: FeedbackScope; at: string }
/** A note on the list, waiting to be sent; `at` in seconds, undefined for the whole draft. */
export type PendingNote = { id: number; text: string; scope: FeedbackScope; at?: number }
export type FeedbackDraft = { notes: PendingNote[]; current: NoteDraft }
export const emptyNote = (): NoteDraft => ({ text: "", scope: "all", at: "" })

// Unsent feedback per draft (deliverable and revision). It outlives the form
// and the page, so nothing written is lost by looking at another story.
const drafts = new SvelteMap<string, FeedbackDraft>()
const key = (d: Deliverable) => `${d.id}/${d.revision}`
const EMPTY: FeedbackDraft = { notes: [], current: { text: "", scope: "all", at: "" } }

export const draftOf = (d: Deliverable): FeedbackDraft => drafts.get(key(d)) ?? EMPTY
export const saveDraft = (d: Deliverable, next: Partial<FeedbackDraft>) =>
  drafts.set(key(d), { ...draftOf(d), ...next, ...(next.notes ? { notes: sortNotes(next.notes) } : {}) })
export const clearDraft = (d: Deliverable) => drafts.delete(key(d))

/** Reading order: notes about the whole draft first, then by time. */
export const sortNotes = (notes: PendingNote[]) => notes.toSorted((a, b) => (a.at ?? -1) - (b.at ?? -1) || a.id - b.id)
/** How many notes Send would send. */
export const unsentOf = (d: Deliverable) => draftOf(d).notes.length + (draftOf(d).current.text.trim() ? 1 : 0)

/** A note pinned to a time, on the scrubber and on the script. */
export type Pin = { at: number; label: string; text?: string; unsent?: boolean }

/** `onlyFor`: just the notes that revision answers or is getting. Without it, those of every revision. */
export function pinsOf(d: Deliverable, revisions: Revision[], onlyFor?: Revision): Pin[] {
  const out: Pin[] = []
  const sent = (notes: FeedbackNote[] | undefined, on: number) => {
    for (const n of notes ?? []) if (n.atSeconds !== undefined) out.push({ at: n.atSeconds, label: m.panel.noteOn(on, formatTimestamp(n.atSeconds), scopeLabel(n.scope, d.kind)), text: n.text })
  }
  for (const r of onlyFor ? [onlyFor] : revisions) sent(r.feedback?.notes, r.number - 1)
  if (onlyFor && onlyFor.number !== d.revision) return out
  sent(d.pendingFeedback?.notes, d.revision)
  if (d.status === "review") {
    const draft = draftOf(d)
    for (const n of draft.notes) if (n.at !== undefined) out.push({ at: n.at, label: m.panel.unsentNote(formatTimestamp(n.at), scopeLabel(n.scope, d.kind)), text: n.text, unsent: true })
    const typed = parseTimestamp(draft.current.at)
    if (draft.current.at.trim() && typed !== undefined) out.push({ at: typed, label: m.panel.yourNote(formatTimestamp(typed)), unsent: true })
  }
  return out.toSorted((a, b) => a.at - b.at)
}
