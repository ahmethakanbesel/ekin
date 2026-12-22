<script lang="ts">
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import Skel from "@/ui/Skel.svelte"
  let { query }: { query: { isPending: boolean; isError: boolean; error: unknown } } = $props()
</script>

{#if query.isError}<p class="text-red">{m.preview.loadFailed} {errorMessage(query.error)}</p>{:else if query.isPending}<Skel rows={3} h="1.1rem" />{/if}
