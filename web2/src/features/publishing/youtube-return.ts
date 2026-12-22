import { useQueryClient } from "@/lib/query"
import { m } from "@/i18n"
import { go, route } from "@/lib/router.svelte"
import { toast } from "@/lib/toast.svelte"
import { keys } from "@/queries/keys"

/**
 * Google's consent screens send the browser back with ?youtube=connected or
 * ?searchconsole=error&reason=… (on "/" when the server lost track of the
 * workspace). Says so once, then drops it from the address.
 */
export function announceReturn(workspaceId?: string) {
  const qc = useQueryClient()
  const { youtube, searchconsole, reason } = route.search
  const outcome = youtube ?? searchconsole
  if (outcome !== "connected" && outcome !== "error") return
  const text = youtube ? m.youtube : m.searchConsole
  if (outcome === "connected") {
    toast.success(text.returnConnected)
    if (workspaceId) void qc.invalidateQueries({ queryKey: youtube ? keys.integrations(workspaceId) : keys.searchConsole(workspaceId) })
  } else {
    toast.error(text.returnError, { description: typeof reason === "string" ? reason.slice(0, 300) : undefined })
  }
  queueMicrotask(() => void go(route.path, { replace: true }))
}
