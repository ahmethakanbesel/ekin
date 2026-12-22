<script lang="ts">
  import type { Piece } from "../data.svelte";
  let { piece }: { piece: Piece } = $props();
</script>

<div class="overflow-hidden rounded-[0_28px_0_0] bg-surface">
  <div class="bg-soil px-4 py-2.5 font-semibold text-white">{piece.file}</div>
  <div class="overflow-x-auto py-2 font-mono text-[13px] leading-6">
    {#each piece.diff ?? [] as l}
      <div class={["flex min-w-max px-4", l.kind === "add" && "bg-leaf", l.kind === "del" && "bg-red-soft text-red"]}>
        <span class="w-6 shrink-0 select-none" aria-label={l.kind === "add" ? "Added" : l.kind === "del" ? "Removed" : undefined}>{l.kind === "add" ? "+" : l.kind === "del" ? "−" : ""}</span><span class="whitespace-pre">{l.text}</span>
      </div>
    {/each}
  </div>
</div>
