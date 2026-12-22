export type Tone = "ok" | "bad" | "plain"
export interface Toast {
  id: string
  text: string
  tone: Tone
  description?: string
  action?: { label: string; onClick: () => void }
}
export const toasts = $state<Toast[]>([])
const timers = new Map<string, number>()
let seq = 0
type Options = { id?: string; description?: string; action?: Toast["action"]; duration?: number }

function show(tone: Tone, text: string, o: Options = {}) {
  const id = o.id ?? `t${++seq}`
  const next: Toast = { id, text, tone, description: o.description, action: o.action }
  const i = toasts.findIndex((t) => t.id === id)
  if (i >= 0) toasts[i] = next
  else toasts.push(next)
  if (toasts.length > 4) dismiss(toasts[0]!.id)
  clearTimeout(timers.get(id))
  const ms = o.duration ?? (tone === "bad" ? 9000 : 5000)
  if (Number.isFinite(ms)) timers.set(id, window.setTimeout(() => dismiss(id), ms))
  return id
}
function dismiss(id: string) {
  clearTimeout(timers.get(id))
  timers.delete(id)
  const i = toasts.findIndex((t) => t.id === id)
  if (i >= 0) toasts.splice(i, 1)
}
export const toast = Object.assign((text: string, o?: Options) => show("plain", text, o), {
  success: (text: string, o?: Options) => show("ok", text, o),
  error: (text: string, o?: Options) => show("bad", text, o),
  dismiss,
})
