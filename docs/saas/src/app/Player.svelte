<script lang="ts">
  import { untrack } from "svelte";
  import { Slider } from "bits-ui";
  import Play from "@lucide/svelte/icons/play";
  import Pause from "@lucide/svelte/icons/pause";
  import Art from "../ui/Art.svelte";
  import { clock, type Piece } from "../data.svelte";

  let { piece, time = $bindable(0) }: { piece: Piece; time?: number } = $props();
  let playing = $state(false);
  const total = $derived(piece.seconds ?? 45);
  const line = $derived(piece.lines?.findLast((l) => l.at <= time));
  const tall = $derived(piece.kind === "Short");

  $effect(() => {
    if (!playing) return;
    let last = performance.now();
    // The slider rounds `time` to its step, so playback keeps its own clock and yields only to a seek.
    let clockTime = untrack(() => time);
    let frame = requestAnimationFrame(function step(now) {
      if (Math.abs(time - clockTime) > 0.25) clockTime = time;
      clockTime = Math.min(total, clockTime + (now - last) / 1000);
      time = clockTime;
      last = now;
      if (time >= total) playing = false;
      else frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  });

  function toggle() {
    if (!playing && time >= total) time = 0;
    playing = !playing;
  }
</script>

<div class={["overflow-hidden rounded-2xl bg-[#101018] text-white", tall ? "mx-auto w-[250px]" : "w-full"]}>
  <button class="group relative block w-full" onclick={toggle} aria-label={playing ? "Pause" : "Play"}>
    <Art art={piece.art} t={time / total} title={time < 3 ? piece.title : undefined} class={tall ? "aspect-[9/16]" : "aspect-video"} />
    {#if time >= 3 && line}
      <span class="caption">{line.text}</span>
    {/if}
    <span class={["big", { hide: playing }]}><Play fill="currentColor" /></span>
  </button>
  <div class="flex items-center gap-3 px-3 py-2.5">
    <button class="grid size-8 place-items-center rounded-lg transition-colors hover:bg-white/12" onclick={toggle} aria-label={playing ? "Pause" : "Play"}>
      {#if playing}<Pause fill="currentColor" class="!size-4" />{:else}<Play fill="currentColor" class="!size-4" />{/if}
    </button>
    <Slider.Root type="single" bind:value={time} max={total} step={0.1} class="group/s relative flex h-6 flex-1 cursor-pointer touch-none items-center">
      <span class="relative h-1 w-full overflow-hidden rounded-full bg-white/22 transition-[height] duration-200 group-hover/s:h-1.5"><Slider.Range class="absolute h-full bg-white" /></span>
      {#each piece.notes.filter((n) => n.at !== undefined) as n}
        <span class="pointer-events-none absolute top-0 size-1.5 -translate-x-1/2 rounded-full bg-[#ffc56b]" style:left="{((n.at ?? 0) / total) * 100}%"></span>
      {/each}
      <Slider.Thumb index={0} aria-label="Position" class="block size-3.5 rounded-full bg-white shadow transition-[scale] duration-300 hover:scale-125 focus-visible:outline-white" />
    </Slider.Root>
    <span class="text-xs whitespace-nowrap tabular-nums text-white/75">{clock(time)}{#if !tall} / {clock(total)}{/if}</span>
  </div>
</div>

<style>
  .big {
    position: absolute;
    inset: 0;
    margin: auto;
    width: 60px;
    height: 60px;
    display: grid;
    place-items: center;
    border-radius: 50%;
    background: rgb(16 16 24 / 0.78);
    transition:
      scale 0.45s var(--spring),
      opacity 0.2s;
  }
  .group:hover .big {
    scale: 1.08;
  }
  .big.hide {
    opacity: 0;
    scale: 1.35;
  }
  .caption {
    position: absolute;
    inset-inline: 5%;
    bottom: 5%;
    margin-inline: auto;
    width: fit-content;
    max-width: 90%;
    padding: 5px 11px;
    border-radius: 8px;
    background: rgb(10 10 18 / 0.82);
    font-size: 13px;
    font-weight: 600;
    line-height: 1.35;
    text-wrap: balance;
  }
</style>
