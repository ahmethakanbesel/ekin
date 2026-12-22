<script lang="ts">
  import Answer from "../app/Answer.svelte";
  import Segmented from "../ui/Segmented.svelte";
  import { models, prompts } from "../store.svelte";
  let m = $state("0");
  let q = $state(0);
</script>

<section id="answers" class="wrap grid items-start gap-x-16 gap-y-10 py-24 md:py-36 lg:grid-cols-[1.15fr_1fr]">
  <div class="panel order-2 min-w-0 rounded-[20px] p-5 shadow-card md:p-7 lg:order-1">
    <div class="scroll mb-6 -mx-1 px-1"><Segmented bind:value={m} items={models.map((text, i) => ({ id: String(i), text }))} name="Model" /></div>
    <div class="min-h-[318px]"><Answer {q} m={Number(m)} /></div>
  </div>
  <div class="order-1 lg:order-2 lg:pt-4">
    <h2 class="headline">Know what AI says when buyers ask.</h2>
    <p class="lede mt-5 mb-8">Ekin puts your buyers’ questions to each model on a schedule. Where you are missing, it can draft the article that answers.</p>
    <ul class="border-t border-line">
      {#each prompts.slice(0, 4) as p, i}
        {const n = $derived(p.rank.filter(Boolean).length)}
        <li class="border-b border-line"><button class="ask flex w-full items-center justify-between gap-4 py-3.5 text-left text-[16px]" aria-pressed={q === i} onclick={() => (q = i)}><span>{p.ask}</span><span class="flex gap-1" role="img" aria-label="Named by {n} of 4 models">{#each p.rank as r}<i class={r ? "bg-corn" : "bg-press"}></i>{/each}</span></button></li>
      {/each}
    </ul>
  </div>
</section>

<style>
  .ask {
    color: var(--c-muted);
    transition: color 0.2s;
  }
  .ask span:first-child {
    transition: translate var(--move) var(--spring);
  }
  .ask:hover,
  .ask[aria-pressed="true"] {
    color: var(--c-ink);
  }
  .ask[aria-pressed="true"] {
    font-weight: 550;
  }
  .ask:hover span:first-child {
    translate: 4px 0;
  }
  i {
    width: 9px;
    height: 18px;
    border-radius: 3px;
  }
</style>
