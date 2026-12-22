<script lang="ts">
  import Down from "@lucide/svelte/icons/download"
  import type { Deliverable, Revision } from "@/api/client"
  import { m } from "@/i18n"
  import { fileUrl, parseMetadata, useArtifactText, videoFile, type ArtifactRef } from "./artifacts"
  import { formatTimestamp } from "./model"
  import type { Player } from "./player.svelte"
  import Tags from "./Tags.svelte"
  import TextState from "./TextState.svelte"
  /** A revision's metadata (chapters play the video), its narration and its files. */
  let { a, deliverable: d, revision, player }: { a: ArtifactRef; deliverable: Deliverable; revision: Revision; player: Player } = $props()
  const has = (n: string) => revision.artifacts.includes(n)
  const video = $derived(d.kind === "video")
  const metadata = useArtifactText(() => ({ a, name: "metadata.json", has: d.kind === "video" && has("metadata.json") }))
  const meta = $derived(parseMetadata(metadata.data))
  // The agent's packed working directory is internal and not served.
  const files = $derived(revision.artifacts.filter((n) => !n.endsWith(".tar.gz")))
</script>

<div class="grid gap-6">
  {#if video && has("metadata.json")}
    {#if metadata.data === undefined}<TextState query={metadata} />
    {:else if !meta}<pre class="text-xs whitespace-pre-wrap" lang={d.language}>{metadata.data}</pre>
    {:else}
      <div class="grid gap-3" lang={d.language}>
        {#if meta.title}<p class="font-medium">{meta.title}</p>{/if}
        {#if meta.description}<p class="text-sm whitespace-pre-line text-muted">{meta.description}</p>{/if}
        {#if meta.tags.length}<Tags tags={meta.tags} label={m.preview.tags} lang={d.language} />{/if}
        {#if meta.chapters.length}<div><h3 class="mb-1.5 text-sm text-muted" lang="en">{m.preview.chapters}</h3><ol>{#each meta.chapters as c, i (i)}<li><button class="flex w-full gap-3 rounded-lg py-1 text-left text-sm hover:text-blue-ink disabled:pointer-events-none" disabled={!videoFile(revision)} title={m.preview.seek(formatTimestamp(c.at))} onclick={() => player.playFrom(c.at)}><span class="num w-10 text-blue-ink">{formatTimestamp(c.at)}</span>{c.title}</button></li>{/each}</ol></div>{/if}
      </div>
    {/if}
  {/if}
  {#if video && has("narration.wav")}
    <!-- The script is the narration's transcript. -->
    <!-- svelte-ignore a11y_media_has_caption -->
    <div><h3 class="mb-2 text-sm text-muted">{m.preview.narration}</h3><audio controls preload="none" class="h-10 w-full" src={fileUrl(a, "narration.wav")}></audio></div>
  {/if}
  {#if files.length}<div><h3 class="mb-1.5 text-sm text-muted">{m.preview.files}</h3><ul class="grid gap-0.5">{#each files as f (f)}<li><a class="link inline-flex items-center gap-2 py-0.5 text-sm break-all" href={fileUrl(a, f, true)} download={f} aria-label={m.preview.download(f)}><Down class="size-3.5!" />{f}</a></li>{/each}</ul></div>{/if}
</div>
