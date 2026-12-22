<script lang="ts">
  import type { ArtName } from "../store.svelte";
  /** A piece's artwork. `t` runs 0 to 1 as the piece plays. */
  let { art, title = "", t = 0.35, tall = false, class: cls = "" }: { art: ArtName; title?: string; t?: number; tall?: boolean; class?: string } = $props();
  const tone: Record<ArtName, [string, string]> = {
    later: ["#e4532d", "#fff3e6"],
    sleep: ["#1e2456", "#eef0ff"],
    fix: ["#dfe5ec", "#1b2836"],
    budget: ["#f3c641", "#2b1f08"],
    sky: ["#a9d3fb", "#0d2a4d"],
    habit: ["#1f4a3a", "#f6e9dc"],
    stress: ["#f2b5c6", "#4a1027"],
    octopus: ["#0d5863", "#fdeee4"],
  };
  const c = $derived(tone[art]);
  const wave = (x: number) => 118 + Math.sin(x / 13 + 1) * 22 + Math.sin(x / 31) * 14;
  const night = Array.from({ length: 221 }, (_, i) => `${i ? "L" : "M"}${i * 5 - 450} ${wave(i * 5 - 450).toFixed(1)}`).join("");
</script>

<div class={[`cover ${cls}`, { tall, bare: !title }]} style="background:{c[0]};color:{c[1]}">
  <svg viewBox="0 0 200 200" aria-hidden="true">
    {#if art === "later"}
      {#each [4, 3, 2, 1, 0] as i (i)}
        {const k = $derived(Math.max(0, Math.min(1, t * 5 - (4 - i))))}
        <g transform="translate({64 + i * 7 - (i === 0 ? 0 : 0)} {48 + i * 7}) rotate({-9 + i * 4.5 + (4 - i === Math.floor(t * 5) ? k * 7 : 0)} 44 44)">
          <rect width="92" height="92" rx="5" fill={["#fff3e6", "#ffd9b0", "#ffb37a", "#ff9354", "#c23c1a"][i]} />
          {#if i === 0}<path d="M22 {30} h48 M22 46 h36" stroke="#e4532d" stroke-width="7" stroke-linecap="round" /><circle cx="68" cy="68" r={7 + t * 3} fill="#e4532d" />{/if}
        </g>
      {/each}
    {:else if art === "sleep"}
      <circle cx="128" cy={66 - t * 14} r="34" fill="#f7e7b4" /><circle cx="142" cy={56 - t * 14} r="30" fill="#1e2456" />
      <path d="{night}L650 200L-450 200Z" fill="#39408c" /><path d="{night}L650 240L-450 240Z" transform="translate(-34 26)" fill="#5a62b8" />
      <circle cx={30 + t * 140} cy={wave(30 + t * 140)} r="7" fill="#f7e7b4" />
    {:else if art === "fix"}
      <rect x="34" y="38" width="140" height="124" rx="12" fill="#fff" />
      <g stroke-width="9" stroke-linecap="round"><path d="M54 64h58" stroke="#c3ccd6" /><path d="M54 88h74" stroke="#e58b7c" /><path d="M54 112h96" stroke="#4fa77c" /><path d="M54 136h78" stroke="#4fa77c" /></g>
    {:else if art === "budget"}
      <g fill="none" stroke-width="34" transform="rotate({-90 + t * 40} 104 104)"><circle cx="104" cy="104" r="56" pathLength="100" stroke="#2b1f08" stroke-dasharray="49 51" /><circle cx="104" cy="104" r="56" pathLength="100" stroke="#e4532d" stroke-dasharray="29 71" stroke-dashoffset="-50" /><circle cx="104" cy="104" r="56" pathLength="100" stroke="#fff8e4" stroke-dasharray="19 81" stroke-dashoffset="-80" /></g>
    {:else if art === "sky"}
      <circle cx="150" cy="46" r="24" fill="#fff6cf" />
      {#each Array(28) as _, i}{const a = $derived(i * 2.4)}{const r = $derived(24 + i * 5.2 + t * 12)}<circle cx={96 + Math.cos(a) * r * 0.8} cy={110 + Math.sin(a) * r * 0.7} r={4 + (i % 4) * 2.4} fill={i % 5 === 0 ? "#fff" : i % 3 ? "#3e86d8" : "#1f5fb0"} />{/each}
    {:else if art === "habit"}
      <g fill="none" stroke-width="15" stroke-linecap="round" transform="rotate({t * 120} 104 100)"><path d="M104 38a62 62 0 0 1 54 31" stroke="#f3c641" /><path d="M164 92a62 62 0 0 1-42 67" stroke="#f08a5d" /><path d="M96 162a62 62 0 0 1-42-100" stroke="#9fd6b4" /></g><circle cx="104" cy="100" r="22" fill="#f6e9dc" />
    {:else if art === "stress"}
      <path d="M18 160 C 60 160 66 {54 - t * 10} 104 {54 - t * 10} S 150 160 192 160Z" fill="#c43b63" /><circle cx="104" cy={40 - t * 10} r="13" fill="#4a1027" /><path d="M10 160h184" stroke="#4a1027" stroke-width="5" stroke-linecap="round" />
    {:else}
      {#each [[62, 70, 1.5, "#ff8f6b"], [128, 58, 1.15, "#ffc7a8"], [112, 122, 1.9, "#f2613f"]] as [x, y, s, f], i}<path transform="translate({x} {y}) scale({Number(s) * (1 + Math.sin(t * 40 + i) * 0.05)})" d="M0 20C-26 2-18-18-7-16-2-15 0-10 0-8 0-10 2-15 7-16 18-18 26 2 0 20Z" fill={String(f)} />{/each}
    {/if}
  </svg>
  {#if title}<span class="title">{title}</span>{/if}
</div>

<style>
  .cover {
    position: relative;
    overflow: hidden;
    container-type: size;
  }
  svg {
    position: absolute;
    overflow: visible;
    right: 2cqw;
    top: 50%;
    height: 96cqh;
    translate: 0 -50%;
  }
  .bare svg {
    right: 50%;
    translate: 50% -50%;
    height: 112cqmin;
  }
  .title {
    position: absolute;
    left: 6cqw;
    top: 42%;
    translate: 0 -50%;
    width: 46cqw;
    font-size: 7cqw;
    font-weight: 640;
    line-height: 1.02;
    text-align: left;
    letter-spacing: -0.035em;
    text-wrap: balance;
  }
  .tall svg {
    right: 50%;
    top: auto;
    bottom: 12cqh;
    height: auto;
    width: 98cqw;
    translate: 50% 0;
  }
  .tall .title {
    top: 8cqh;
    left: 9cqw;
    width: 82cqw;
    font-size: 12.5cqw;
    translate: 0 0;
  }
</style>
