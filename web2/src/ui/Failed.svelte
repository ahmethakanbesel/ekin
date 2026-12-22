<script lang="ts">
  import Banner from "./Banner.svelte"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  let { error, retry }: { error: unknown; retry?: () => unknown } = $props()
</script>

<Banner title={m.errors.loadFailed}>
  {errorMessage(error)}
  {#snippet action()}{#if retry}<button class="btn btn-sm btn-quiet" onclick={() => retry()}>{m.common.retry}</button>{/if}{/snippet}
</Banner>
