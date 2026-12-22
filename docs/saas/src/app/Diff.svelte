<script lang="ts">
  import type { Piece } from "../data.svelte";
  let { piece }: { piece: Piece } = $props();
</script>

<div class="overflow-hidden rounded-2xl border border-line bg-surface">
  <div class="border-b border-line bg-ground px-4 py-2.5 text-[13px] font-semibold">{piece.file}</div>
  <div class="overflow-x-auto py-2 font-mono text-[13px] leading-6">
    {#each piece.diff ?? [] as l}
      <div class={["flex min-w-max px-4", l.kind === "add" && "bg-green-soft text-[#07522f]", l.kind === "del" && "bg-red-soft text-[#86180f]"]}>
        <span class="w-6 shrink-0 select-none" aria-label={l.kind === "add" ? "Added" : l.kind === "del" ? "Removed" : undefined}>{l.kind === "add" ? "+" : l.kind === "del" ? "−" : ""}</span><span class="whitespace-pre">{l.text}</span>
      </div>
    {/each}
  </div>
</div>
