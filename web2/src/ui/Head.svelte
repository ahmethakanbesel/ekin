<script lang="ts">
  import type { Snippet } from "svelte"
  let { title, description, actions }: { title: string; description?: string; actions?: Snippet } = $props()
</script>

<header class="mb-7 flex items-end justify-between max-md:flex-wrap gap-x-8 gap-y-4">
  <div class="min-w-0">
    <h1 class="text-[1.75rem] leading-tight outline-none" tabindex="-1">{title}</h1>
    {#if description}<p class="mt-1.5 max-w-[46rem] text-muted">{description}</p>{/if}
  </div>
  {#if actions}<div class="flex items-center gap-2 max-md:flex-wrap md:shrink-0">{@render actions()}</div>{/if}
</header>
