<script lang="ts">
  import { clock, type Piece } from "../data.svelte";
  let { piece }: { piece: Piece } = $props();
</script>

<span class="whitespace-nowrap">{piece.kind}{#if piece.seconds}&nbsp;<span class="tabular-nums">{clock(piece.seconds)}</span>{/if}</span>
