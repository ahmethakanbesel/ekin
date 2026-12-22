<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { siteQuery } from "@/queries/site"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import SiteForm from "./SiteForm.svelte"
  const w = useWorkspace()
  const query = useQuery(() => siteQuery(w.id))
</script>

<Panel title={m.site.card.title} description={m.site.card.description}>
  {#if query.isPending}<Skel rows={4} />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else}{#key JSON.stringify(query.data.site ?? null)}<SiteForm overview={query.data} />{/key}{/if}
</Panel>
