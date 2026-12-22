<script lang="ts">
  import { untrack } from "svelte"
  import Up from "@lucide/svelte/icons/upload"
  import Find from "@lucide/svelte/icons/search"
  import Images from "@lucide/svelte/icons/images"
  import Music from "@lucide/svelte/icons/music"
  import Film from "@lucide/svelte/icons/film"
  import Photo from "@lucide/svelte/icons/image"
  import Alert from "@lucide/svelte/icons/circle-alert"
  import Play from "@lucide/svelte/icons/play"
  import Pause from "@lucide/svelte/icons/pause"
  import type { LibraryAsset } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useFileDrop } from "@/lib/drop.svelte"
  import { useInfiniteQuery } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { formatDuration } from "@/lib/time"
  import { libraryFileUrl, libraryQuery, listenUrl } from "@/queries/library"
  import Badge from "@/ui/Badge.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import More from "@/ui/More.svelte"
  import Note from "@/ui/Note.svelte"
  import Search from "@/ui/Search.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Tick from "@/ui/Tick.svelte"
  import Uploads from "@/ui/Uploads.svelte"
  import Asset from "./Asset.svelte"
  import { LIBRARY_TABS, validateLibrarySearch } from "./search"
  import { ACCEPTED_EXTENSIONS, useUploads } from "./use-uploads"
  const w = useWorkspace()
  const t = m.library
  const search = $derived(validateLibrarySearch(route.search))
  const tab = $derived(search.kind ?? "all")
  const q = $derived(search.q ?? "")
  const archived = $derived(!!search.archived)
  const list = useInfiniteQuery(() => libraryQuery(w.id, { kind: tab, q, archived }))
  const uploads = untrack(() => useUploads(w.id))
  const drop = useFileDrop(() => w.canEdit, uploads.add)
  let input = $state<HTMLInputElement>()
  const some = $derived(q !== "" || tab !== "all" || archived || !!list.data?.length)
  const icons = { music: Music, video: Film, photo: Photo }
  let hover = $state<string>()

  // One tune at a time; it stops when the page is left.
  let playing = $state<string>()
  let audio: HTMLAudioElement | undefined
  function listen(a: LibraryAsset) {
    if (!audio) {
      audio = new Audio()
      audio.onended = audio.onpause = () => (playing = undefined)
    }
    if (playing === a.id) return audio.pause()
    audio.src = listenUrl(w.id, a)
    audio.play().then(() => (playing = a.id), () => (playing = undefined))
  }
  $effect(() => () => audio?.pause())
  const meta = (a: LibraryAsset) => [t.kind[a.kind], a.durationSeconds && a.kind !== "video" ? formatDuration(Math.round(a.durationSeconds)) : "", a.orientation ? t.orientation[a.orientation] : a.mood, t.origin[a.origin], a.usageCount > 0 && t.uses(a.usageCount)].filter(Boolean).join(" · ")
</script>

{#snippet add()}{#if w.canEdit}<button class="btn btn-ink" onclick={() => input?.click()}><Up />{t.upload}</button>{/if}{/snippet}

<div class="page">
  <Head title={t.title} description={t.description}>{#snippet actions()}{#if some}{@render add()}{/if}{/snippet}</Head>
  {#if w.canEdit}<input bind:this={input} type="file" multiple hidden accept={ACCEPTED_EXTENSIONS.join(",")} onchange={(e) => { if (e.currentTarget.files) uploads.add(e.currentTarget.files); e.currentTarget.value = "" }} />{:else}<Note text={t.readOnlyHint} />{/if}
  <Uploads queue={uploads} over={drop.over} hint={t.dropTitle} />
  {#if some}
    <div class="mb-6 flex flex-wrap items-center gap-x-5 gap-y-3">
      <Segmented name={t.kinds} value={tab} onpick={(k) => setSearch({ kind: k === "all" ? undefined : k })} items={LIBRARY_TABS.map((k) => ({ id: k, text: t.tabs[k] }))} />
      <div class="w-72 max-w-full"><Search value={q} onchange={(s) => setSearch({ q: s || undefined })} label={t.search} placeholder={t.searchPlaceholder} /></div>
      <Tick text={t.showArchived} checked={archived} onchange={(on) => setSearch({ archived: on || undefined })} />
    </div>
  {/if}
  {#if list.isPending}<div class="wall" aria-busy="true" aria-label={m.common.loading}>{#each { length: 10 } as _, i (i)}<div class="skel aspect-video"></div>{/each}</div>
  {:else if list.isLoadingError}<Failed error={list.error} retry={() => list.refetch()} />
  {:else if !list.data?.length && q}<Empty icon={Find} title={m.common.noMatch(q)} body={m.common.noMatchBody} />
  {:else if !list.data?.length && (tab !== "all" || archived)}<Empty icon={tab === "all" ? Images : icons[tab]} title={tab === "all" ? t.emptyArchived : t.emptyKind[tab]} body={w.canEdit ? t.dropHint : t.emptyBodyReadOnly} />
  {:else if !list.data?.length}<Empty icon={Images} title={t.emptyTitle} body={w.canEdit ? t.emptyBody : t.emptyBodyReadOnly}>{@render add()}</Empty>
  {:else}
    <ul class={["wall transition-opacity", list.isPlaceholderData && "opacity-60"]} aria-busy={list.isPlaceholderData || undefined}>
      {#each list.data as a (a.id)}
        {const Icon = $derived(a.status === "failed" ? Alert : icons[a.kind])}
        {const ready = $derived(a.status === "ready")}
        <li class="group relative min-w-0" onpointerenter={() => (hover = a.id)} onpointerleave={() => (hover = undefined)}>
          <div class="relative grid aspect-video place-items-center overflow-hidden rounded-xl bg-fill text-muted transition-shadow group-hover:shadow-float [&_svg]:size-6!">
            {#if ready && a.hasPoster}
              {#if hover === a.id && a.kind === "video"}<video class="size-full object-cover" src={libraryFileUrl(w.id, a, "main")} poster={libraryFileUrl(w.id, a, "poster")} muted loop autoplay playsinline></video>
              {:else}<img class="size-full object-cover" src={libraryFileUrl(w.id, a, "poster")} alt="" loading="lazy" />{/if}
            {:else if a.status === "processing"}<span class="spinner size-6!"></span>
            {:else}<Icon />{/if}
            {#if a.kind === "video" && ready}<span class="num absolute right-2 bottom-2 rounded-md bg-black/65 px-1.5 text-xs text-white">{formatDuration(Math.round(a.durationSeconds ?? 0))}</span>{/if}
          </div>
          <div class="mt-2.5 flex items-start gap-2">
            <div class="min-w-0 flex-1">
              <button class="block max-w-full truncate text-left font-medium after:absolute after:inset-0 after:rounded-xl" aria-label={t.open(a.title)} onclick={() => setSearch({ asset: a.id })}>{a.title}</button>
              <p class="truncate text-sm text-muted">{meta(a)}</p>
              {#if !ready || a.provisional || a.archivedAt}<p class="mt-1.5 flex flex-wrap gap-1.5">{#if !ready}<Badge text={t.status[a.status]} tone={a.status === "failed" ? "danger" : "info"} />{/if}{#if a.provisional}<Badge text={t.draftBadge} />{/if}{#if a.archivedAt}<Badge text={t.archivedBadge} tone="muted" />{/if}</p>{/if}
            </div>
            {#if a.kind === "music" && ready}<button class="btn btn-quiet btn-icon relative rounded-full! [&_svg]:fill-current" aria-pressed={playing === a.id} aria-label={playing === a.id ? t.pause(a.title) : t.play(a.title)} onclick={() => listen(a)}>{#if playing === a.id}<Pause />{:else}<Play />{/if}</button>{/if}
          </div>
        </li>
      {/each}
    </ul>
    <More query={list} />
  {/if}
</div>
<Asset id={search.asset} onclose={() => setSearch({ asset: undefined })} />

<style>
  .wall {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 14.5rem), 1fr));
    gap: 1.75rem 1.25rem;
  }
</style>
