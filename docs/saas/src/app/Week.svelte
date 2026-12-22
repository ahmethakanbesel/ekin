<script lang="ts">
    import { Switch } from "bits-ui";
  import { pipelines } from "../data.svelte";
  const days = ["Mon", "Tue", "Wed", "Thu", "Fri"];
  const time = (when: string) => when.slice(-5);
</script>

<div class="@container">
  <div class="row !hidden text-[15px] @2xl:!grid" aria-hidden="true">
    <span class="py-3">Pipeline</span>
    <span class="days">{#each days as d}<span>{d}</span>{/each}</span>
  </div>
  <ul>
    {#each pipelines as p, i (p.id)}
      <li class="row border-t-2 border-soil py-3.5 max-@2xl:first:border-t-0">
        <span>
          <span class={["block font-tall text-[26px] leading-none font-extrabold"]}>{p.name}</span>
          <span class="text-[15px] text-muted">{p.on ? `${p.makes} · ${p.source}` : "Paused"}</span>
        </span>
        <span class="days">
          {#each days as d, day}
            <span class="bed">
              {#if p.days.includes(day)}
                <span class={["slot", { on: p.on }]} style:--i={day}><span class="sr-only">{d}</span><b>{time(p.when)}</b></span>
              {/if}
              <span class="day" aria-hidden="true">{d}</span>
            </span>
          {/each}
        </span>
        <Switch.Root bind:checked={p.on} aria-label="{p.name} running" class="run">{p.on ? "Running" : "Paused"}</Switch.Root>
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
      grid-template-columns: minmax(0, 1fr) minmax(0, 1.35fr) 92px;
      gap: 20px;
    }
    .days {
      grid-row: auto;
      grid-column: 2;
    }
  }
  .bed {
    position: relative;
    display: block;
    height: 46px;
    margin-bottom: 22px;
    border-bottom: 3px solid var(--color-soil);
  }
  .day {
    position: absolute;
    top: calc(100% + 4px);
    left: 0;
    font-size: 14px;
    font-weight: 600;
  }
  @container (min-width: 42rem) {
    .bed {
      margin-bottom: 0;
    }
    .day {
      display: none;
    }
  }
  /* Paused work stays on the calendar as an outline; running work grows back into it. */
  .slot {
    position: relative;
    display: flex;
    align-items: flex-end;
    height: 100%;
    padding: 0 0 4px clamp(1px, 1.2cqw, 8px);
    border-radius: 0 16px 0 0;
    color: var(--color-ink);
    background-image: var(--hatch);
    box-shadow: inset 0 0 0 2px var(--color-soil);
    overflow: hidden;
  }
  .slot::after {
    content: "";
    position: absolute;
    inset: 0;
    background: var(--color-soil);
    clip-path: inset(100% 0 0 0);
    transition: clip-path 0.55s var(--grow) calc(var(--i) * 50ms);
  }
  .slot.on::after {
    clip-path: inset(0);
  }
  .slot b {
    position: relative;
    z-index: 1;
    padding-inline: 2px;
    font-size: 15px;
    background: var(--color-surface);
    font-variant-numeric: tabular-nums;
    transition:
      background-color 0.2s,
      color 0.2s;
  }
  .slot.on b {
    background: transparent;
    color: #fff;
  }
  :global(.run) {
    width: 92px;
    height: 38px;
    border-radius: 0 12px 0 0;
    font-weight: 700;
    box-shadow: inset 0 0 0 2px var(--color-soil);
    background: linear-gradient(var(--color-leaf), var(--color-leaf)) 0 100% / 100% 0% no-repeat;
    transition: background-size 0.45s var(--grow);
  }
  :global(.run[data-state="checked"]) {
    background-size: 100% 100%;
  }
</style>
