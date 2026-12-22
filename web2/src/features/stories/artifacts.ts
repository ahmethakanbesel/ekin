import type { Revision } from "@/api/client"
import { useQuery } from "@/lib/query"
import { artifactTextQuery, artifactUrl } from "@/queries/stories"
import { parseTimestamp } from "./model"

export type ArtifactRef = { workspaceId: string; storyId: string; deliverableId: string; revision: number }

export const fileUrl = (a: ArtifactRef, name: string, download = false) =>
  artifactUrl(a.workspaceId, a.storyId, a.deliverableId, a.revision, name, download)

/** The text of an artifact of the revision, when it has one. */
export const useArtifactText = (of: () => { a: ArtifactRef; name: string; has: boolean }) =>
  useQuery(() => {
    const { a, name, has } = of()
    return { ...artifactTextQuery(a.workspaceId, a.storyId, a.deliverableId, a.revision, name), enabled: has }
  })

/** The revision's video file: the final render once there is one, else the preview. */
export const videoFile = (r: Revision | undefined) => ["final.mp4", "preview.mp4"].find((n) => r?.artifacts.includes(n))

// ---- Scripts ----

export type Scene = { at: number; label: string; body: string }
const SCENE_HEADING = /^#{1,6}\s+(.*?)\s*(?:[·•|–—-]\s*)?\(?(\d{1,2}:\d{2}(?::\d{2})?)\)?\s*$/

/**
 * Splits a script at headings that end in a start time. Undefined unless
 * every scene has one and they run forward, so the rows never guess.
 */
export function parseScenes(text: string): { intro: string; scenes: Scene[] } | undefined {
  const intro: string[] = []
  const scenes: Scene[] = []
  let body: string[] | null = null
  for (const line of text.split(/\r?\n/)) {
    const h = SCENE_HEADING.exec(line)
    const at = h ? parseTimestamp(h[2]) : undefined
    if (h && at !== undefined) {
      body = []
      scenes.push({ at, label: h[1]!.trim(), body: "" })
      continue
    }
    // Another heading after the scenes began: not a timed script.
    if (body && /^#{1,6}\s/.test(line)) return undefined
    ;(body ?? intro).push(line)
    if (body) scenes.at(-1)!.body = body.join("\n").trim()
  }
  if (!scenes.length || scenes.some((s, i) => i > 0 && s.at <= scenes[i - 1]!.at)) return undefined
  // The script's own title repeats the story's.
  return { intro: intro.join("\n").replace(/^\s*#\s+.*$/m, "").trim(), scenes }
}
/** The scene that holds `t`: the last one starting at or before it. */
export const sceneAt = (scenes: Scene[], t: number) => scenes.findLastIndex((s) => s.at <= t)

// ---- metadata.json ----

export type Metadata = { title?: string; description?: string; tags: string[]; chapters: { at: number; title: string }[] }
const str = (v: unknown) => (typeof v === "string" && v.trim() ? v : undefined)
export function parseMetadata(text: string | undefined): Metadata | undefined {
  let raw: unknown
  try {
    raw = JSON.parse(text ?? "")
  } catch {
    return undefined
  }
  if (typeof raw !== "object" || raw === null) return undefined
  const r = raw as Record<string, unknown>
  const chapters: Metadata["chapters"] = []
  for (const c of Array.isArray(r.chapters) ? r.chapters : []) {
    const at = parseTimestamp(c?.at)
    const title = str(c?.title)
    if (at !== undefined && title) chapters.push({ at, title })
  }
  return { title: str(r.title), description: str(r.description), tags: Array.isArray(r.tags) ? r.tags.filter((t) => typeof t === "string") : [], chapters }
}

// ---- article.md frontmatter, for reading ----

export type Frontmatter = Record<string, string | string[]>
const unquote = (v: string) => (v.length >= 2 && ((v.startsWith('"') && v.endsWith('"')) || (v.startsWith("'") && v.endsWith("'"))) ? v.slice(1, -1).replace(/\\"/g, '"') : v)

/** Splits a leading YAML block off a Markdown document. Only the flat shapes the agent writes are understood. */
export function splitFrontmatter(text: string): { data: Frontmatter; body: string } {
  const src = text.replace(/^\uFEFF/, "")
  const match = /^---[ \t]*\r?\n([\s\S]*?)\r?\n---[ \t]*(?:\r?\n|$)/.exec(src)
  if (!match) return { data: {}, body: src }
  const data: Frontmatter = {}
  let listKey: string | undefined
  for (const raw of match[1]!.split(/\r?\n/)) {
    const line = raw.trimEnd()
    if (!line.trim() || line.trim().startsWith("#")) continue
    const item = /^\s*-\s+(.*)$/.exec(line)
    if (item && listKey) {
      data[listKey] = [...(data[listKey] as string[]), unquote(item[1]!)]
      continue
    }
    const pair = /^([A-Za-z0-9_-]+)\s*:\s*(.*)$/.exec(line)
    if (!pair) continue
    const [, key, value] = pair as unknown as [string, string, string]
    listKey = undefined
    if (value === "") {
      listKey = key
      data[key] = []
    } else if (value.startsWith("[") && value.endsWith("]")) data[key] = value.slice(1, -1).split(",").map((v) => unquote(v.trim())).filter(Boolean)
    else data[key] = unquote(value)
  }
  return { data, body: src.slice(match[0].length) }
}
export const fmText = (d: Frontmatter, k: string) => (Array.isArray(d[k]) ? d[k].join(", ") : d[k]) || undefined
export const fmList = (d: Frontmatter, k: string) => {
  const v = d[k]
  return v === undefined ? [] : Array.isArray(v) ? v : v.split(",").map((s) => s.trim()).filter(Boolean)
}

/** Server messages are lower-case fragments; show them as sentences. */
export function sentence(s: string): string {
  const t = s.trim()
  if (!t) return t
  const first = t[0]!.toUpperCase() + t.slice(1)
  return /[.!?…)]$/.test(first) ? first : `${first}.`
}
