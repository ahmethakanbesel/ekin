<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { postHogQuery } from "@/queries/conversions"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import PostHogForm from "./PostHogForm.svelte"
  const w = useWorkspace()
  const query = useQuery(() => postHogQuery(w.id))
</script>

<Panel title={m.posthog.title} description={m.posthog.hint}>
  {#if query.isPending}<Skel rows={3} />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else}{#key JSON.stringify([query.data.connected, query.data.projectId, query.data.region, query.data.goals])}<PostHogForm data={query.data} />{/key}{/if}
</Panel>
