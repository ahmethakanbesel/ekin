<script lang="ts">
  import { scale } from "svelte/transition";
  import { backOut } from "svelte/easing";
  import { Switch } from "bits-ui";
  import { pipelines } from "../data.svelte";
  import { ms } from "../store.svelte";
  const days = ["Mon", "Tue", "Wed", "Thu", "Fri"];
  const tones = ["#2f5bea", "#0b7a4b", "#a65a00", "#7a3fc4"];
  const time = (when: string) => when.slice(-5);
</script>

<div class="@container">
  <div class="row !hidden text-[13px] text-muted @2xl:!grid" aria-hidden="true">
    <span class="py-3">Pipeline</span>
    <span class="days">{#each days as d}<span>{d}</span>{/each}</span>
  </div>
  <ul>
    {#each pipelines as p, i (p.id)}
      <li class="row border-t border-line py-3.5 max-@2xl:first:border-t-0">
        <span>
          <span class={["block font-semibold transition-colors", !p.on && "text-muted"]}>{p.name}</span>
          <span class="text-[13px] text-muted">{p.on ? `${p.makes} · ${p.source}` : "Paused"}</span>
        </span>
        <span class="days">
          {#each days as d, day}
            <span class="block h-9 rounded-[10px] bg-ground">
              {#if p.on && p.days.includes(day)}
                <span class="slot" style:background={tones[i]} transition:scale={{ start: 0.6, duration: ms(340), delay: ms(day * 45), easing: backOut }}><span class="sr-only">{d}</span>{time(p.when)}</span>
              {/if}
            </span>
          {/each}
        </span>
        <Switch.Root bind:checked={p.on} aria-label="{p.name} running" class="switch inline-flex h-6 w-10 items-center rounded-full bg-[#8c8c9b] p-0.5 transition-colors duration-300 data-[state=checked]:bg-blue">
          <Switch.Thumb class="thumb block size-5 rounded-full bg-white shadow-sm data-[state=checked]:translate-x-4" />
        </Switch.Root>
      </li>
    {/each}
  </ul>
</div>

<style>
  .row {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    gap: 12px;
    padding-inline: 20px;
  }
  .days {
    display: grid;
    grid-template-columns: repeat(5, 1fr);
    gap: 8px;
    grid-row: 2;
    grid-column: 1 / -1;
  }
  @container (min-width: 42rem) {
    .row {
      grid-template-columns: minmax(0, 1fr) minmax(0, 1.35fr) 40px;
      gap: 20px;
    }
    .days {
      grid-row: auto;
      grid-column: 2;
    }
  }
  .slot {
    position: relative;
    display: grid;
    place-items: center;
    height: 100%;
    border-radius: 10px;
    color: #fff;
    font-size: 13px;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }
  :global(.thumb) {
    transition: translate 0.45s var(--spring);
  }
</style>
