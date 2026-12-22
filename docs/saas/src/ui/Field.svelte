<script lang="ts">
  // The line. Drafts stand under it, approved work grows across it, and older work stands taller.
  import Art from "./Art.svelte";
  import { pieces, type Piece } from "../data.svelte";

  let { act, verb, most = 8 }: { act: (p: Piece) => void; verb: string; most?: number } = $props();

  const order = ["later", "octopus", "sleep", "habit", "titles", "stress", "budget", "sky"];
  const shown = $derived(
    pieces
      .filter((p) => p.status !== "Rejected")
      .map((p, i) => ({ p, at: order.indexOf(p.id) < 0 ? 100 + i : order.indexOf(p.id) }))
      .sort((a, b) => a.at - b.at)
      .slice(0, most)
      .map((x) => x.p),
  );
  const state = (p: Piece) => (p.status === "In review" ? "wait" : p.status === "Drafting" ? "draft" : "out");
  const tall = (p: Piece) => ({ octopus: 100, stress: 80, habit: 58 })[p.id] ?? 66 - (p.art % 3) * 9;
</script>

<ul class="stand" style:--n={shown.length}>
  {#each shown as p, i (p.id)}
    <li class={state(p)} style:--h={tall(p) / 100} style:--i={i}>
      <span class="stem"></span>
      {#if state(p) === "wait"}
        <button class="block" onclick={() => act(p)}>
          <span class="name">{p.title}</span><span class="verb">{verb}</span>
        </button>
      {:else}
        <div class="block">
          {#if state(p) === "out"}<Art art={p.art} class="!absolute inset-0" />{/if}
          <span class="label"><span class="name">{p.title}</span><span class="verb">{state(p) === "draft" ? "Drafting" : p.when.replace("Published ", "Out ").replace("Goes out ", "")}</span></span>
        </div>
      {/if}
    </li>
  {/each}
</ul>

<style>
  /* --line is the height of the ground, set by whoever plants the field. */
  .stand {
    position: relative;
    display: grid;
    grid-template-columns: repeat(var(--n), minmax(0, 1fr));
    gap: clamp(6px, 0.8vw, 12px);
    height: 100%;
  }
  li {
    position: relative;
    container-type: inline-size;
  }
  .stem {
    position: absolute;
    left: 50%;
    bottom: 0;
    width: 3px;
    height: 0;
    background: var(--color-leaf);
    transition: height 0.7s var(--grow);
  }
  .out .stem {
    height: var(--line);
  }
  .block {
    position: absolute;
    inset-inline: 0;
    bottom: 0;
    top: calc(100% - var(--line) + 14px);
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 8px;
    padding: 12px;
    overflow: hidden;
    border-radius: 0 clamp(18px, 26cqw, 40px) 0 0;
    text-align: left;
    animation: grow 0.9s var(--grow) both;
    animation-delay: calc(var(--i) * 55ms);
    transition:
      top 0.95s var(--grow),
      bottom 0.95s var(--grow);
  }
  .wait .block {
    width: 100%;
    background: var(--color-need);
    color: var(--color-ink);
  }
  .wait .block:hover,
  .wait .block:focus-visible {
    top: calc(100% - var(--line));
  }
  .draft .block {
    top: calc(100% - var(--line) * 0.62);
    color: var(--color-leaf);
    border: 2px solid var(--color-leaf);
    background-image: linear-gradient(var(--color-soil), var(--color-soil)), var(--hatch);
    background-size:
      100% 70%,
      auto;
    background-repeat: no-repeat, repeat;
  }
  .out .block {
    top: calc((100% - var(--line)) - (100% - var(--line)) * var(--h));
    bottom: var(--line);
    color: #fff;
    background: var(--color-soil);
  }
  .name {
    position: relative;
    font-family: var(--font-tall);
    font-weight: 800;
    font-size: clamp(18px, 19cqw, 30px);
    line-height: 0.95;
    text-wrap: balance;
  }
  .label {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .out .label {
    position: relative;
    margin: auto -12px -12px;
    padding: 10px 12px;
    background: var(--color-ink);
  }
  .draft .label {
    flex: 1;
    justify-content: space-between;
  }
  .draft .verb {
    width: fit-content;
    margin: 0 0 -4px -6px;
    padding: 3px 6px;
    background: var(--color-soil);
  }
  .verb {
    position: relative;
    font-size: 14px;
    font-weight: 700;
    line-height: 1.15;
  }
  .wait .verb {
    margin: 0 -12px -12px;
    padding: 10px 12px;
    background: linear-gradient(var(--color-ink), var(--color-ink)) 0 100% / 100% 0% no-repeat;
    border-top: 2px solid var(--color-ink);
    transition:
      background-size 0.35s var(--grow),
      color 0.2s;
  }
  .wait .block:hover .verb {
    background-size: 100% 100%;
    color: var(--color-need);
  }
  @container (max-width: 90px) {
    .out .verb {
      display: none;
    }
    .name {
      font-size: 17px;
    }
  }
</style>
