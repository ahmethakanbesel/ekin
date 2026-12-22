<script lang="ts">
  import ArrowRight from "@lucide/svelte/icons/arrow-right";
  import Art from "../ui/Art.svelte";
  import Kind from "../ui/Kind.svelte";
  import Count from "../ui/Count.svelte";
  import { pieces, waiting } from "../data.svelte";
  let { open }: { open: (id: string) => void } = $props();
  const need = $derived(waiting());
  const lead = $derived(need[0]);
  const drafting = $derived(pieces.filter((p) => p.status === "Drafting"));
  const out = $derived(pieces.filter((p) => p.status === "Ready" || p.status === "Published"));
</script>

<div class="page">
  <h1 class="text-2xl">{#if need.length}<Count value={need.length} /> {need.length === 1 ? "piece needs" : "pieces need"} you{:else}You are all caught up{/if}</h1>
  <p class="mt-1 mb-6 text-muted">{need.length ? "Watch, read or compare each one, then decide." : "Ekin keeps drafting on schedule and will hold the next piece here."}</p>

  {#if lead}
    <div class="grid gap-4 @4xl:grid-cols-[1.7fr_1fr]">
      <button class="lead group" onclick={() => open(lead.id)}>
        <Art art={lead.art} title={lead.title} class="aspect-[16/9] w-full" />
        <span class="flex items-center justify-between px-5 py-3.5"><span class="text-sm text-muted"><Kind piece={lead} /></span><span class="flex items-center gap-1.5 font-semibold text-blue">Review<ArrowRight class="transition-[translate] duration-300 group-hover:translate-x-1" /></span></span>
      </button>
      <ul class="flex flex-col justify-start gap-1">
        {#each need.slice(1) as p (p.id)}
          <li>
            <button class="group flex w-full items-center gap-3.5 rounded-2xl p-2 text-left transition-colors hover:bg-sunk" onclick={() => open(p.id)}>
              <Art art={p.art} class="h-[72px] w-[104px] shrink-0 rounded-xl" />
              <span class="min-w-0"><span class="line-clamp-2 leading-snug font-semibold">{p.title}</span><span class="mt-0.5 block text-[13px] text-muted"><Kind piece={p} /></span></span>
            </button>
          </li>
        {/each}
      </ul>
    </div>
  {/if}

  <div class="mt-10 grid gap-x-10 gap-y-8 @4xl:grid-cols-2">
    <section>
      <h2 class="mb-2 text-lg">Being drafted</h2>
      <ul class="divide-y divide-line border-y border-line">
        {#each drafting as p (p.id)}
          <li class="flex items-center gap-3 py-3"><span class="spinner text-blue"></span><span class="min-w-0 flex-1 truncate font-semibold">{p.title}</span><span class="text-[13px] text-muted">{p.when}</span></li>
        {:else}<li class="py-3 text-muted">Nothing right now.</li>{/each}
      </ul>
    </section>
    <section>
      <h2 class="mb-2 text-lg">Approved and out</h2>
      <ul class="divide-y divide-line border-y border-line">
        {#each out as p (p.id)}<li class="flex items-center gap-3 py-3"><span class="min-w-0 flex-1 truncate font-semibold">{p.title}</span><span class="text-[13px] text-muted">{p.when}</span></li>{/each}
      </ul>
    </section>
  </div>
</div>

<style>
  .lead {
    overflow: hidden;
    align-self: start;
    text-align: left;
    background: var(--color-surface);
    border: 1px solid var(--color-line);
    border-radius: 20px;
    transition: box-shadow 0.35s var(--out);
  }
  .lead:hover {
    box-shadow: 0 2px 6px rgb(26 26 60 / 0.05), 0 16px 40px rgb(26 26 60 / 0.12);
  }
</style>
