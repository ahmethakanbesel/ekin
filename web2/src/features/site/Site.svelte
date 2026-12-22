<script lang="ts">
  import { untrack } from "svelte"
  import Globe from "@lucide/svelte/icons/globe"
  import Gear from "@lucide/svelte/icons/settings"
  import Sync from "@lucide/svelte/icons/refresh-cw"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { route, setSearch } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { crawlActive, siteQuery, useCrawlSite } from "@/queries/site"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Note from "@/ui/Note.svelte"
  import Search from "@/ui/Search.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Competitors from "./Competitors.svelte"
  import Conversions from "./Conversions.svelte"
  import Crawl from "./Crawl.svelte"
  import FindingList from "./FindingList.svelte"
  import Findings from "./Findings.svelte"
  import Pages from "./Pages.svelte"
  import RequestChange from "./RequestChange.svelte"
  import { FINDING_TABS, PAGE_CLASSES, SITE_VIEWS, validateSiteSearch } from "./search"
  import SearchTraffic from "./SearchTraffic.svelte"
  const w = useWorkspace()
  const t = m.site
  const query = useQuery(() => siteQuery(w.id))
  const crawl = untrack(() => useCrawlSite(w.id))
  const o = $derived(query.data)
  const search = $derived(validateSiteSearch(route.search))
  const view = $derived(search.view ?? "findings")
  const status = $derived(search.status ?? "open")
  const pageClass = $derived(search.class ?? "all")
  const root = $derived(o?.site?.url ?? "")
  let requesting = $state(false)
  async function start() {
    try {
      await crawl.mutateAsync()
      toast.success(t.crawlStarted)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

<div class="page">
  <Head title={t.title} description={o?.site ? o.site.url : t.description}>
    {#snippet actions()}
      {#if o?.site}
        <a class="btn btn-quiet" href={w.href("settings/site")}><Gear />{t.settings}</a>
        {#if w.canEdit}<button class="btn btn-quiet" disabled={crawlActive(o) || crawl.isPending} onclick={start}><Sync />{t.crawlNow}</button><button class="btn btn-ink" onclick={() => (requesting = true)}>{t.change.request}</button>{/if}
      {/if}
    {/snippet}
  </Head>
  {#if query.isPending}<Skel />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else if !o?.site}<Empty icon={Globe} title={t.notSet} body={w.canManage ? t.notSetBody : t.notSetViewer}>{#if w.canManage}<a class="btn btn-ink" href={w.href("settings/site")}>{t.openSettings}</a>{/if}</Empty>
  {:else}
    {#if !w.canEdit}<Note text={t.readOnlyHint} />{/if}
    <Crawl overview={o} />
    <div class="mb-6 flex flex-wrap items-center gap-x-5 gap-y-3">
      <Segmented name={t.title} value={view} items={SITE_VIEWS.map((v) => ({ id: v, text: t.tabs[v] }))} onpick={(v) => setSearch({ view: v === "findings" ? undefined : v, status: undefined, class: undefined, q: undefined })} />
      {#if o.lastDoneCrawl && view === "findings"}<Segmented name={t.tabs.findings} value={status} items={FINDING_TABS.map((s) => ({ id: s, text: t.findingStatus[s] }))} onpick={(s) => setSearch({ status: s === "open" ? undefined : s })} />
      {:else if o.lastDoneCrawl && view === "pages"}<Segmented name={t.tabs.pages} value={pageClass} items={PAGE_CLASSES.map((c) => ({ id: c, text: t.pageClass[c] }))} onpick={(c) => setSearch({ class: c === "all" ? undefined : c })} /><div class="w-64 max-w-full"><Search value={search.q ?? ""} onchange={(s) => setSearch({ q: s || undefined })} label={t.search} placeholder={t.searchPlaceholder} /></div>{/if}
    </div>
    {#if view === "search"}<SearchTraffic {root} />
    {:else if view === "conversions"}<Conversions />
    {:else if view === "competitors"}<Competitors />
    {:else if !o.lastDoneCrawl}<p class="text-muted">{t.crawl.never}</p>
    {:else if view === "pages"}<Pages {root} crawl={o.lastDoneCrawl.id} {pageClass} q={search.q ?? ""} />
    {:else if status === "open"}<Findings overview={o} />
    {:else}<FindingList {status} {root} crawl={o.lastDoneCrawl.id} />{/if}
  {/if}
</div>
<RequestChange bind:open={requesting} />
