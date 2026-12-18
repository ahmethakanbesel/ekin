import {
  queryOptions,
  useMutation,
  useQueryClient,
} from "@tanstack/react-query"

import { api, call, type PostHogUpdate } from "@/api/client"
import { keys } from "./keys"

export const postHogQuery = (workspaceId: string) =>
  queryOptions({
    queryKey: keys.postHog(workspaceId),
    queryFn: ({ signal }) =>
      call(
        api.GET("/workspaces/{workspaceId}/integrations/posthog", {
          params: { path: { workspaceId } },
          signal,
        })
      ),
  })

export const conversionOverviewQuery = (workspaceId: string, days: number) =>
  queryOptions({
    queryKey: keys.conversions(workspaceId, days),
    queryFn: ({ signal }) =>
      call(
        api.GET("/workspaces/{workspaceId}/conversions", {
          params: { path: { workspaceId }, query: { days } },
          signal,
        })
      ),
  })

export const storyConversionsQuery = (workspaceId: string, storyId: string) =>
  queryOptions({
    queryKey: keys.storyConversions(workspaceId, storyId),
    queryFn: ({ signal }) =>
      call(
        api.GET("/workspaces/{workspaceId}/stories/{storyId}/conversions", {
          params: { path: { workspaceId, storyId } },
          signal,
        })
      ),
  })

function useRefresh(workspaceId: string) {
  const qc = useQueryClient()
  return () => {
    void qc.invalidateQueries({ queryKey: keys.postHog(workspaceId) })
    void qc.invalidateQueries({
      queryKey: ["workspaces", workspaceId, "conversions"],
    })
  }
}

export function useSavePostHog(workspaceId: string) {
  const refresh = useRefresh(workspaceId)
  // The key stays in the form's input; it never enters a query or mutation cache.
  return useMutation({
    mutationFn: (body: PostHogUpdate) =>
      call(
        api.PUT("/workspaces/{workspaceId}/integrations/posthog", {
          params: { path: { workspaceId } },
          body,
        })
      ),
    onSuccess: refresh,
  })
}

export function useSyncPostHog(workspaceId: string) {
  const refresh = useRefresh(workspaceId)
  return useMutation({
    mutationFn: () =>
      call(
        api.POST("/workspaces/{workspaceId}/integrations/posthog/sync", {
          params: { path: { workspaceId } },
        })
      ),
    onSuccess: refresh,
  })
}

export function useDisconnectPostHog(workspaceId: string) {
  const refresh = useRefresh(workspaceId)
  return useMutation({
    mutationFn: () =>
      call(
        api.DELETE("/workspaces/{workspaceId}/integrations/posthog", {
          params: { path: { workspaceId } },
        })
      ),
    onSuccess: refresh,
  })
}
