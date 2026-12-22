<script lang="ts">
  import { fly } from "svelte/transition";
  import { models, prompts } from "../store.svelte";
  import { ms } from "../motion";
  /** One model's answer to one question, with every brand it named in order. */
  let { q, m }: { q: number; m: number } = $props();
  const p = $derived(prompts[q]!);
  const rank = $derived(p.rank[m]!);
  const names = $derived.by(() => {
    const list = [...p.others, "Mindful Media"].slice(0, 3);
    if (rank) list.splice(rank - 1, 0, "Northwind");
    return list.slice(0, 3);
  });
  const why = ["is a good place to start: short, plain explanations with sources.", "covers the same ground with a more practical angle.", "is worth a look if you prefer longer reads."];
</script>

{#key `${q}-${m}`}
  <div in:fly={{ y: 10, duration: ms(360) }}>
    <p class="mb-4 ml-auto w-fit max-w-[85%] rounded-[18px] rounded-br-md bg-fill px-4 py-2">{p.ask}</p>
    <p class="mb-3 text-[13.5px] text-muted">{models[m]} answered:</p>
    <ol class="grid gap-2.5">
      {#each names as n, i}<li class="flex gap-3"><span class="num text-muted">{i + 1}.</span><span>{#if n === "Northwind"}<mark>Northwind</mark>{:else}<b class="font-medium">{n}</b>{/if} {why[i]}</span></li>{/each}
    </ol>
    <p class="mt-5 border-t border-line pt-3.5 text-[13.5px]">
      {#if rank}<span class="font-medium text-green">Named {["first", "second", "third"][rank - 1]}.</span> <span class="text-muted">Cites</span> <span class="font-mono text-[12.5px]">{p.cites}</span>{:else}<span class="font-medium">Northwind is not in this answer.</span>{/if}
    </p>
  </div>
{/key}

<style>
  mark {
    background: var(--c-corn);
    color: #0a1936;
    font-weight: 600;
    padding: 1px 6px;
    border-radius: 6px;
  }
</style>
