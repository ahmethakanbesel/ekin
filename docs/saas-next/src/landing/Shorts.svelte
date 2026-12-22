<script lang="ts">
  import Cover from "../ui/Cover.svelte";
  import { seen } from "../motion";
  let pick = $state(1);
  let dealt = $state(false);
  const shorts = [
    { title: "Meet future you", art: "habit", line: "You get the relief, they get the task." },
    { title: "Rewards go stale", art: "budget", line: "A reward loses value with every day it waits." },
    { title: "Two minutes is enough", art: "later", line: "Shrink the first step to two minutes." },
  ] as const;
  const story: (string | number)[] = [
    "Let’s start with a confession: this video was supposed to be finished last Tuesday. When a task feels boring or threatening, your brain looks for relief now.",
    0,
    "That is why “later” always sounds like a plan.",
    1,
    "A deadline a month away barely registers against how the task feels today.",
    2,
    "Start before you feel ready. The feeling comes after.",
  ];
  const spans = ["We picture our future selves almost like strangers. You get the relief, they get the task.", "And a reward loses value with every day it waits.", "So shrink the first step to two minutes, and forgive the last delay."];
</script>

<section id="shorts" class="wrap grid items-center gap-x-16 gap-y-12 pt-28 pb-20 md:pt-40 lg:grid-cols-[1fr_1fr]">
  <div>
    <h2 class="headline">One long video, a few good shorts.</h2>
    <p class="lede mt-5">Once a video is live, Ekin finds the moments that stand on their own and gives each a vertical version. Choose a marked passage.</p>
    <p class="mt-8 text-[17px] leading-[1.85] text-muted">
      {#each story as s}{#if typeof s === "number"}<span class="span" role="button" tabindex="0" aria-pressed={pick === s} onclick={() => (pick = s)} onkeydown={(e) => { if (e.key === "Enter" || e.key === " ") { e.preventDefault(); pick = s; } }}>{spans[s]}</span>{:else}{s}{/if}{" "}{/each}
    </p>
  </div>
  <div class={["deck", { dealt }]} {@attach seen(() => (dealt = true))}>
    {#each shorts as s, i}
      {const d = $derived(i - pick)}
      <button class="short" style="--d:{d};--a:{Math.abs(d)};z-index:{3 - Math.abs(d)}" aria-label="Show the short “{s.title}”" aria-pressed={pick === i} onclick={() => (pick = i)}>
        <Cover art={s.art} title={s.title} tall t={0.6} class="h-full w-full" />
        <span class={["cap", { on: d === 0 }]}>{s.line}</span>
      </button>
    {/each}
  </div>
</section>

<style>
  .span {
    cursor: pointer;
    color: var(--c-ink);
    border-radius: 5px;
    padding: 2px 4px;
    box-decoration-break: clone;
    -webkit-box-decoration-break: clone;
    background: var(--c-corn-soft);
    transition: background-color 0.25s;
  }
  .span:hover {
    background: color-mix(in oklab, var(--c-corn) 40%, var(--c-surface));
  }
  .span[aria-pressed="true"] {
    background: #7eaee9;
    color: #0a1936;
  }
  .deck {
    display: grid;
    place-items: center;
    height: 520px;
  }
  .short {
    position: relative;
    grid-area: 1/1;
    width: 258px;
    height: 459px;
    border-radius: 26px;
    overflow: hidden;
    box-shadow: 0 1px 2px rgb(20 15 10 / 0.12), 0 22px 50px rgb(20 15 10 / 0.2);
    translate: calc(var(--d) * 36%) 0;
    rotate: calc(var(--d) * 6deg);
    scale: calc(1 - var(--a) * 0.1);
    transition:
      translate 0.7s var(--spring),
      rotate 0.7s var(--spring),
      scale 0.7s var(--spring);
  }
  .short:hover:not([aria-pressed="true"]) {
    translate: calc(var(--d) * 43%) 0;
  }
  .cap {
    position: absolute;
    inset: auto 16px 22px;
    padding: 8px 12px;
    border-radius: 10px;
    background: #161412;
    color: #fff;
    font-size: 15px;
    font-weight: 500;
    line-height: 1.3;
    opacity: 0;
    transition: opacity 0.25s;
  }
  .cap.on {
    opacity: 1;
  }
  @media (prefers-reduced-motion: no-preference) {
    .deck:not(.dealt) .short {
      translate: 0 24px;
      rotate: 0deg;
    }
  }
  @media (prefers-reduced-motion: reduce) {
    .short {
      transition: none;
    }
  }
  @media (max-width: 480px) {
    .short {
      width: 216px;
      height: 384px;
    }
    .deck {
      height: 420px;
    }
  }
</style>
