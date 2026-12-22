<script lang="ts">
  import Play from "@lucide/svelte/icons/play";
  import Toggle from "../ui/Toggle.svelte";
  import { pipelines, days, draft } from "../store.svelte";
  function run(p: (typeof pipelines)[number]) {
    p.running = true;
    setTimeout(() => {
      draft(p.next, p.id === "upkeep" ? "Site fix" : p.id === "mind" ? "Video" : "Short", p.name);
      p.running = false;
    }, 1300);
  }
</script>

<div class="scroll h-full px-4 py-5 @4xl/shell:px-7">
  <h1 class="text-2xl">Pipelines</h1>
  <p class="mt-1 mb-5 text-muted">Each one drafts on its own schedule. Nothing it makes goes out without you.</p>
  <ul class="border-t border-line">
    {#each pipelines as p (p.id)}
      <li class="flex flex-wrap items-center gap-x-6 gap-y-3 border-b border-line py-5">
        <Toggle bind:checked={p.on} label="{p.name} schedule" />
        <div class="min-w-[190px] flex-1 transition-opacity {p.on ? '' : 'opacity-70'}"><h2 class="text-base">{p.name}</h2><p class="text-[13.5px] text-muted">{p.makes}. {p.source}.</p></div>
        <div class="w-[170px]">
          <div class="flex gap-1" role="img" aria-label="Runs {p.days.map((d) => days[d]).join(', ')}">
            {#each days as d, i}<span class="grid size-[21px] place-items-center rounded-full text-[11px] font-semibold transition-colors {p.days.includes(i) ? (p.on ? 'bg-corn text-navy' : 'bg-press text-muted') : 'text-muted'}">{d[0]}</span>{/each}
          </div>
          <p class="num mt-1 text-[13px] text-muted">{p.on ? `at ${p.time}` : "Paused"}</p>
        </div>
        <div class="w-[190px] text-[13.5px] @max-4xl/shell:hidden"><span class="text-muted">Next idea</span><br />{p.next}</div>
        <button class="btn btn-quiet w-[104px]" disabled={p.running} onclick={() => run(p)}>{#if p.running}<span class="spinner"></span>Starting{:else}<Play />Run now{/if}</button>
      </li>
    {/each}
  </ul>
</div>
