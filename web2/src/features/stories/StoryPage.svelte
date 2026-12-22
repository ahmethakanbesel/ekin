<script lang="ts">
  import { isApiError, type Story } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { storyQuery, storyWindowQuery } from "@/queries/stories"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { TAB_STATUSES } from "./model"
  import Review from "./Review.svelte"
  let { storyId }: { storyId: string } = $props()
  const w = useWorkspace()
  const review = useQuery(() => storyWindowQuery(w.id, TAB_STATUSES.review))
  const story = useQuery(() => ({ ...storyQuery(w.id, storyId), placeholderData: (): Story | undefined => review.data?.stories.find((s) => s.id === storyId) }))
  const missing = $derived(isApiError(story.error) && (story.error.status === 404 || story.error.status === 400))
</script>

{#if story.data?.deliverables.length}<Review story={story.data} waiting={review.data?.stories} />
{:else}
  <div class="page">
    {#if story.isPending}<Skel rows={4} h="6rem" />
    {:else if story.data || missing}<Empty title={story.data ? m.story.noDeliverables : m.story.notFound}><a class="btn btn-quiet" href={w.href("stories")}>{m.feed.backToReview}</a></Empty>
    {:else}<Failed error={story.error} retry={() => story.refetch()} />{/if}
  </div>
{/if}
