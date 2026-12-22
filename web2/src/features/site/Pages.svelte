<script lang="ts">
  import Find from "@lucide/svelte/icons/file-search"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { useInfiniteQuery } from "@/lib/query"
  import { sitePagesQuery } from "@/queries/site"
  import Badge from "@/ui/Badge.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import More from "@/ui/More.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { shortURL } from "./rules"
  import type { PageClassTab } from "./search"
  let { root, crawl, pageClass, q }: { root: string; crawl: string; pageClass: PageClassTab; q: string } = $props()
  const w = useWorkspace()
  const t = m.site
  const list = useInfiniteQuery(() => sitePagesQuery(w.id, { pageClass, q, crawl }))
  const tone = { ok: "success", redirect: "neutral", error: "danger" } as const
</script>

{#if list.isPending}<Skel rows={6} />
{:else if list.isLoadingError}<Failed error={list.error} retry={() => list.refetch()} />
{:else if !list.data?.length}<Empty icon={Find} title={q ? m.common.noMatch(q) : t.noPages.title} body={q ? m.common.noMatchBody : t.noPages.body} />
{:else}
  <div class={["panel scroll px-5 transition-opacity", list.isPlaceholderData && "opacity-60"]} aria-busy={list.isPlaceholderData || undefined}>
    <table class="table [&_tr:last-child_td]:border-b-0">
      <thead><tr><th>{t.columns.page}</th><th>{t.columns.status}</th><th class="n max-md:hidden">{t.columns.words}</th><th class="max-lg:hidden">{t.columns.sitemap}</th><th class="n">{t.columns.issues}</th></tr></thead>
      <tbody>
        {#each list.data as p (p.url)}
          <tr>
            <td class="max-w-[36rem] min-w-44"><a class="block truncate font-medium hover:underline" href={p.url} target="_blank" rel="noopener noreferrer" title={p.url}>{shortURL(p.url, root)}</a><p class="truncate text-sm text-muted">{p.redirectTo ? t.redirectsTo(shortURL(p.redirectTo, root)) : p.status === 0 ? p.error || t.fetchFailed : p.title || (p.class === "ok" ? t.noTitle : "")}</p></td>
            <td class="whitespace-nowrap"><Badge text={String(p.status || "—")} tone={tone[p.class]} />{#if p.noindex}<span class="ml-1.5"><Badge text={t.noindex} tone="muted" /></span>{/if}</td>
            <td class="n max-md:hidden">{p.class === "ok" ? formatInteger(p.words) : m.common.none}</td>
            <td class="max-lg:hidden">{p.inSitemap ? t.inSitemap : t.notInSitemap}</td>
            <td class={["n", p.openFindings ? "font-medium" : "text-muted"]}>{formatInteger(p.openFindings)}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
  <More query={list} />
{/if}
