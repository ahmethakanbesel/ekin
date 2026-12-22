<script lang="ts">
  import { untrack } from "svelte"
  import Up from "@lucide/svelte/icons/upload"
  import Find from "@lucide/svelte/icons/search"
  import Books from "@lucide/svelte/icons/library"
  import type { DocumentStatus } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useFileDrop } from "@/lib/drop.svelte"
  import { formatBytes, formatInteger } from "@/lib/format"
  import { useInfiniteQuery } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { formatDateTime } from "@/lib/time"
  import type { Tone } from "@/lib/tones"
  import { documentsQuery } from "@/queries/documents"
  import Badge from "@/ui/Badge.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import More from "@/ui/More.svelte"
  import Note from "@/ui/Note.svelte"
  import Search from "@/ui/Search.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Uploads from "@/ui/Uploads.svelte"
  import DocMenu from "./DocMenu.svelte"
  import { validateKnowledgeSearch } from "./search"
  import { tokensLabel } from "./tokens"
  import { ACCEPTED_EXTENSIONS, useUploads } from "./use-uploads"
  const w = useWorkspace()
  const t = m.knowledge
  const q = $derived(validateKnowledgeSearch(route.search).q ?? "")
  const list = useInfiniteQuery(() => documentsQuery(w.id, { q }))
  const uploads = untrack(() => useUploads(w.id))
  const drop = useFileDrop(() => w.canEdit, uploads.add)
  let input = $state<HTMLInputElement>()
  const some = $derived(q !== "" || !!list.data?.length)
  const tone: Record<DocumentStatus, Tone> = { pending: "info", ready: "success", failed: "danger" }
</script>

{#snippet add()}{#if w.canEdit}<button class="btn btn-ink" onclick={() => input?.click()}><Up />{t.upload}</button>{/if}{/snippet}

<div class="page">
  <Head title={t.title} description={t.description}>{#snippet actions()}{#if some}{@render add()}{/if}{/snippet}</Head>
  {#if w.canEdit}<input bind:this={input} type="file" multiple hidden accept={ACCEPTED_EXTENSIONS.join(",")} onchange={(e) => { if (e.currentTarget.files) uploads.add(e.currentTarget.files); e.currentTarget.value = "" }} />{:else}<Note text={t.readOnlyHint} />{/if}
  <Uploads queue={uploads} over={drop.over} hint={t.dropTitle} />
  {#if some}<div class="mb-5 max-w-md"><Search value={q} onchange={(s) => setSearch({ q: s || undefined })} label={t.search} placeholder={t.searchPlaceholder} /></div>{/if}
  {#if list.isPending}<Skel />
  {:else if list.isLoadingError}<Failed error={list.error} retry={() => list.refetch()} />
  {:else if !list.data?.length && q}<Empty icon={Find} title={m.common.noMatch(q)} body={m.common.noMatchBody} />
  {:else if !list.data?.length}<Empty icon={Books} title={t.emptyTitle} body={w.canEdit ? t.emptyBody : t.emptyBodyReadOnly}>{@render add()}{#if w.canEdit}<p class="w-full text-sm text-muted">{t.dropHint}</p>{/if}</Empty>
  {:else}
    <div class={["panel scroll px-5 transition-opacity", list.isPlaceholderData && "opacity-60"]} aria-busy={list.isPlaceholderData || undefined}>
      <table class="table [&_tr:last-child_td]:border-b-0">
        <thead><tr><th>{t.columns.title}</th><th class="max-md:hidden">{t.columns.format}</th><th class="n max-md:hidden">{t.columns.pages}</th><th class="n max-lg:hidden">{t.columns.tokens}</th><th class="n max-lg:hidden">{t.columns.size}</th><th>{t.columns.status}</th><th class="max-xl:hidden">{t.columns.uploaded}</th><th><span class="sr-only">{m.common.actions}</span></th></tr></thead>
        <tbody>
          {#each list.data as d (d.id)}
            {const ready = $derived(d.status === "ready")}
            <tr>
              <td class="max-w-[28rem] min-w-44"><a class="line-clamp-2 font-medium hover:underline" href={w.href(`knowledge/${d.id}`)}>{d.title}</a><p class="truncate text-sm text-muted">{d.filename}</p>{#if d.status === "failed" && d.failure}<p class="truncate text-sm text-red" title={d.failure}>{d.failure}</p>{/if}</td>
              <td class="max-md:hidden">{m.values.documentFormat[d.format] ?? d.format}</td>
              <td class="n max-md:hidden">{ready ? formatInteger(d.pageCount) : m.common.none}</td>
              <td class="n whitespace-nowrap max-lg:hidden">{ready ? tokensLabel(d.tokens) : m.common.none}</td>
              <td class="n whitespace-nowrap max-lg:hidden">{formatBytes(d.size)}</td>
              <td><Badge text={t.status[d.status]} tone={tone[d.status]} busy={d.status === "pending"} /></td>
              <td class="num whitespace-nowrap max-xl:hidden">{formatDateTime(d.createdAt, w.ws.timezone)}</td>
              <td class="w-10 text-right">{#if w.canEdit}<DocMenu doc={d} listed />{/if}</td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <More query={list} />
  {/if}
</div>
