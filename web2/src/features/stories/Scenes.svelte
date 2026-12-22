<script lang="ts">
  import Note from "@lucide/svelte/icons/message-square"
  import type { Revision } from "@/api/client"
  import { m } from "@/i18n"
  import { parseScenes, sceneAt, useArtifactText, type ArtifactRef } from "./artifacts"
  import Markdown from "./Markdown.svelte"
  import { formatTimestamp } from "./model"
  import type { Pin } from "./notes.svelte"
  import type { Player } from "./player.svelte"
  import TextState from "./TextState.svelte"
  /** The script beside its video: the scene being played is marked, a time plays from there, and notes sit on the scene they are about. */
  let { a, revision, lang, pins, player }: { a: ArtifactRef; revision: Revision; lang: string; pins: Pin[]; player?: Player } = $props()
  const script = useArtifactText(() => ({ a, name: "script.md", has: revision.artifacts.includes("script.md") }))
  const parsed = $derived(script.data !== undefined ? parseScenes(script.data) : undefined)
  const active = $derived(parsed && player && !(player.paused && player.time === 0) ? sceneAt(parsed.scenes, player.time) : -1)
</script>

{#if script.data === undefined}<TextState query={script} />
{:else if !parsed}<Markdown source={script.data} {lang} class="text-[0.9375rem]" />
{:else}
  {#if parsed.intro}<Markdown source={parsed.intro} {lang} class="mb-3 text-sm text-muted" />{/if}
  <ol class="-mx-2.5">
    {#each parsed.scenes as s, i (i)}
      {const marks = $derived(pins.filter((p) => sceneAt(parsed.scenes, p.at) === i))}
      <li aria-current={i === active ? "time" : undefined} class="grid grid-cols-[2.75rem_minmax(0,1fr)] gap-x-2 rounded-xl px-2.5 py-2 transition-colors duration-300 aria-[current]:bg-blue-soft">
        {#if player}<button class="link num self-start text-left text-sm" aria-label={m.preview.seek(formatTimestamp(s.at))} onclick={() => player.playFrom(s.at)}>{formatTimestamp(s.at)}</button>{:else}<span class="num text-sm text-muted">{formatTimestamp(s.at)}</span>{/if}
        <div class="min-w-0">
          {#if s.label}<span class="text-xs text-muted" {lang}>{s.label}</span>{/if}
          <Markdown source={s.body} {lang} class="text-[0.9375rem]" />
          {#each marks as p, j (j)}<div class={["mt-2 rounded-lg px-2.5 py-1.5 text-sm", p.unsent ? "bg-blue-soft" : "bg-fill"]}><p class="flex items-center gap-1.5 text-xs text-muted"><Note class="size-3.5!" />{p.label}</p>{#if p.text}<p {lang}>“{p.text}”</p>{/if}</div>{/each}
        </div>
      </li>
    {/each}
  </ol>
{/if}
