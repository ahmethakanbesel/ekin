<script lang="ts">
  import { untrack } from "svelte"
  import Down from "@lucide/svelte/icons/download"
  import Msg from "@lucide/svelte/icons/message-square"
  import Pencil from "@lucide/svelte/icons/pencil"
  import type { Deliverable, Revision, Thumbnail } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { integrationsQuery } from "@/queries/integrations"
  import { useEditThumbnail, usePickThumbnail } from "@/queries/stories"
  import Badge from "@/ui/Badge.svelte"
  import { fileUrl, parseMetadata, useArtifactText, type ArtifactRef } from "./artifacts"
  /** A long video's thumbnail variants, each also at the size a phone's feed shows it. An editor picks the one that goes out and rewords them. */
  let { deliverable: d, revision: r, a, canEdit, onnote }: { deliverable: Deliverable; revision: Revision; a: ArtifactRef; canEdit: boolean; onnote?: () => void } = $props()
  const w = useWorkspace()
  const t = m.thumbnails
  const pick = untrack(() => usePickThumbnail(a.workspaceId, a.storyId, d.id))
  const edit = untrack(() => useEditThumbnail(a.workspaceId, a.storyId, d.id))
  const metadata = useArtifactText(() => ({ a, name: "metadata.json", has: r.artifacts.includes("metadata.json") }))
  const integrations = useQuery(() => integrationsQuery(w.id))
  const thumbs = $derived(r.thumbnails!)
  const latest = $derived(r.number === d.revision)
  const canPick = $derived(canEdit && latest && ["review", "finalizing", "ready"].includes(d.status))
  const canReword = $derived(canEdit && latest && d.status === "review")
  const chosen = $derived(thumbs.variants.some((v) => v.n === d.thumbnail) ? d.thumbnail : thumbs.recommended)
  const redrawing = $derived(latest && d.status === "rendering")
  const hint = $derived(!latest ? t.olderHint : redrawing ? t.redrawingHint : d.status === "published" ? t.publishedHint : canPick ? t.pickHint : t.readHint)
  let rewording = $state<number>()
  let words = $state("")
  const problem = $derived.by(() => {
    const n = words.trim().split(/\s+/).filter(Boolean).length
    return !n ? t.emptyWords : n > 5 ? t.tooManyWords(n, 5) : [...words.trim()].length > 60 ? t.tooLong(60) : undefined
  })
  function save(e: SubmitEvent, v: Thumbnail) {
    e.preventDefault()
    if (!problem) edit.mutate({ n: v.n, revision: r.number, text: words.trim() }, { onSuccess: () => (rewording = undefined) })
  }
</script>

<div class="grid gap-4" aria-busy={redrawing || undefined}>
  <p class="text-sm text-muted" role={redrawing ? "status" : undefined}>{hint}</p>
  <ul class="grid gap-5" role={canPick ? "radiogroup" : undefined} aria-label={canPick ? t.pickLabel : undefined}>
    {#each thumbs.variants as v (v.n)}
      {const on = $derived(latest && v.n === chosen)}
      <li role={canPick ? "presentation" : undefined}>
        <div class="mb-2 flex items-center gap-2 text-sm"><span class="min-w-0 flex-1 truncate font-medium">{t.variant(v.n)} <span class="font-normal text-muted">· {v.concept}</span></span>{#if on && d.status === "published"}<Badge text={t.uploaded} tone="success" />{:else if on && canPick}<Badge text={t.goesOut} tone="attention" />{:else if v.n === thumbs.recommended}<Badge text={t.recommended} />{/if}<a class="btn btn-bare btn-icon btn-sm" href={fileUrl(a, `thumb-${v.n}.jpg`, true)} download="thumbnail-{v.n}.jpg" aria-label={t.download(v.n)}><Down /></a></div>
        <svelte:element this={canPick ? "button" : "div"} role={canPick ? "radio" : undefined} aria-checked={canPick ? on : undefined} aria-label={canPick ? t.variant(v.n) : undefined} disabled={canPick ? pick.isPending : undefined} class={["block w-full overflow-hidden rounded-xl ring-offset-2 ring-offset-surface transition-shadow", on && "ring-2 ring-blue", canPick && !on && "hover:ring-2 hover:ring-line"]} onclick={canPick ? () => pick.mutate(v.n) : undefined}><img src={fileUrl(a, `thumb-${v.n}.jpg`)} alt={t.alt(v.n, v.text)} loading="lazy" width="1280" height="720" class="aspect-video w-full object-cover" /></svelte:element>
        <div class="mt-2.5 flex gap-2.5" aria-hidden="true"><img src={fileUrl(a, `thumb-${v.n}.jpg`)} alt="" loading="lazy" class="aspect-video h-12 rounded-md object-cover" /><div class="min-w-0 text-xs"><p class="line-clamp-2 font-medium" lang={d.language}>{parseMetadata(metadata.data)?.title || t.untitled}</p><p class="text-muted">{integrations.data?.youtube.channelTitle || w.ws.name}</p></div></div>
        {#if rewording === v.n}
          <form class="mt-2 grid gap-1.5" onsubmit={(e) => save(e, v)}><!-- svelte-ignore a11y_autofocus --><input class="input" autofocus aria-label={t.wordsLabel(v.n)} lang={d.language} maxlength="60" bind:value={words} disabled={edit.isPending} aria-invalid={!!problem || undefined} onkeydown={(e) => { if (e.key === "Escape") { e.stopPropagation(); rewording = undefined; edit.reset() } }} />
            <p class={["text-xs", problem || edit.error ? "text-red" : "text-muted"]}>{edit.error ? errorMessage(edit.error) : (problem ?? t.wordsHint(5))}</p>
            <div class="flex gap-1.5"><button class="btn btn-ink btn-sm" disabled={!!problem || edit.isPending}>{t.save}</button><button type="button" class="btn btn-bare btn-sm" onclick={() => { rewording = undefined; edit.reset() }}>{m.annotation.cancel}</button></div></form>
        {:else}<p class="mt-2 flex items-center gap-1 text-sm"><span class="text-muted">{t.words}:</span> <span lang={d.language}>{v.text}</span>{#if canReword}<button class="btn btn-bare btn-icon btn-sm" aria-label={t.edit(v.n)} onclick={() => { rewording = v.n; words = v.text }}><Pencil /></button>{/if}</p>{/if}
      </li>
    {/each}
  </ul>
  {#if pick.error}<p role="alert" class="text-sm text-red">{errorMessage(pick.error)}</p>{/if}
  <div class="flex flex-wrap gap-2">{#if onnote && latest}<button class="btn btn-quiet btn-sm" onclick={onnote}><Msg />{t.note}</button>{/if}<a class="btn btn-bare btn-sm" href={fileUrl(a, "thumbnails.zip", true)} download="thumbnails.zip"><Down />{t.downloadAll}</a></div>
</div>
