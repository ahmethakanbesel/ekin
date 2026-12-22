import type { DeliverableStatus, JobStatus } from "@/api/client"

/*
 * Colour roles, all drawn from theme tokens (app.css):
 * info = the system is working (violet), attention = blueflower, it needs a person,
 * success = done, danger = failed, neutral/muted = waiting or set aside.
 */
export type Tone =
  "info" | "attention" | "success" | "danger" | "neutral" | "muted"

/** Badge classes per tone. */
export const badgeTone: Record<Tone, string> = {
  info: "bg-work-soft text-work",
  attention: "bg-blue text-on",
  success: "bg-green-soft text-green",
  danger: "bg-red-soft text-red",
  neutral: "bg-fill text-ink",
  muted: "bg-fill text-muted",
}

const DELIVERABLE: Record<DeliverableStatus, Tone> = {
  waiting: "neutral",
  queued: "neutral",
  drafting: "info",
  rendering: "info",
  review: "attention",
  finalizing: "info",
  ready: "success",
  publishing: "info",
  merging: "attention",
  published: "success",
  rejected: "muted",
  failed: "danger",
}

export function deliverableTone(status: DeliverableStatus): Tone {
  return DELIVERABLE[status]
}

/** Badge classes for a deliverable status; a rejected one is struck through. */
export function deliverableBadge(status: DeliverableStatus): string {
  const tone = badgeTone[DELIVERABLE[status]]
  return status === "rejected" ? `${tone} line-through decoration-1` : tone
}

const JOB: Record<JobStatus, Tone> = {
  queued: "neutral",
  running: "info",
  succeeded: "success",
  failed: "danger",
  cancelled: "muted",
}

export function jobTone(status: JobStatus): Tone {
  return JOB[status]
}

/** Worker queues (job.v1 Queue). */
export type Queue = "control" | "agent" | "tts" | "render" | "extract" | "io"

/** Fill per queue, for dots, swatches and bars; control is plumbing, so muted. */
export const queueTone: Record<Queue, string> = {
  control: "bg-muted",
  agent: "bg-hue-1",
  tts: "bg-hue-2",
  render: "bg-hue-3",
  extract: "bg-hue-4",
  io: "bg-hue-5",
}

/** All queues, in the order the throttle and system pages list them. */
export const QUEUE_ORDER = Object.keys(queueTone) as Queue[]

/** A job's queue fill; a queue this build does not know gets the muted tone. */
export function queueFill(queue: string): string {
  return queueTone[queue as Queue] ?? queueTone.control
}

/** The queue each jobs-page phase runs on, so its bars take that queue's hue. */
export const phaseQueue = {
  plan: "control",
  draft: "agent",
  render: "render",
  final: "render",
  publish: "io",
  extract: "extract",
  ingest: "extract",
  harvest: "io",
  seo: "agent",
  template: "agent",
  voice: "tts",
  other: "control",
} as const satisfies Record<string, Queue>

const PIPELINE_BG = [
  "bg-hue-1",
  "bg-hue-2",
  "bg-hue-3",
  "bg-hue-4",
  "bg-hue-5",
]

/**
 * A stable identity hue for a pipeline, hashed from its id (there is no colour
 * field). Ad-hoc stories, with no pipeline, get the muted tone.
 */
export function pipelineHue(id?: string | null): { bg: string; color: string } {
  if (!id)
    return { bg: "bg-muted", color: "var(--c-muted)" }
  let h = 0
  for (let i = 0; i < id.length; i++) h = (h * 31 + id.charCodeAt(i)) >>> 0
  const n = h % PIPELINE_BG.length
  return { bg: PIPELINE_BG[n], color: `var(--c-hue-${n + 1})` }
}
