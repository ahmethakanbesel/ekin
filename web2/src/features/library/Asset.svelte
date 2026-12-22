<script lang="ts">
  import { untrack } from "svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { libraryAssetQuery } from "@/queries/library"
  import Dialog from "@/ui/Dialog.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import AssetBody from "./AssetBody.svelte"
  /** One asset, in a sheet at the side of the library. */
  let { id, onclose }: { id: string | undefined; onclose: () => void } = $props()
  const w = useWorkspace()
  const kept = useRetained(() => id)
  const asset = useQuery(() => ({ ...libraryAssetQuery(w.id, kept.current ?? ""), enabled: !!id }))
  const a = $derived(asset.data)
  let holding = $state(untrack(() => false))
</script>

<Dialog open={!!id} {onclose} side hold={holding} title={a?.title ?? m.library.title} description={a ? m.library.sheet.description(m.library.kind[a.kind], m.library.origin[a.origin]) : undefined}>
  {#if a}{#key `${a.id}-${a.updatedAt}`}<AssetBody asset={a} {onclose} ondirty={(d) => (holding = d)} />{/key}
  {:else if asset.isError}<Failed error={asset.error} retry={() => asset.refetch()} />
  {:else}<Skel />{/if}
</Dialog>
