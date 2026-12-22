<script lang="ts">
  import Play from "@lucide/svelte/icons/play"
  import Pause from "@lucide/svelte/icons/pause"
  import Loud from "@lucide/svelte/icons/volume-2"
  import Quiet from "@lucide/svelte/icons/volume-1"
  import Mute from "@lucide/svelte/icons/volume-x"
  import Max from "@lucide/svelte/icons/maximize"
  import Min from "@lucide/svelte/icons/minimize"
  import Film from "@lucide/svelte/icons/film"
  import type { Deliverable, Revision, Story } from "@/api/client"
  import { m } from "@/i18n"
  import { pipelineHue } from "@/lib/tones"
  import Menu from "@/ui/Menu.svelte"
  import { fileUrl, videoFile, type ArtifactRef } from "./artifacts"
  import { formatTimestamp } from "./model"
  import type { Pin } from "./notes.svelte"
  import type { Player } from "./player.svelte"

  let { story, deliverable: d, revision, artifacts, player, pins, loading }: { story: Story; deliverable: Deliverable; revision?: Revision; artifacts?: ArtifactRef; player: Player; pins: Pin[]; loading: boolean } = $props()
  const file = $derived(videoFile(revision))
  const shape = $derived(d.video?.orientation ?? "vertical")
  const ratio = $derived(shape === "horizontal" ? 16 / 9 : shape === "square" ? 1 : 9 / 16)
  const src = $derived(file && artifacts ? fileUrl(artifacts, file) : undefined)
  const poster = $derived(artifacts && revision?.artifacts.includes("poster.jpg") ? fileUrl(artifacts, "poster.jpg") : undefined)
  const hue = $derived(pipelineHue(story.pipelineId).color)
  const max = $derived(player.duration ?? 0)
  const pct = (t: number) => (max > 0 ? Math.min(100, Math.max(0, (t / max) * 100)) : 0)
  let frame: HTMLElement
  let track = $state<HTMLElement>()
  let full = $state(false)
  let posterBroken = $state(false)
  const fromPointer = (e: PointerEvent) => {
    const r = track!.getBoundingClientRect()
    return r.width > 0 ? ((e.clientX - r.left) / r.width) * max : 0
  }
  function down(e: PointerEvent & { currentTarget: HTMLElement }) {
    if (!max || e.button) return
    e.preventDefault()
    e.currentTarget.setPointerCapture(e.pointerId)
    // A note's dot plays from the note's own time.
    const dot = (e.target as HTMLElement).closest<HTMLElement>("[data-at]")
    if (dot) player.playFrom(Number(dot.dataset.at))
    else player.seek(fromPointer(e))
    track?.focus({ preventScroll: true })
  }
  function key(e: KeyboardEvent) {
    const by: Record<string, number> = { ArrowLeft: -5, ArrowDown: -5, ArrowRight: 5, ArrowUp: 5, PageDown: -10, PageUp: 10 }
    if (e.key in by) player.seek(player.time + by[e.key]!)
    else if (e.key === "Home") player.seek(0)
    else if (e.key === "End") player.seek(max)
    else if (e.key === " " || e.key === "Enter") player.toggle()
    else return
    e.preventDefault()
  }
  function fullscreen() {
    if (document.fullscreenElement) return void document.exitFullscreen().catch(() => undefined)
    // The whole frame, so the scrubber comes along; iPhones only allow the video.
    if (document.fullscreenEnabled) void frame.requestFullscreen().catch(() => undefined)
    else (player.el as (HTMLVideoElement & { webkitEnterFullscreen?: () => void }) | undefined)?.webkitEnterFullscreen?.()
  }
</script>

<svelte:document onfullscreenchange={() => (full = document.fullscreenElement === frame)} />

<div bind:this={frame} class={["player", full && "full"]} style="--r:{ratio};--hue:{hue}">
  <div class="screen">
  {#if src && !loading}
    {#key src}
      <!-- No caption track is produced; the script beside it is the transcript. The click is a shortcut for the play button. -->
      <!-- svelte-ignore a11y_media_has_caption, a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
      <video class="size-full object-contain" playsinline preload="metadata" {poster} {src} {@attach player.attach} onclick={player.toggle}></video>
    {/key}
  {:else}
    <div class="absolute inset-0 grid place-items-center p-8 text-center" style="background:radial-gradient(120% 70% at 70% 20%, color-mix(in oklab, var(--hue) 55%, #15171d), color-mix(in oklab, var(--hue) 20%, #101116) 60%, #0c0d10)">
      {#if poster && !posterBroken && (!revision || file)}<img src={poster} alt="" class="absolute inset-0 size-full object-cover" onerror={() => (posterBroken = true)} />
      {:else}<div class="grid justify-items-center gap-3">{#if loading || ["queued", "drafting", "rendering"].includes(d.status)}<span class="spinner size-6!"></span>{:else}<Film />{/if}
        <p lang={story.language} class="text-lg font-semibold text-balance">{story.title}</p>
        <p class="text-white/70">{loading ? m.common.loading : d.revision === 0 ? m.preview.nothingYet : d.status === "rendering" && revision?.number === d.revision ? m.preview.rendering : m.preview.noVideo}</p></div>{/if}
    </div>
  {/if}
  </div>
  {#if src && !loading}
    <div class="bar">
      <div bind:this={track} role="slider" tabindex="0" aria-label={m.player.position} aria-valuemin={0} aria-valuemax={Math.round(max)} aria-valuenow={Math.round(player.time)} aria-valuetext={max ? m.player.valueText(formatTimestamp(player.time), formatTimestamp(max)) : formatTimestamp(player.time)} aria-disabled={!max} class="group relative flex h-6 cursor-pointer touch-none items-center rounded" onpointerdown={down} onpointermove={(e) => { if (e.currentTarget.hasPointerCapture(e.pointerId)) player.seek(fromPointer(e)) }} onkeydown={key}>
        <span class="absolute inset-x-0 h-1 overflow-hidden rounded-full bg-[color-mix(in_oklab,currentColor_22%,transparent)] transition-[height] group-hover:h-1.5"><span class="block h-full origin-left bg-blue" style="transform:scaleX({pct(player.time) / 100})"></span></span>
        {#if max}{#each pins as p, i (i)}<span data-at={p.at} title="{p.label}{p.text ? `: ${p.text}` : ''}" class={["absolute size-3 -translate-x-1/2 rounded-full border-2 transition-transform hover:scale-140", p.unsent ? "border-page bg-blue" : "border-page bg-ink"]} style="left:{pct(p.at)}%"></span>{/each}{/if}
        <span class="absolute size-3.5 -translate-x-1/2 rounded-full bg-blue opacity-0 shadow transition-opacity group-hover:opacity-100 group-focus-visible:opacity-100" style="left:{pct(player.time)}%"></span>
      </div>
      <div class="flex items-center gap-1">
        <button class="ctl" aria-label={player.paused ? m.player.play : m.player.pause} onclick={player.toggle}>{#if player.paused}<Play fill="currentColor" />{:else}<Pause fill="currentColor" />{/if}</button>
        <span class="vol flex items-center">
          <button class="ctl" aria-label={player.muted || !player.volume ? m.player.unmute : m.player.mute} onclick={() => player.toggleMute()}>{#if player.muted || !player.volume}<Mute />{:else if player.volume < 0.5}<Quiet />{:else}<Loud />{/if}</button>
          <input type="range" min="0" max="1" step="0.05" value={player.muted ? 0 : player.volume} aria-label={m.player.volume} class="h-1 w-0 accent-blue opacity-0 transition-[width,opacity]" oninput={(e) => player.setVolume(Number(e.currentTarget.value))} />
        </span>
        <span class="num px-1.5 text-sm">{formatTimestamp(player.time)}{#if max}<span class="opacity-65">&nbsp;/ {formatTimestamp(max)}</span>{/if}</span>
        <span class="flex-1"></span>
        <Menu label={m.player.speedLabel(m.player.speedValue(player.rate))} side="top" class="ctl w-auto! px-2! text-sm font-medium" items={[0.5, 0.75, 1, 1.25, 1.5, 2].map((s) => ({ text: m.player.speedValue(s) + (s === 1 ? ` · ${m.player.normal}` : ""), on: s === player.rate, run: () => player.setRate(s) }))}>{#snippet trigger()}{m.player.speedValue(player.rate)}{/snippet}</Menu>
        <button class="ctl" aria-label={full ? m.player.exitFullscreen : m.player.fullscreen} onclick={fullscreen}>{#if full}<Min />{:else}<Max />{/if}</button>
      </div>
    </div>
  {/if}
</div>

<style>
  /* As large as the stage allows, whichever side runs out first. The controls
     sit under the picture, so they never cover what is being reviewed. */
  .player {
    width: min(100cqw, (100cqh - 4.5rem) * var(--r));
    min-width: min(17rem, 100cqw);
  }
  .screen {
    position: relative;
    overflow: hidden;
    margin-inline: auto;
    width: min(100%, (100cqh - 4.5rem) * var(--r));
    aspect-ratio: var(--r);
    border-radius: 1.125rem;
    background: #000;
    color: #fff;
    box-shadow: var(--sh-window);
  }
  .bar {
    padding: 0.5rem 0.25rem 0;
  }
  .full {
    display: grid;
    width: 100%;
    background: #000;
    color: #fff;
  }
  .full .screen {
    width: 100%;
    height: 100%;
    aspect-ratio: auto;
    border-radius: 0;
  }
  .full .bar {
    position: absolute;
    inset: auto 0 0;
    padding: 4rem 1.5rem 1rem;
    background: linear-gradient(transparent, rgb(0 0 0 / 0.72));
    opacity: 0;
    transition: opacity 0.2s;
  }
  .full:hover .bar,
  .full .bar:focus-within {
    opacity: 1;
  }
  .player :global(.ctl) {
    display: grid;
    place-items: center;
    min-width: 2.25rem;
    height: 2.25rem;
    border-radius: 0.5rem;
    transition: background-color 0.18s;
  }
  .player :global(.ctl:hover) {
    background: color-mix(in oklab, currentColor 10%, transparent);
  }
  .vol:is(:hover, :focus-within) input {
    width: 4.5rem;
    opacity: 1;
    margin-inline: 0.25rem 0.5rem;
  }
  @media (hover: none) {
    .vol input {
      display: none;
    }
  }
</style>
