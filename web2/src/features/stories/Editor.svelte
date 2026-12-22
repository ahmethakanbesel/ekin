<script lang="ts">
  import type { Deliverable, Story } from "@/api/client"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { deliverableContentQuery } from "@/queries/stories"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import EditorForm from "./EditorForm.svelte"
  /** Edits a draft in review in place: an article's frontmatter and body, or a video's narration and metadata. */
  let { workspaceId, story, deliverable: d, onclose, ondirty }: { workspaceId: string; story: Story; deliverable: Deliverable; onclose: () => void; ondirty: (dirty: boolean) => void } = $props()
  const content = useQuery(() => deliverableContentQuery(workspaceId, story.id, d.id))
</script>

<div class="mx-auto w-full max-w-[60rem] pb-10">
  {#if content.isPending}<Skel rows={4} />
  {:else if content.isError}<Failed error={content.error} retry={() => content.refetch()} /><button class="btn btn-quiet mt-3" onclick={onclose}>{m.common.cancel}</button>
  {:else}{#key content.dataUpdatedAt}<EditorForm {workspaceId} {story} {d} content={content.data} {onclose} {ondirty} onreload={() => content.refetch()} />{/key}{/if}
</div>
