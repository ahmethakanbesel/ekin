<script lang="ts">
  import { untrack } from "svelte"
  import Archive from "@lucide/svelte/icons/archive"
  import Restore from "@lucide/svelte/icons/archive-restore"
  import Again from "@lucide/svelte/icons/rotate-cw"
  import Trash from "@lucide/svelte/icons/trash-2"
  import type { LibraryAsset } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { formatBytes } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { formatDateTime, formatDuration } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { libraryFileUrl, libraryUsagesQuery, listenUrl, useDeleteLibraryAsset, useRetryLibraryAsset, useUpdateLibraryAsset } from "@/queries/library"
  import Banner from "@/ui/Banner.svelte"
  import Chips from "@/ui/Chips.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Num from "@/ui/Num.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  let { asset: a, onclose, ondirty }: { asset: LibraryAsset; onclose: () => void; ondirty: (d: boolean) => void } = $props()
  const w = useWorkspace()
  const s = m.library.sheet
  const [update, retry, del] = untrack(() => [useUpdateLibraryAsset(w.id), useRetryLibraryAsset(w.id), useDeleteLibraryAsset(w.id)] as const)
  const usages = useQuery(() => ({ ...libraryUsagesQuery(w.id, a.id), enabled: a.usageCount > 0 }))
  const music = $derived(a.kind === "music")
  let deleting = $state(false)
  /** Runs a change, then says how it went. */
  async function change(run: () => Promise<unknown>, done: string) {
    try {
      await run()
      toast.success(done)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
  const form = untrack(() => useForm({
    initial: { title: a.title, description: a.description, tags: a.tags, mood: a.mood ?? "", tempo: a.tempo ? String(a.tempo) : "", author: a.credit.author, url: a.credit.url, licence: a.credit.licence },
    validate: (v) => ({
      title: !v.title.trim() ? s.titleRequired : v.title.trim().length > 200 ? s.titleTooLong : undefined,
      tempo: v.tempo !== "" && (!Number.isInteger(Number(v.tempo)) || Number(v.tempo) < 0 || Number(v.tempo) > 300) ? s.tempoInvalid : undefined,
      url: v.url.trim() && !/^https?:\/\/[^\s/]+/i.test(v.url.trim()) ? s.urlInvalid : undefined,
    }),
    submit: (v) => change(() => update.mutateAsync({ assetId: a.id, details: { title: v.title.trim(), description: v.description.trim(), tags: v.tags, mood: music ? v.mood.trim() : undefined, tempo: music ? Number(v.tempo) : undefined, credit: { author: v.author.trim(), url: v.url.trim(), licence: v.licence.trim() } } }), s.saved),
  }))
  $effect(() => { ondirty(form.dirty); return () => ondirty(false) })
  // Saving a provisional asset's details as they are is what keeps it.
  const keep = () => change(() => update.mutateAsync({ assetId: a.id, details: { title: a.title, description: a.description, tags: a.tags, mood: music ? (a.mood ?? "") : undefined, tempo: music ? (a.tempo ?? 0) : undefined, credit: a.credit } }), s.kept(a.title))
  const facts = $derived([
    a.filename && [s.facts.filename, a.filename],
    [s.facts.size, formatBytes(a.size)],
    a.width && a.height && [s.facts.dimensions, `${a.width} × ${a.height}${a.orientation ? ` · ${m.library.orientation[a.orientation]}` : ""}`],
    a.durationSeconds && [s.facts.duration, formatDuration(Math.round(a.durationSeconds))],
    [s.facts.added, formatDateTime(a.createdAt, w.ws.timezone)],
  ].filter(Boolean) as [string, string][])
</script>

<div class="grid gap-6">
  {#if a.status === "ready"}
    {#if a.kind === "music"}<audio class="w-full" controls preload="metadata" src={listenUrl(w.id, a)}></audio>
    {:else if a.kind === "video"}<!-- svelte-ignore a11y_media_has_caption --><video class="max-h-[50dvh] w-full rounded-xl bg-black" controls muted loop playsinline preload="metadata" src={libraryFileUrl(w.id, a, "main")} poster={a.hasPoster ? libraryFileUrl(w.id, a, "poster") : undefined}></video>
    {:else}<img class="max-h-[50dvh] w-full rounded-xl bg-fill object-contain" src={libraryFileUrl(w.id, a, "main")} alt={a.description || a.title} />{/if}
  {:else if a.status === "processing"}<Banner tone="work" title={s.processingTitle}>{s.processingBody}</Banner>
  {:else}
    <Banner title={s.failedTitle}>{s.failedBody}{#if a.failure}<details class="mt-1.5"><summary class="cursor-pointer font-medium">{s.technical}</summary><p class="mt-1 font-mono text-xs break-words">{a.failure}</p></details>{/if}{#snippet action()}{#if w.canEdit}<button class="btn btn-quiet btn-sm" disabled={retry.isPending} onclick={() => change(() => retry.mutateAsync(a.id), s.retried(a.title))}><Again />{s.retry}</button>{/if}{/snippet}</Banner>
  {/if}
  {#if a.provisional}<Banner tone="muted" title={s.provisionalTitle}>{s.provisionalBody}{#snippet action()}{#if w.canEdit}<button class="btn btn-quiet btn-sm" disabled={update.isPending} onclick={keep}>{s.keep}</button>{/if}{/snippet}</Banner>{/if}
  <dl class="rows text-sm">{#each facts as [k, v] (k)}<div class="flex justify-between gap-4 py-2"><dt class="text-muted">{k}</dt><dd class="min-w-0 text-right break-words">{v}</dd></div>{/each}</dl>
  {#if a.sourceUrl || a.originalUrl}<p class="flex flex-wrap gap-4 text-sm"><span class="text-muted">{s.source}</span>{#if a.sourceUrl}<a class="link" href={a.sourceUrl} target="_blank" rel="noreferrer">{s.sourcePage}</a>{/if}{#if a.originalUrl}<a class="link" href={a.originalUrl} target="_blank" rel="noreferrer">{s.originalFile}</a>{/if}</p>{/if}
  <section aria-label={s.usedIn}>
    <h3>{s.usedIn} <span class="font-normal text-muted">· {s.usedInCount(a.usageCount)}</span></h3>
    {#if usages.data?.length}<ul class="mt-1.5 grid gap-1 text-sm">{#each usages.data as u (u.deliverableId + u.revision)}<li>{#if u.storyTitle}<a class="link" href={w.href(`stories/${u.storyId}`)}>{u.storyTitle}</a>{:else}<span class="text-muted">{s.deletedStory}</span>{/if} <span class="text-muted">{s.usage(u.revision, formatDateTime(u.usedAt, w.ws.timezone))}</span></li>{/each}</ul>{/if}
  </section>
  <form novalidate onsubmit={form.submit} class="border-t border-line pt-6">
    <fieldset disabled={!w.canEdit} class="grid gap-5">
      <h3>{s.details}</h3>
      <Text {form} name="title" label={s.titleLabel} maxlength={200} />
      <Text {form} name="description" rows={3} label={s.descriptionLabel} hint={s.descriptionHint} maxlength={2000} />
      <Row label={s.tagsLabel}>{#snippet children({ id })}<Chips {id} value={form.values.tags} onchange={(t) => (form.values.tags = t)} max={20} normalize={(t) => t.trim().toLowerCase()} disabled={!w.canEdit} placeholder={s.tagsAdd} />{/snippet}</Row>
      {#if music}
        <div class="grid gap-5 sm:grid-cols-2">
          <Text {form} name="mood" label={s.moodLabel} placeholder={s.moodPlaceholder} maxlength={100} />
          <Row label={s.tempoLabel} error={form.error("tempo")}>{#snippet children(x)}<Num {...x} min={0} max={300} value={form.values.tempo} onchange={(v) => (form.values.tempo = v)} onblur={() => form.touch("tempo")} />{/snippet}</Row>
        </div>
      {/if}
      <div><h3>{s.creditTitle}</h3><p class="mt-0.5 text-sm text-muted">{s.creditHint}</p></div>
      <div class="grid gap-5 sm:grid-cols-2"><Text {form} name="author" label={s.authorLabel} maxlength={300} /><Text {form} name="licence" label={s.licenceLabel} maxlength={300} /></div>
      <Text {form} name="url" type="url" label={s.urlLabel} placeholder="https://" maxlength={300} />
      {#if w.canEdit}<button class="btn btn-ink justify-self-start" disabled={form.submitting || !form.dirty}>{#if form.submitting}<span class="spinner"></span>{/if}{s.save}</button>{/if}
    </fieldset>
  </form>
  {#if w.canEdit}
    <div class="flex flex-wrap items-center gap-2 border-t border-line pt-6">
      <button class="btn btn-quiet" disabled={update.isPending} onclick={() => change(() => update.mutateAsync({ assetId: a.id, archived: !a.archivedAt }), a.archivedAt ? s.unarchived(a.title) : s.archived(a.title))}>{#if a.archivedAt}<Restore />{s.unarchive}{:else}<Archive />{s.archive}{/if}</button>
      <button class="btn btn-red" onclick={() => (deleting = true)}><Trash />{s.delete}</button>
      {#if !a.archivedAt}<p class="w-full text-sm text-muted">{s.archiveHint}</p>{/if}
    </div>
  {/if}
</div>
<Confirm bind:open={deleting} title={s.deleteTitle} body={s.deleteBody(a.title)} action={s.delete} run={async () => { if ((await change(() => del.mutateAsync(a.id), s.deleted(a.title))) === false) return false; onclose() }} />
