<script lang="ts">
  import { flip } from "svelte/animate";
  import { fly, scale } from "svelte/transition";
  import { backOut, cubicOut } from "svelte/easing";
  import { dismiss, ms, toasts } from "../store.svelte";
</script>

<div class="pointer-events-none fixed inset-x-0 bottom-20 z-70 flex flex-col items-center gap-2 px-4 md:bottom-6" role="status" aria-live="polite">
  {#each toasts as t (t.id)}
    <div
      class="pointer-events-auto flex max-w-full items-center gap-3 rounded-xl bg-ink py-2.5 pr-2.5 pl-4 text-sm font-medium text-white shadow-float"
      in:fly={{ y: 24, duration: ms(420), easing: backOut }}
      out:scale={{ start: 0.96, duration: ms(150) }}
      animate:flip={{ duration: ms(320), easing: cubicOut }}
    >
      <span class="truncate">{t.text}</span>
      {#if t.undo}
        <button
          class="btn !h-7 bg-white/14 !px-2.5 !text-[13px] hover:bg-white/24"
          onclick={() => {
            t.undo?.();
            dismiss(t.id);
          }}>Undo</button
        >
      {:else}<span class="w-1.5"></span>{/if}
    </div>
  {/each}
</div>
