<script lang="ts">
  import { fly, fade } from "svelte/transition";
  import { flip } from "svelte/animate";
  import { ms } from "../motion";
  import { toasts, dismiss } from "../store.svelte";
</script>

<div class="pointer-events-none fixed inset-x-0 bottom-22 z-[90] grid justify-items-center gap-2 px-4" role="status">
  {#each toasts as t (t.id)}
    <div class="pointer-events-auto flex min-h-11 max-w-full items-center gap-3 rounded-full bg-[#161412] py-1.5 pr-2 pl-4.5 text-sm text-white shadow-float dark-edge" in:fly={{ y: 28, duration: ms(380) }} out:fade={{ duration: 140 }} animate:flip={{ duration: ms(320) }}>
      <span class="min-w-0 truncate pr-2">{t.text}</span>
      {#if t.action}<button class="-ml-2 h-8 rounded-full bg-white/15 px-3 font-medium transition-colors hover:bg-white/25 focus-visible:outline-white" onclick={() => { t.run?.(); dismiss(t.id); }}>{t.action}</button>{/if}
    </div>
  {/each}
</div>

<style>
  .dark-edge {
    border: 1px solid rgb(255 255 255 / 0.12);
  }
</style>
