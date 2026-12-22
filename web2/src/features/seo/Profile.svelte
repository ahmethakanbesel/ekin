<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { openSeoStatusQuery, seoProfileQuery } from "@/queries/seo"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import ProfileForm from "./ProfileForm.svelte"
  const w = useWorkspace()
  const query = useQuery(() => seoProfileQuery(w.id))
  const status = useQuery(() => ({ ...openSeoStatusQuery(w.id), enabled: w.canManage }))
</script>

<Panel title={m.seo.profileTitle} description={m.seo.profileDescription}>
  {#if query.isPending || (w.canManage && status.isPending)}<Skel rows={5} />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else}{#key JSON.stringify(query.data)}<ProfileForm profile={query.data} status={status.data} />{/key}{/if}
</Panel>
