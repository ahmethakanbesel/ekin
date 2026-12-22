<script lang="ts">
  import Answer from "./Answer.svelte";
  import { models, prompts, draft, toast } from "../store.svelte";
  let q = $state(0);
  let m = $state(1);
  const missing = $derived(prompts[q]!.rank[m] === 0);
  function cover() {
    draft(prompts[q]!.ask, "Article", "AI answers");
    toast("Ekin is drafting an article for this question");
  }
</script>

<div class="scroll h-full px-4 py-5 @4xl/shell:px-7">
  <h1 class="text-2xl">AI answers</h1>
  <p class="mt-1 mb-6 text-muted">Where each model names Northwind when a buyer asks. Pick a cell to read the answer.</p>
  <div class="grid items-start gap-6 @5xl/shell:grid-cols-[1.35fr_1fr]">
    <div class="scroll">
      <table class="w-full min-w-[480px] border-separate border-spacing-1 text-left">
        <thead><tr class="text-[13px] text-muted"><th class="pb-1 font-normal">Question</th>{#each models as name}<th class="w-[78px] pb-1 text-center font-normal">{name}</th>{/each}</tr></thead>
        <tbody>
          {#each prompts as p, i}
            <tr>
              <th scope="row" class="pr-3 text-[14px] leading-snug font-medium">{p.ask}</th>
              {#each p.rank as r, j}
                <td><button class="cell r{r}" aria-pressed={q === i && m === j} aria-label="{models[j]}, {r ? `named number ${r}` : 'not named'}" onclick={() => { q = i; m = j; }}>{r || "–"}</button></td>
              {/each}
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <div class="panel p-5">
      <Answer {q} {m} />
      {#if missing}<button class="btn btn-corn mt-4" onclick={cover}>Draft an article for this question</button>{/if}
    </div>
  </div>
</div>

<style>
  .cell {
    width: 100%;
    height: 46px;
    border-radius: 9px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    transition: scale var(--move) var(--spring);
  }
  .cell:hover {
    scale: 1.05;
  }
  .cell:active {
    scale: var(--press);
  }
  .cell[aria-pressed="true"] {
    outline: 2px solid var(--c-ink);
    outline-offset: 1px;
  }
  .r1 {
    background: var(--c-corn);
    color: #0a1936;
  }
  .r2 {
    background: color-mix(in oklab, var(--c-corn) 62%, var(--c-surface));
    color: light-dark(#0a1936, #fff);
  }
  .r3 {
    background: color-mix(in oklab, var(--c-corn) 32%, var(--c-surface));
  }
  .r0 {
    background: var(--c-fill);
    color: var(--c-muted);
  }
</style>
