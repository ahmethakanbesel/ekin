import { useWorkspace } from "@/features/workspaces/context"
import { useQuery } from "@/lib/query"
import { openSeoStatusQuery, seoProfileQuery } from "@/queries/seo"

/**
 * What a refresh would do. Only managers may read the OpenSEO connection, so
 * for others `direct` is unknown and the estimate comes from the profile.
 */
export function useRefreshPlan() {
  const w = useWorkspace()
  const profile = useQuery(() => seoProfileQuery(w.id))
  const status = useQuery(() => ({ ...openSeoStatusQuery(w.id), enabled: w.canManage }))
  const direct = $derived(w.canManage && status.data ? status.data.configured && !status.data.error : undefined)
  const credits = $derived(direct === false ? undefined : profile.data?.estimatedCredits || undefined)
  return {
    get profile() { return profile.data },
    get direct() { return direct },
    get credits() { return credits },
  }
}
