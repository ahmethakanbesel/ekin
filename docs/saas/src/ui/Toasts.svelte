<script lang="ts">
  import { dismiss, toasts } from "../store.svelte";
</script>

<div class="pointer-events-none fixed right-4 bottom-20 z-70 flex flex-col items-end gap-1.5 md:right-6 md:bottom-6" role="status" aria-live="polite">
  {#each toasts as t (t.id)}
    <div class="toast pointer-events-auto flex max-w-[calc(100vw-32px)] items-center gap-4 border-2 border-soil bg-sky py-1.5 pr-1.5 pl-4 font-semibold text-ink">
      <span class="truncate py-2">{t.text}</span>
      {#if t.undo}
        <button
          class="btn btn-soil"
          onclick={() => {
            t.undo?.();
            dismiss(t.id);
          }}>Undo</button
        >
      {:else}<span class="w-1"></span>{/if}
    </div>
  {/each}
</div>

<style>
  .toast {
    border-radius: 0 20px 0 0;
    animation: grow 0.45s var(--grow);
  }
</style>
