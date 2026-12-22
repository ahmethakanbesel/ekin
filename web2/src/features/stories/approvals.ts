import type { Deliverable, Story } from "@/api/client"
import { m } from "@/i18n"
import { errorMessage } from "@/lib/errors"
import type { QueryClient } from "@/lib/query"
import { toast } from "@/lib/toast.svelte"
import { approveDeliverable, rejectDeliverable } from "@/queries/stories"
import { cancelApproval, scheduleApproval } from "./pending-approvals.svelte"
import { forgetDecision, recordDecision } from "./sitting-ledger.svelte"

/**
 * Approves a deliverable a few seconds from now, with a toast that can undo
 * it. It is sent when the countdown ends (or the tab closes), wherever the
 * reviewer has moved on to. False when an approval of it is already under way.
 */
export function startApproval({ qc, workspaceId, story, deliverable: d, onUndo }: { qc: QueryClient; workspaceId: string; story: Story; deliverable: Deliverable; onUndo: () => void }): boolean {
  const id = `approve-${d.id}`
  const description = `“${story.title}” · ${m.values.kind[d.kind] ?? d.kind}`
  const scheduled = scheduleApproval(
    d.id,
    async (keepalive) => {
      try {
        await approveDeliverable(qc, { workspaceId, storyId: story.id, deliverableId: d.id }, keepalive)
        toast.success(d.stage === "script" ? m.review.approvedScript : d.kind === "video" ? m.review.approvedVideo : m.review.approved, { id, description, duration: 4000 })
      } catch (err) {
        forgetDecision(d.id, d.revision)
        toast.error(errorMessage(err), { id, description })
      }
    },
    () => {
      forgetDecision(d.id, d.revision)
      toast.dismiss(id)
    }
  )
  if (!scheduled) return false
  recordDecision(story.id, d.id, d.revision, { kind: "approved" })
  toast(m.review.approving(d.revision), {
    id,
    duration: Infinity,
    description,
    action: {
      label: m.review.undo,
      onClick: () => {
        if (!cancelApproval(d.id)) return
        toast(m.review.approveUndone(d.revision))
        onUndo()
      },
    },
  })
  return true
}

// ---- Many at once ----

export type BatchTarget = { story: Story; deliverable: Deliverable }
/** The drafts of the given stories that wait for a decision. */
export const reviewTargets = (stories: Story[]): BatchTarget[] =>
  stories.flatMap((story) => story.deliverables.filter((d) => d.status === "review").map((deliverable) => ({ story, deliverable })))
/** Whether a story has a draft a batch can decide. */
export const decidable = (s: Story) => s.deliverables.some((d) => d.status === "review")

const UNDONE = Symbol("undone")

/** Says how a batch went: every draft, or how many did and the first error. */
function summarize(results: PromiseSettledResult<unknown>[], done: (n: number) => string, partly: (done: number, failed: number) => string, id: string) {
  const failed = results.filter((r) => r.status === "rejected")
  const ok = results.length - failed.length
  if (failed.length === 0) toast.success(done(ok), { id, duration: 4000 })
  else toast.error(partly(ok, failed.length), { id, description: errorMessage(failed[0]!.reason) })
}

/** Approves every target a few seconds from now, with one toast that undoes them all. */
export function startBatchApproval({ qc, workspaceId, targets, onUndo }: { qc: QueryClient; workspaceId: string; targets: BatchTarget[]; onUndo: (undone: BatchTarget[]) => void }) {
  const id = `approve-batch-${Date.now()}`
  const scheduled: BatchTarget[] = []
  const results: Promise<PromiseSettledResult<unknown>>[] = []
  for (const t of targets) {
    const { story, deliverable: d } = t
    const { promise, resolve } = Promise.withResolvers<PromiseSettledResult<unknown>>()
    const ok = scheduleApproval(
      d.id,
      async (keepalive) => {
        try {
          resolve({ status: "fulfilled", value: await approveDeliverable(qc, { workspaceId, storyId: story.id, deliverableId: d.id }, keepalive) })
        } catch (reason) {
          forgetDecision(d.id, d.revision)
          resolve({ status: "rejected", reason })
        }
      },
      () => {
        forgetDecision(d.id, d.revision)
        resolve({ status: "fulfilled", value: UNDONE })
      }
    )
    if (!ok) continue
    recordDecision(story.id, d.id, d.revision, { kind: "approved" })
    scheduled.push(t)
    results.push(promise)
  }
  if (!scheduled.length) return
  void Promise.all(results).then((settled) => {
    const sent = settled.filter((r) => !(r.status === "fulfilled" && r.value === UNDONE))
    if (sent.length) summarize(sent, m.stories.batch.approved, m.stories.batch.approvedPartly, id)
  })
  toast(m.stories.batch.approving(scheduled.length), {
    id,
    duration: Infinity,
    description: m.review.approvingHint,
    action: {
      label: m.review.undo,
      onClick: () => {
        const back = scheduled.filter((t) => cancelApproval(t.deliverable.id))
        if (!back.length) return
        toast(m.stories.batch.undone(back.length))
        onUndo(back)
      },
    },
  })
}

/** Rejects every target, four requests at a time, and says how it went. */
export async function rejectAll({ qc, workspaceId, targets }: { qc: QueryClient; workspaceId: string; targets: BatchTarget[] }) {
  const results: PromiseSettledResult<unknown>[] = []
  for (let i = 0; i < targets.length; i += 4) {
    results.push(
      ...(await Promise.allSettled(
        targets.slice(i, i + 4).map(async ({ story, deliverable: d }) => {
          await rejectDeliverable(qc, { workspaceId, storyId: story.id, deliverableId: d.id })
          recordDecision(story.id, d.id, d.revision, { kind: "rejected" })
        })
      ))
    )
  }
  summarize(results, m.stories.batch.rejected, m.stories.batch.rejectedPartly, `reject-batch-${Date.now()}`)
}
