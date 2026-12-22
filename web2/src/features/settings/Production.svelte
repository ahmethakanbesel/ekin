<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { useQuery } from "@/lib/query"
  import { workspaceProductionQuery } from "@/queries/production"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import ProductionForm from "./ProductionForm.svelte"
  const w = useWorkspace()
  const query = useQuery(() => workspaceProductionQuery(w.id))
</script>

{#if query.isPending}<Skel rows={7} />
{:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
{:else}{#key JSON.stringify([query.data.defaults, query.data.selfReviewRounds, query.data.templateId])}<ProductionForm stored={query.data} readOnly={!w.canManage} />{/key}{/if}
