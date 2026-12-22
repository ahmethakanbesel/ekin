<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus"
  import Palette from "@lucide/svelte/icons/palette"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { templatesQuery } from "@/queries/templates"
  import Banner from "@/ui/Banner.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Note from "@/ui/Note.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Card from "./Card.svelte"
  import { draftsOf } from "./drafts.svelte"
  import Generate from "./Generate.svelte"
  import { TEMPLATE_TABS } from "./model"
  import { validateTemplatesSearch } from "./search"
  import Strip from "./Strip.svelte"
  const w = useWorkspace()
  const t = m.templates
  const tab = $derived(validateTemplatesSearch(route.search).kind ?? "all")
  const list = useQuery(() => templatesQuery(w.id))
  const shown = $derived(list.data?.filter((x) => tab === "all" || x.kinds.includes(tab)) ?? [])
  let generating = $state(false)
</script>

<div class="page">
  <Head title={t.title} description={t.description}>{#snippet actions()}{#if w.canEdit}<button class="btn btn-quiet" onclick={() => (generating = true)}>{t.draft}</button><a class="btn btn-ink" href={w.href("templates/new")}><Plus />{t.new}</a>{/if}{/snippet}</Head>
  {#if !w.canEdit}<Note text={t.readOnlyHint} />{/if}
  {#each draftsOf(w.id) as d (d.jobId)}<div class="mb-4" role="status"><Banner tone="work" title={t.generate.drafting(d.channel)}>{t.generate.draftingBody}</Banner></div>{/each}
  <div class="mb-6"><Segmented name={t.kinds} value={tab} onpick={(k) => setSearch({ kind: k === "all" ? undefined : k })} items={TEMPLATE_TABS.map((k) => ({ id: k, text: t.tabs[k] }))} /></div>
  {#if list.isPending}<div class="wall" aria-busy="true" aria-label={m.common.loading}>{#each { length: 6 } as _, i (i)}<div class="skel h-72"></div>{/each}</div>
  {:else if list.isError}<Failed error={list.error} retry={() => list.refetch()} />
  {:else if !shown.length}<Empty icon={Palette} title={t.empty[tab].title} body={t.empty[tab].body} />
  {:else}
    <ul class="wall">
      {#each shown as x (x.id)}
        <li>
          <a class="group block" href={w.href(`templates/${x.id}`)}>
            <div class="overflow-hidden rounded-xl transition-shadow group-hover:shadow-float"><Card template={x} /></div>
            <div class="mt-3"><Strip palette={x.palette} /></div>
            <h2 class="mt-3 truncate text-base group-hover:underline">{x.name}</h2>
            {#if x.description}<p class="mt-0.5 line-clamp-2 text-sm text-muted">{x.description}</p>{/if}
            <p class="mt-1.5 truncate text-sm">{x.kinds.map((k) => m.values.kind[k] ?? k).join(" + ")}<span class="text-muted">{" · "}{t.source[x.source] ?? x.source}{x.inspiration ? ` · ${x.inspiration}` : ""}</span></p>
          </a>
        </li>
      {/each}
    </ul>
  {/if}
</div>
<Generate bind:open={generating} kind={tab === "article" ? "article" : "video"} />

<style>
  .wall {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(100%, 17rem), 1fr));
    gap: 2.25rem 1.5rem;
  }
</style>
