<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { useQuery } from "@/lib/query"
  import { integrationsQuery } from "@/queries/integrations"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Blog from "./Blog.svelte"
  import SearchConsole from "./SearchConsole.svelte"
  import YouTube from "./YouTube.svelte"
  const w = useWorkspace()
  const query = useQuery(() => integrationsQuery(w.id))
</script>

{#if query.isPending}<Skel rows={5} />
{:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
{:else}
  <YouTube youtube={query.data.youtube} />
  {#key JSON.stringify(query.data.blog ?? null)}<Blog blog={query.data.blog} />{/key}
  <SearchConsole />
{/if}
