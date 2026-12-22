<script lang="ts">
  import Count from "../ui/Count.svelte";
  import Field from "../ui/Field.svelte";
  import { waiting } from "../data.svelte";
  let { open }: { open: (id: string) => void } = $props();
  const need = $derived(waiting().length);
</script>

<div class="scene">
  <div class="px-5 pt-6 @3xl:px-8">
    <h1 class="t1">{#if need}<Count value={need} /> {need === 1 ? "piece is" : "pieces are"} waiting at the line{:else}Nothing is waiting at the line{/if}</h1>
    <p class="mt-2 max-w-[56ch]">{need ? "Open a yellow block to watch, read or compare it. Everything above the line is approved." : "Ekin keeps drafting on schedule. The next piece will stand here when it is ready."}</p>
  </div>
  <div class="ground" aria-hidden="true"></div>
  <div class="plot"><Field act={(p) => open(p.id)} verb="Review" /></div>
</div>

<style>
  .scene {
    --line: 250px;
    position: relative;
    display: flex;
    flex-direction: column;
    gap: 20px;
    min-height: max(100%, 640px);
    background: var(--color-sky);
  }
  .ground {
    position: absolute;
    inset: auto 0 0;
    height: calc(var(--line) + 20px);
    background: var(--color-soil);
    border-top: 4px solid var(--color-need);
  }
  .plot {
    position: relative;
    flex: 1;
    min-height: 480px;
    padding: 0 32px 20px;
    overflow-x: auto;
  }
  .plot :global(.stand) {
    position: absolute;
    inset: 0 32px 20px;
    height: auto;
    min-width: 780px;
  }
  @container (max-width: 48rem) {
    .plot :global(.stand) {
      inset-inline: 20px;
    }
  }
</style>
