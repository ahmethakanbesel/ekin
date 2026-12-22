<script lang="ts">
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  /** The foot of a paged list: loads the next page, and is gone once the last one is in. */
  let { query }: { query: { hasNextPage: boolean; isFetchingNextPage: boolean; isPlaceholderData: boolean; isFetchNextPageError: boolean; error: unknown; fetchNextPage: () => Promise<unknown> } } = $props()
</script>

{#if query.hasNextPage && !query.isPlaceholderData}
  <div class="mt-5 grid justify-items-center gap-2">
    <button class="btn btn-quiet" disabled={query.isFetchingNextPage} onclick={() => void query.fetchNextPage()}>{#if query.isFetchingNextPage}<span class="spinner"></span>{/if}{query.isFetchingNextPage ? m.common.loadingMore : m.common.loadMore}</button>
    {#if query.isFetchNextPageError && !query.isFetchingNextPage}<p class="text-sm text-red" role="alert">{errorMessage(query.error)}</p>{/if}
  </div>
{/if}
