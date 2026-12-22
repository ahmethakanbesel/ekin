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

<div class={["on-soil overflow-hidden rounded-[0_40px_0_0] bg-ink text-white", tall ? "mx-auto w-[250px]" : "w-full"]}>
  <button class="group relative block w-full" onclick={toggle} aria-label={playing ? "Pause" : "Play"}>
    <Art art={piece.art} t={time / total} title={time < 3 ? piece.title : undefined} class={tall ? "aspect-[9/16]" : "aspect-video"} />
    {#if time >= 3 && line}
      <span class="caption">{line.text}</span>
    {/if}
    <span class={["big", { hide: playing }]}><Play fill="currentColor" /></span>
  </button>
  <div class="flex items-center gap-3 px-3 py-2.5">
    <button class="grid size-9 place-items-center transition-colors hover:bg-soil-2" onclick={toggle} aria-label={playing ? "Pause" : "Play"}>
      {#if playing}<Pause fill="currentColor" class="!size-4" />{:else}<Play fill="currentColor" class="!size-4" />{/if}
    </button>
    <Slider.Root type="single" bind:value={time} max={total} step={0.1} class="group/s relative flex h-6 flex-1 cursor-pointer touch-none items-center">
      <span class="relative h-2 w-full overflow-hidden bg-soil-2"><Slider.Range class="absolute h-full bg-need" /></span>
      {#each piece.notes.filter((n) => n.at !== undefined) as n}
        <span class="pointer-events-none absolute bottom-1/2 h-3.5 w-[3px] -translate-x-1/2 bg-[#ff9d8a]" style:left="{((n.at ?? 0) / total) * 100}%"></span>
      {/each}
      <Slider.Thumb index={0} aria-label="Position" class="block h-5 w-3 rounded-[0_8px_0_0] bg-need" />
    </Slider.Root>
    <span class="text-sm whitespace-nowrap tabular-nums">{clock(time)}{#if !tall} / {clock(total)}{/if}</span>
  </div>
</div>

<style>
  .big {
    position: absolute;
    right: 0;
    bottom: 0;
    width: 68px;
    height: 68px;
    display: grid;
    place-items: center;
    border-radius: 0 26px 0 0;
    background: var(--color-need);
    color: var(--color-ink);
    clip-path: inset(0);
    transition: clip-path 0.4s var(--grow);
  }
  .big.hide {
    clip-path: inset(100% 0 0 0);
  }
  .caption {
    position: absolute;
    left: 0;
    bottom: 0;
    max-width: 82%;
    padding: 9px 16px 8px;
    border-radius: 0 18px 0 0;
    background: var(--color-ink);
    font-weight: 600;
    line-height: 1.3;
    text-align: left;
  }
</style>
