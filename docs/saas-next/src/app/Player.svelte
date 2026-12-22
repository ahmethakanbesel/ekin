<script lang="ts">
  import { Slider } from "bits-ui";
  import { fade } from "svelte/transition";
  import Play from "@lucide/svelte/icons/play";
  import Pause from "@lucide/svelte/icons/pause";
  import Cover from "../ui/Cover.svelte";
  import { stamp, type Piece } from "../store.svelte";
  let { piece, time = $bindable(0), playing = $bindable(false) }: { piece: Piece; time?: number; playing?: boolean } = $props();
  const secs = $derived(piece.secs ?? 30);
  const line = $derived(piece.lines?.findLast((l) => l.at <= time));
  const marks = $derived(piece.notes.filter((n) => n.at !== undefined));

  $effect(() => {
    if (!playing) return;
    let before = performance.now();
    let frame = requestAnimationFrame(function run(now) {
      time = Math.min(secs, time + (now - before) / 1000);
      before = now;
      if (time >= secs) playing = false;
      else frame = requestAnimationFrame(run);
    });
    return () => cancelAnimationFrame(frame);
  });
  export function toggle() {
    if (!playing && time >= secs) time = 0;
    playing = !playing;
  }
</script>

<div class="overflow-hidden rounded-[14px] bg-[#161412] text-white" data-stage>
  <div class="relative grid place-items-center" style="background:{piece.kind === 'Short' ? '#161412' : 'transparent'}">
    <Cover art={piece.art} title={piece.title} t={time / secs} tall={piece.kind === "Short"} class={piece.kind === "Short" ? "aspect-[9/16] h-[min(52cqh,480px)] min-h-[300px]" : "aspect-video w-full"} />
    <button class="absolute inset-0 focus-visible:-outline-offset-4 focus-visible:outline-white" aria-label={playing ? "Pause" : "Play"} onclick={toggle}></button>
    {#if !playing && time === 0}
      <span class="big pointer-events-none absolute bottom-[7%] {piece.kind === 'Short' ? '' : 'left-[5.5%]'} flex h-11 items-center gap-2 rounded-full bg-white pr-5 pl-4 text-[15px] font-semibold text-navy" out:fade={{ duration: 140 }}><Play class="fill-current" />Play</span>
    {:else if line}
      <span class="pointer-events-none absolute bottom-[7%] max-w-[84%] rounded-lg bg-black/75 px-3 py-1.5 text-center text-[clamp(12px,2cqw,16px)] leading-snug">{line.text}</span>
    {/if}
  </div>
  <div class="flex items-center gap-3 px-3 py-2.5">
    <button class="btn btn-icon size-8 rounded-full hover:bg-white/15 focus-visible:outline-white" aria-label={playing ? "Pause" : "Play"} onclick={toggle}>{#if playing}<Pause class="fill-current" />{:else}<Play class="fill-current" />{/if}</button>
    <Slider.Root type="single" bind:value={time} min={0} max={secs} step={0.1} class="scrub relative flex h-6 flex-1 touch-none items-center">
      <span class="rail"><Slider.Range class="done" /></span>
      {#each marks as m}<span class="absolute top-0 size-1.5 -translate-x-1/2 rounded-full bg-[#7eaee9]" style="left:{(m.at! / secs) * 100}%"></span>{/each}
      <Slider.Thumb index={0} class="knob" aria-label="Position" />
    </Slider.Root>
    <time class="text-[13px] text-white/80">{stamp(time)} / {stamp(secs)}</time>
  </div>
</div>

<style>
  .big {
    box-shadow: 0 8px 28px rgb(0 0 0 / 0.28);
    transition: scale var(--move) var(--spring);
  }
  div:hover > .big {
    scale: 1.07;
  }
  .rail {
    position: relative;
    width: 100%;
    height: 4px;
    overflow: hidden;
    border-radius: 4px;
    background: rgb(255 255 255 / 0.24);
    transition: height 0.2s;
  }
  :global(.scrub:hover) .rail {
    height: 7px;
  }
  :global(.done) {
    position: absolute;
    height: 100%;
    background: #fff;
  }
  :global(.knob) {
    display: block;
    width: 14px;
    height: 14px;
    border-radius: 50%;
    background: #fff;
    outline-color: #7eaee9 !important;
    transition: scale var(--move) var(--spring);
  }
  :global(.knob:active) {
    scale: 1.35;
  }
</style>
