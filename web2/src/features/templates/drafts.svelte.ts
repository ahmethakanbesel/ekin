import type { Template } from "@/api/client"

/** How often a draft is looked for, and for how long. */
export const POLL_MS = 10_000
const WATCH_MS = 10 * 60_000

export interface DraftWatch {
  jobId: string
  channel: string
  /** The generated templates there were when it was asked for; the draft is one that is not among them. */
  known: string[]
  until: number
}
const watches = $state<Record<string, DraftWatch[]>>({})
export const draftsOf = (workspaceId: string): DraftWatch[] => watches[workspaceId] ?? []
export function watchDraft(workspaceId: string, jobId: string, channel: string, current: Template[] | undefined) {
  const known = (current ?? []).filter((t) => t.source === "generated").map((t) => t.id)
  watches[workspaceId] = [...draftsOf(workspaceId), { jobId, channel, known, until: Date.now() + WATCH_MS }]
}
export function unwatch(workspaceId: string, jobId: string) {
  watches[workspaceId] = draftsOf(workspaceId).filter((w) => w.jobId !== jobId)
}
