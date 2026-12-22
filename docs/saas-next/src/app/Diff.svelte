<script lang="ts">
  import type { Piece } from "../store.svelte";
  let { lines }: { lines: NonNullable<Piece["diff"]> } = $props();
</script>

<pre class="scroll rounded-xl border border-line py-2 font-mono text-[12.5px] leading-6">{#each lines as l}<span class="block min-w-max px-3 {l.k === '+' ? 'bg-green-soft text-green' : l.k === '-' ? 'bg-red-soft text-red' : 'text-muted'}"><span class="mr-3 inline-block w-2">{l.k}</span>{l.t}</span>{/each}</pre>
