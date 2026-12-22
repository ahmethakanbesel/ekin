import type { Story } from "@/api/client"

// The order of the drafts being gone through. It is set when a sitting starts
// and keeps the stories already decided, so "3 of 7" stays true and going back
// works. New drafts join at the end.
let order = $state.raw<{ ws: string; ids: string[] } | null>(null)

export function joinSitting(ws: string, currentId: string, waiting: Story[] | undefined) {
  if (!waiting) return
  if (order?.ws !== ws || !order.ids.includes(currentId)) {
    order = waiting.some((s) => s.id === currentId) ? { ws, ids: waiting.map((s) => s.id) } : null
    return
  }
  const have = order.ids
  const added = waiting.filter((s) => !have.includes(s.id)).map((s) => s.id)
  if (added.length) order = { ws, ids: [...have, ...added] }
}
/** The stories of the sitting `currentId` belongs to; null outside one. */
export const sittingOf = (ws: string, currentId: string) => (order?.ws === ws && order.ids.includes(currentId) ? order.ids : null)
