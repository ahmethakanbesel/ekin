<script lang="ts">
  import Check from "@lucide/svelte/icons/circle-check"
  import type { SiteFindingStatus } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useInfiniteQuery } from "@/lib/query"
  import { siteFindingsQuery } from "@/queries/site"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import More from "@/ui/More.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Finding from "./Finding.svelte"
  /** The findings of one rule, or with one status whatever the rule. */
  let { status, rule, root, crawl }: { status: SiteFindingStatus; rule?: string; root?: string; crawl: string } = $props()
  const w = useWorkspace()
  const list = useInfiniteQuery(() => siteFindingsQuery(w.id, { status, rule, crawl }))
</script>

{#if list.isPending}<Skel rows={rule ? 2 : 4} />
{:else if list.isLoadingError}<Failed error={list.error} retry={() => list.refetch()} />
{:else if !list.data?.length}<Empty icon={Check} title={m.site.noFindings[status].title} body={m.site.noFindings[status].body} />
{:else}<ul class={["divide-y divide-line", !rule && "panel px-5"]}>{#each list.data as f (f.id)}<Finding finding={f} {root} named={!rule} />{/each}</ul><More query={list} />{/if}
