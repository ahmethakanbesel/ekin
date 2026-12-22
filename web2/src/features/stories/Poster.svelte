<script lang="ts">
  import File from "@lucide/svelte/icons/file-text"
  import Pull from "@lucide/svelte/icons/git-pull-request"
  import type { Story } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { now } from "@/lib/now.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { pipelineHue } from "@/lib/tones"
  import { artifactUrl } from "@/queries/stories"
  import Check from "@lucide/svelte/icons/check"
  import { deliverableLabel, failureSummary, measuredLength, measuredWords } from "./model"
  import Status from "./Status.svelte"
  /** One story in the list: its cover, what it is and where it stands. */
  let { story: s, pipeline, picked, ontoggle }: { story: Story; pipeline?: string; picked: boolean; ontoggle?: (range: boolean) => void } = $props()
  const w = useWorkspace()
  const lead = $derived(s.deliverables.find((d) => d.role === "lead") ?? s.deliverables[0])
  const paper = $derived(lead?.kind === "article" || lead?.kind === "change")
  const hue = $derived(pipelineHue(s.pipelineId))
  const wide = $derived(lead?.video?.orientation === "horizontal")
  const src = $derived(lead && !paper && lead.revision > 0 && lead.stage !== "script" ? artifactUrl(w.id, s.id, lead.id, lead.revision, "poster.jpg") : undefined)
  const failed = $derived(s.deliverables.find((d) => d.status === "failed"))
  const others = $derived(s.deliverables.filter((d) => d !== lead))
  let broken = $state<string>()
</script>

<article class={["card group relative flex h-full flex-col", picked && "picked"]} aria-labelledby="s-{s.id}" style="--hue:{hue.color}">
  <a class="cover relative block overflow-hidden rounded-2xl" href={w.href(`stories/${s.id}`)} tabindex="-1" aria-hidden="true">
    {#if paper}
      <span class="sheet"><span class="mb-3 flex items-center gap-1.5 text-xs text-muted">{#if lead?.kind === "change"}<Pull class="size-3.5!" />{:else}<File class="size-3.5!" />{/if}{m.values.kind[lead!.kind]}{measuredWords(lead?.measured) ? ` · ${measuredWords(lead?.measured)}` : ""}</span><span class="line-clamp-4 text-lg leading-snug font-semibold" lang={s.language}>{s.title}</span>{#if s.angle}<span class="mt-2 line-clamp-5 text-sm text-muted" lang={s.language}>{s.angle}</span>{/if}</span>
    {:else}
      {#if src && broken !== src}<img {src} alt="" loading="lazy" decoding="async" class={["size-full", wide ? "object-contain" : "object-cover"]} onerror={() => (broken = src)} />
      {:else}<span class="absolute inset-0 grid place-items-center p-6 text-center text-lg leading-snug font-semibold text-balance text-white" lang={s.language}>{s.title}</span>{/if}
      <span class="badge absolute right-2.5 bottom-2.5 bg-black/60 text-white">{m.values.format[lead?.video?.format ?? "short"]}{measuredLength(lead?.measured) ? ` · ${measuredLength(lead?.measured)}` : ""}{lead?.stage === "script" ? ` · ${m.stories.scriptStage}` : ""}</span>
    {/if}
  </a>
  {#if ontoggle}<button class="tick" role="checkbox" aria-checked={picked} aria-label={m.stories.batch.select(s.title)} onclick={(e) => ontoggle(e.shiftKey)}><Check strokeWidth={3} /></button>{/if}
  <div class="flex flex-1 flex-col px-1 pt-3">
    {#if lead}<div class="mb-1.5"><Status status={lead.status} revision={lead.revision} /></div>{/if}
    <h2 id="s-{s.id}" class="line-clamp-2 leading-snug font-semibold"><a class="hover:text-blue-ink" href={w.href(`stories/${s.id}`)} lang={s.language}>{s.title}</a></h2>
    {#if others.length}<ul class="mt-1.5 grid gap-1 text-sm text-muted">{#each others as d (d.id)}<li>{m.stories.otherOutput(deliverableLabel(d))} · {m.stories.status[d.status] ?? d.status}</li>{/each}</ul>{/if}
    {#if failed}<p class="mt-1.5 text-sm text-red">{failureSummary(failed).what}</p>{/if}
    <p class="mt-auto truncate pt-2 text-sm text-muted"><span class={["mr-1.5 inline-block size-2 rounded-full", hue.bg]}></span>{#if s.pipelineId && pipeline}<a class="hover:text-ink hover:underline" href={w.href(`pipelines/${s.pipelineId}`)}>{pipeline}</a>{:else}{s.pipelineId ? m.stories.deletedPipeline : m.stories.adhoc}{/if} · <span title={m.values.language[s.language] ?? s.language}>{s.language.toUpperCase()}</span> · <span title={formatDateTime(s.createdAt, w.ws.timezone)}>{formatRelative(s.createdAt, now())}</span></p>
  </div>
</article>

<style>
  .cover {
    aspect-ratio: 4 / 5;
    background: radial-gradient(120% 70% at 70% 20%, color-mix(in oklab, var(--hue) 60%, #15171d), color-mix(in oklab, var(--hue) 25%, #101116) 65%, #0c0d10);
    transition: box-shadow 0.35s, translate 0.45s var(--settle);
  }
  .cover::after {
    content: "";
    position: absolute;
    inset: 0;
    border-radius: inherit;
    box-shadow: inset 0 0 0 1px color-mix(in oklab, var(--c-ink) 10%, transparent);
  }
  .cover:has(.sheet) {
    background: color-mix(in oklab, var(--hue) 12%, var(--c-fill));
  }
  .sheet {
    position: absolute;
    inset: 1.25rem 1.25rem -1rem;
    display: flex;
    flex-direction: column;
    border-radius: 0.6rem;
    background: var(--c-surface);
    padding: 1.1rem 1.15rem;
    box-shadow: 0 1px 2px rgb(0 0 0 / 0.08), 0 10px 26px rgb(20 24 40 / 0.1);
    transition: translate 0.45s var(--settle);
  }
  @media (hover: hover) {
    .card:hover .cover {
      translate: 0 -3px;
      box-shadow: 0 14px 30px rgb(20 24 40 / 0.14);
    }
    .card:hover .sheet {
      translate: 0 -5px;
    }
  }
  .picked .cover {
    outline: 3px solid var(--c-blue);
    outline-offset: 3px;
  }
  .tick {
    position: absolute;
    top: 0.7rem;
    left: 0.7rem;
    display: grid;
    place-items: center;
    width: 1.6rem;
    height: 1.6rem;
    border-radius: 0.5rem;
    border: 1.5px solid rgb(255 255 255 / 0.9);
    background: rgb(20 22 30 / 0.42);
    color: transparent;
    transition: background-color 0.18s, opacity 0.18s, scale 0.3s var(--spring);
  }
  .tick::before {
    content: "";
    position: absolute;
    inset: -0.55rem;
  }
  .tick:active {
    scale: 0.86;
  }
  .tick[aria-checked="true"] {
    background: var(--c-blue);
    color: #fff;
  }
</style>
