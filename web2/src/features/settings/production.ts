import type { ServerProduction } from "@/api/client"
import type {
  DraftEffort,
  FinalFps,
  FinalQuality,
  MediaKind,
  MediaSource,
  PreviewFps,
  PreviewQuality,
  ProductionValues,
  ReviewAt,
} from "@/features/pipelines/model"
import { m } from "@/i18n"
import type { Inherited } from "@/ui/Setting.svelte"

// Production settings by layer: the server's, the workspace's over it, a
// pipeline's or a request's over that.

/** Claude models offered for drafting; another id set through the API still shows. */
export const MODELS = [
  { value: "claude-opus-5-5", text: "Claude Opus 5.5" },
  { value: "claude-sonnet-5-5", text: "Claude Sonnet 5.5" },
  { value: "claude-haiku-5-5", text: "Claude Haiku 5.5" },
  { value: "claude-fable-5-1", text: "Claude Fable 5.1" },
]
export const EFFORTS: DraftEffort[] = ["low", "medium", "high", "xhigh", "max"]
export const QUALITIES: PreviewQuality[] = ["360p", "540p", "720p", "1080p"]
export const FINAL_QUALITIES: FinalQuality[] = ["720p", "1080p", "1440p", "2160p"]
export const PREVIEW_RATES: PreviewFps[] = [15, 24, 30]
export const FINAL_RATES: FinalFps[] = [30, 60]
export const REVIEW_POINTS: ReviewAt[] = ["video", "script"]
export const MEDIA_KINDS: MediaKind[] = ["music", "video", "photo"]
export const MEDIA_SOURCES: MediaSource[] = ["fresh", "library", "mixed"]
export const THUMBNAIL_COUNTS = [0, 1, 2, 3, 4]
export const SELF_REVIEW_ROUNDS = [0, 1, 2, 3, 4, 5]

/** The built-ins under the server: what Ekin does when no layer says. */
const BUILT_IN = { selfReview: 1, reviewAt: "video", thumbnails: 3, media: "fresh" } as const

export type Key =
  | "draftModel"
  | "draftEffort"
  | "selfReview"
  | "previewQuality"
  | "finalQuality"
  | "previewFps"
  | "finalFps"
  | "reviewAt"
  | "thumbnails"
  | MediaKey
type MediaKey = `media.${MediaKind}`

/** One resolved value: its label, the layer it comes from, and the raw value. */
export type ResolvedValue = Inherited & { raw: string | number }
/** Every production setting, resolved down to some layer. */
export type Resolved = Record<Key, ResolvedValue>

const t = m.pipelineForm.production

function modelLabel(id: string): string {
  return MODELS.find((it) => it.value === id)?.text ?? id
}

/** What "fresh" means per kind: the agent composes music and searches Pexels for stock. */
const fresh = (k: MediaKind) => m.settings.production.fresh[k]

export const label = {
  draftModel: (v: string) => modelLabel(v),
  draftEffort: (v: string) => t.efforts[v] ?? v,
  selfReview: (n: number) => (n === 0 ? m.pipelineForm.selfReview.off : m.pipelineForm.selfReview.rounds(n)),
  quality: (v: string) => v,
  fps: (n: number) => m.settings.production.fps(n),
  reviewAt: (v: string) => t.reviewPoints[v] ?? v,
  thumbnails: (n: number) => t.thumbnailCounts(n),
  media: (k: MediaKind, v: string) => (v === "fresh" ? fresh(k) : (t.mediaSources[v] ?? v)),
}

/** What the server and the built-ins give, as Settings › Production inherits it. */
export function serverResolved(server: ServerProduction | undefined): Resolved {
  const S = m.settings.layers.server
  const B = m.settings.layers.builtIn
  const s = server
  const media = (k: MediaKind): [MediaKey, ResolvedValue] => [
    `media.${k}`,
    { value: label.media(k, BUILT_IN.media), source: B, raw: BUILT_IN.media },
  ]
  return {
    draftModel: s?.draftModel
      ? { value: label.draftModel(s.draftModel), source: S, raw: s.draftModel }
      : { value: m.settings.production.claudeDefault, source: B, raw: "" },
    draftEffort: s?.draftEffort
      ? { value: label.draftEffort(s.draftEffort), source: S, raw: s.draftEffort }
      : { value: m.settings.production.claudeDefault, source: B, raw: "" },
    selfReview: { value: label.selfReview(BUILT_IN.selfReview), source: B, raw: BUILT_IN.selfReview },
    previewQuality: {
      value: s ? label.quality(`${s.previewHeight}p`) : "…",
      source: S,
      raw: s ? `${s.previewHeight}p` : "",
    },
    finalQuality: {
      value: s ? label.quality(`${s.finalHeight}p`) : "…",
      source: S,
      raw: s ? `${s.finalHeight}p` : "",
    },
    previewFps: { value: s ? label.fps(s.previewFps) : "…", source: S, raw: s?.previewFps ?? 30 },
    finalFps: { value: s ? label.fps(s.finalFps) : "…", source: S, raw: s?.finalFps ?? 30 },
    reviewAt: { value: label.reviewAt(BUILT_IN.reviewAt), source: B, raw: BUILT_IN.reviewAt },
    thumbnails: { value: label.thumbnails(BUILT_IN.thumbnails), source: B, raw: BUILT_IN.thumbnails },
    ...Object.fromEntries(MEDIA_KINDS.map(media)),
  } as Resolved
}

/** A layer's values over what it inherits: set values take `source`. */
export function layerResolved(v: ProductionValues, below: Resolved, source: string): Resolved {
  const out = { ...below }
  const put = (k: Key, raw: string | number, text: string) => {
    out[k] = { value: text, source, raw }
  }
  if (v.draftModel) put("draftModel", v.draftModel, label.draftModel(v.draftModel))
  if (v.draftEffort) put("draftEffort", v.draftEffort, label.draftEffort(v.draftEffort))
  if (v.selfReview !== null) put("selfReview", v.selfReview, label.selfReview(v.selfReview))
  if (v.previewQuality) put("previewQuality", v.previewQuality, label.quality(v.previewQuality))
  if (v.finalQuality) put("finalQuality", v.finalQuality, label.quality(v.finalQuality))
  if (v.previewFps) put("previewFps", v.previewFps, label.fps(v.previewFps))
  if (v.finalFps) put("finalFps", v.finalFps, label.fps(v.finalFps))
  if (v.reviewAt) put("reviewAt", v.reviewAt, label.reviewAt(v.reviewAt))
  if (v.thumbnails !== null) put("thumbnails", v.thumbnails, label.thumbnails(v.thumbnails))
  for (const k of MEDIA_KINDS)
    if (v.media[k]) put(`media.${k}`, v.media[k], label.media(k, v.media[k]))
  return out
}

/** How many settings a layer sets itself, out of how many it shows. */
export function countSet(v: ProductionValues, opts: { video: boolean; longVideo: boolean }) {
  const always = [v.draftModel, v.draftEffort, v.selfReview]
  const video = [v.previewQuality, v.finalQuality, v.previewFps, v.finalFps, v.reviewAt, ...MEDIA_KINDS.map((k) => v.media[k])]
  const shown = [...always, ...(opts.video ? video : []), ...(opts.longVideo ? [v.thumbnails] : [])]
  return {
    set: shown.filter((x) => x !== "" && x !== 0 && x !== null).length,
    total: shown.length,
  }
}

/** A setting's value at one layer as a select value; "" when unset. */
export function current(v: ProductionValues, k: Key): string {
  if (k.startsWith("media.")) return v.media[k.slice(6) as MediaKind]
  const x = v[k as Exclude<Key, MediaKey>]
  return x === null || x === 0 ? "" : String(x)
}

const ROW_LABELS: Record<Key, string> = {
  draftModel: t.model,
  draftEffort: t.effort,
  selfReview: m.pipelineForm.selfReview.title,
  previewQuality: t.previewQuality,
  finalQuality: t.finalQuality,
  previewFps: t.previewFps,
  finalFps: t.finalFps,
  reviewAt: t.reviewAt,
  thumbnails: t.thumbnails,
  "media.music": t.mediaKinds.music,
  "media.video": t.mediaKinds.video,
  "media.photo": t.mediaKinds.photo,
}

/** The labels of the settings that differ between two sets of values, in row order. */
export function changedLabels(a: ProductionValues, b: ProductionValues): string[] {
  return (Object.keys(ROW_LABELS) as Key[])
    .filter((k) => current(a, k) !== current(b, k))
    .map((k) => ROW_LABELS[k])
}

/** The height of a quality label ("720p" → 720); 0 when unknown. */
export function height(q: string | number): number {
  return typeof q === "string" ? parseInt(q) || 0 : 0
}
