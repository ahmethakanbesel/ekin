import type { HostProfile } from "@/api/client"
import { m } from "@/i18n"
import type { Errors } from "@/lib/form.svelte"
import { QUEUE_ORDER, type Queue } from "@/lib/tones"

const DEFAULT_HEAVY: Queue[] = ["agent", "tts", "render"]

export function hostValues(p: HostProfile) {
  return {
    concurrency: Object.fromEntries(QUEUE_ORDER.map((q) => [q, p.concurrency[q] ?? 0])) as Record<Queue, number>,
    heavyExclusive: p.heavyExclusive,
    heavyQueues: (p.heavyQueues ?? DEFAULT_HEAVY) as Queue[],
    paused: p.paused,
    cooldownSeconds: String(p.cooldownSeconds),
    cpuLimit: p.cpuLimit,
    nice: p.nice ?? 0,
    renderDuty: String(p.renderDuty),
    renderChunks: String(p.renderChunks),
    previewScale: String(p.previewScale),
    finalScale: String(p.finalScale),
    previewFps: String(p.previewFps ?? 30),
    finalFps: String(p.finalFps ?? 30),
  }
}
export type HostValues = ReturnType<typeof hostValues>

export function toHost(base: HostProfile, v: HostValues): HostProfile {
  return {
    name: base.name,
    concurrency: { ...base.concurrency, ...v.concurrency },
    heavyExclusive: v.heavyExclusive,
    heavyQueues: v.heavyQueues,
    paused: v.paused,
    cooldownSeconds: Number(v.cooldownSeconds),
    cpuLimit: v.cpuLimit,
    nice: v.nice,
    renderDuty: Number(v.renderDuty),
    renderChunks: Number(v.renderChunks),
    previewScale: Number(v.previewScale),
    finalScale: Number(v.finalScale),
    previewFps: Number(v.previewFps) as HostProfile["previewFps"],
    finalFps: Number(v.finalFps) as HostProfile["finalFps"],
  }
}

const t = m.system
const whole = (s: string, min: number, max: number) => (/^\d+$/.test(s.trim()) && +s >= min && +s <= max ? undefined : t.wholeRange(min, max))
const number = (s: string, min: number, max: number) => (/^\d*\.?\d+$/.test(s.trim()) && +s >= min && +s <= max ? undefined : t.range(min, max))
const scale = (hint: string, v: string) => (Number(v) > 0 ? `${hint} ${t.scaleHeight(Math.round(Number(v) * 1080))}` : hint)

export const validateHost = (v: HostValues): Errors => ({
  cooldownSeconds: v.heavyExclusive ? whole(v.cooldownSeconds, 0, 3600) : undefined,
  renderDuty: number(v.renderDuty, 0.05, 1),
  renderChunks: whole(v.renderChunks, 1, 16),
  previewScale: number(v.previewScale, 0.25, 1),
  finalScale: number(v.finalScale, 0.25, 2),
})

export const RENDER_FIELDS = [
  { name: "renderDuty", label: t.renderDuty, hint: () => t.renderDutyHint, step: 0.05 },
  { name: "renderChunks", label: t.renderChunks, hint: () => t.renderChunksHint, step: 1 },
  { name: "previewScale", label: t.previewScale, hint: (v: string) => scale(t.previewScaleHint, v), step: 0.05 },
  { name: "finalScale", label: t.finalScale, hint: (v: string) => scale(t.finalScaleHint, v), step: 0.05 },
] as const
