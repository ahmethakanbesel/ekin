<script lang="ts">
  import { api } from "@/api/client"
  import { call } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { keys } from "@/queries/keys"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import WalletForm from "./WalletForm.svelte"
  const w = useWorkspace()
  const status = useQuery(() => ({ queryKey: keys.wallet(w.id), queryFn: ({ signal }: { signal: AbortSignal }) => call(api.GET("/workspaces/{workspaceId}/seo/o11", { params: { path: { workspaceId: w.id } }, signal })) }))
</script>

<Panel title={m.wallet.title} description={m.wallet.hint}>
  {#if status.isPending}<Skel rows={3} />
  {:else if status.isError}<Failed error={status.error} retry={() => status.refetch()} />
  {:else}{#key status.data.revision}<WalletForm data={status.data} />{/key}{/if}
</Panel>
