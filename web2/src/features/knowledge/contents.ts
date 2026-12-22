import type { Document, DocumentSection } from "@/api/client"
import { useQuery } from "@/lib/query"
import { documentContentsQuery } from "@/queries/documents"

/** The chapters and sections of a document; empty until it is ready, or when it has none. */
export function useContents(workspaceId: string, doc: () => Document | undefined) {
  const query = useQuery(() => ({ ...documentContentsQuery(workspaceId, doc() ?? { id: "", updatedAt: "" }), enabled: doc()?.status === "ready" }))
  return () => query.data ?? []
}

/** The sections a page is in, outermost first. */
export function sectionsAt(sections: DocumentSection[], page: number): DocumentSection[] {
  const trail: DocumentSection[] = []
  for (const s of sections) {
    if (page < s.fromPage || page > s.toPage) continue
    while (trail.length > 0 && trail[trail.length - 1]!.level >= s.level) trail.pop()
    trail.push(s)
  }
  return trail
}

/** Each section's parent (by index, -1 at the top) and whether it has sections of its own. */
export function sectionTree(sections: DocumentSection[]) {
  const parent: number[] = []
  const hasChildren = sections.map(() => false)
  const open: number[] = []
  sections.forEach((s, i) => {
    while (open.length > 0 && sections[open[open.length - 1]!]!.level >= s.level) open.pop()
    const p = open.length > 0 ? open[open.length - 1]! : -1
    parent.push(p)
    if (p >= 0) hasChildren[p] = true
    open.push(i)
  })
  return { parent, hasChildren }
}

/** The section that covers exactly this range. */
export const sectionFor = (sections: DocumentSection[], from: number | undefined, to: number | undefined) => sections.find((s) => s.fromPage === from && s.toPage === to)
