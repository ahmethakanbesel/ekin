<script lang="ts">
  import type { Component, Snippet } from "svelte"
  let { title, body, icon: Icon, children }: { title: string; body?: string; icon?: Component<{ class?: string }>; children?: Snippet } = $props()
</script>

<div class="grid justify-items-center px-6 py-16 text-center">
  {#if Icon}<span class="mb-4 text-muted [&_svg]:size-7!"><Icon /></span>{/if}
  <h2 class="text-lg">{title}</h2>
  {#if body}<p class="mt-1.5 max-w-[30rem] text-muted">{body}</p>{/if}
  {#if children}<div class="mt-5 flex flex-wrap justify-center gap-2">{@render children()}</div>{/if}
</div>
