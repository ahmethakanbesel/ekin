<script lang="ts">
  import Week from "./Week.svelte";
  import { pipelines } from "../data.svelte";
</script>

<div class="page">
  <h1 class="t1">Pipelines</h1>
  <p class="mt-1 mb-6 text-muted">What Ekin drafts, and when. Pausing keeps everything already drafted.</p>
  <div class="overflow-hidden rounded-[0_40px_0_0] bg-surface"><Week /></div>
  <h2 class="t2 mt-10 mb-3">Up next</h2>
  <ul class="divide-y divide-line">
    {#each pipelines.filter((p) => p.on) as p (p.id)}
      <li class="flex flex-wrap justify-between gap-x-6 py-3"><span class="font-bold">{p.next}</span><span class="text-muted">{p.name}, {p.when.toLowerCase().replace(/monday|tuesday|wednesday|thursday/g, (d) => d[0]!.toUpperCase() + d.slice(1))}</span></li>
    {:else}
      <li class="py-3 text-muted">Every pipeline is paused. Turn one on and its next piece shows here.</li>
    {/each}
  </ul>
</div>
