<script lang="ts">
  import { clicks } from "../store.svelte";
  import { seen } from "../motion";
  let { height = 200 }: { height?: number } = $props();
  let width = $state(600);
  let at = $state<number | null>(null);
  let on = $state(false);
  const cut = 28;
  const pad = { l: 30, r: 10, t: 26, b: 24 };
  const top = 50;
  const x = (i: number) => pad.l + (i / (clicks.length - 1)) * (width - pad.l - pad.r);
  const y = (v: number) => pad.t + (1 - v / top) * (height - pad.t - pad.b);
  const path = (a: number, b: number) => clicks.slice(a, b + 1).map((v, i) => `${i ? "L" : "M"}${x(a + i).toFixed(1)} ${y(v).toFixed(1)}`).join("");
  const mean = (a: number[]) => Math.round(a.reduce((s, v) => s + v, 0) / a.length);
  const before = mean(clicks.slice(0, cut));
  const after = mean(clicks.slice(cut));
  const day = (i: number) => (i === cut ? "The day it went live" : i < cut ? `${cut - i} days before` : `${i - cut} days after`);
  function scrub(e: PointerEvent) {
    const box = (e.currentTarget as Element).getBoundingClientRect();
    at = Math.max(0, Math.min(clicks.length - 1, Math.round(((e.clientX - box.left - pad.l) / (width - pad.l - pad.r)) * (clicks.length - 1))));
  }
</script>

<div class="relative" bind:clientWidth={width} {@attach seen(() => (on = true))}>
  <svg {width} {height} class="block touch-pan-y" role="img" aria-label="Daily search clicks averaged {before} in the 28 days before the change went live and {after} in the 28 days after." onpointermove={scrub} onpointerleave={() => (at = null)}>
    {#each [0, 25, 50] as v}
      <line x1={pad.l} x2={width - pad.r} y1={y(v)} y2={y(v)} stroke="var(--c-line)" />
      <text x={pad.l - 8} y={y(v) + 4} text-anchor="end">{v}</text>
    {/each}
    <line x1={x(cut)} x2={x(cut)} y1={pad.t - 8} y2={y(0)} stroke="var(--c-muted)" stroke-dasharray="3 4" />
    <text x={x(cut)} y="11" text-anchor="middle" class="mark">Went live</text>
    <text x={pad.l} y={height - 5}>28 days before</text>
    <text x={width - pad.r} y={height - 5} text-anchor="end">28 days after</text>
    <path d={path(0, cut)} fill="none" stroke="var(--c-muted)" stroke-width="2" stroke-linejoin="round" pathLength="1" class={["line", { on }]} />
    <path d={path(cut, 55)} fill="none" stroke="var(--c-corn-ink)" stroke-width="2.5" stroke-linejoin="round" pathLength="1" class={["line late", { on }]} />
    {#if at !== null}
      <line x1={x(at)} x2={x(at)} y1={pad.t} y2={y(0)} stroke="var(--c-ink)" stroke-opacity=".25" />
      <circle cx={x(at)} cy={y(clicks[at]!)} r="5" fill={at < cut ? "var(--c-muted)" : "var(--c-corn-ink)"} stroke="var(--c-surface)" stroke-width="2" />
    {/if}
  </svg>
  {#if at !== null}
    <div class="float pointer-events-none absolute top-6 px-2.5 py-1.5 text-[13px] whitespace-nowrap" style="left:{Math.min(width - 150, Math.max(0, x(at) + 12))}px"><b class="num font-semibold">{clicks[at]} clicks</b><br /><span class="text-muted">{day(at)}</span></div>
  {/if}
</div>

<style>
  text {
    font-size: 11.5px;
    fill: var(--c-muted);
  }
  .mark {
    fill: var(--c-ink);
    font-weight: 550;
  }
  @media (prefers-reduced-motion: no-preference) {
    .line {
      stroke-dasharray: 1;
      stroke-dashoffset: 1;
      transition: stroke-dashoffset 0.6s cubic-bezier(0.5, 0, 0.7, 0.6);
    }
    .late {
      transition: stroke-dashoffset 1s cubic-bezier(0.2, 0.6, 0.2, 1) 0.6s;
    }
    .line.on {
      stroke-dashoffset: 0;
    }
  }
</style>
