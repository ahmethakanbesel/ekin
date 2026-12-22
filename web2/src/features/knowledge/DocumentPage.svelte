<script lang="ts">
  import { untrack } from "svelte"
  import Out from "@lucide/svelte/icons/external-link"
  import Again from "@lucide/svelte/icons/rotate-cw"
  import { isApiError } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { formatBytes } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { documentFileUrl, documentQuery, useRetryDocument } from "@/queries/documents"
  import Back from "@/ui/Back.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Skel from "@/ui/Skel.svelte"
  import DocMenu from "./DocMenu.svelte"
  import Reader from "./Reader.svelte"
  import { tokensLabel } from "./tokens"
  let { documentId }: { documentId: string } = $props()
  const w = useWorkspace()
  const t = m.knowledge
  const query = useQuery(() => documentQuery(w.id, documentId))
  const retry = untrack(() => useRetryDocument(w.id))
  const d = $derived(query.data)
  const facts = $derived(d && [m.values.documentFormat[d.format] ?? d.format, d.status === "ready" && t.pages(d.pageCount), d.status === "ready" && tokensLabel(d.tokens), formatBytes(d.size), d.filename].filter(Boolean).join(" · "))
  async function again() {
    try {
      await retry.mutateAsync(documentId)
      toast.success(t.retried(d?.title ?? ""))
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

<div class="page">
  <Back href={w.href("knowledge")} text={m.nav.knowledge} />
  {#if d}
    <Head title={d.title} description={facts}>
      {#snippet actions()}<a class="btn btn-quiet" href={documentFileUrl(w.id, d.id)} target="_blank" rel="noreferrer"><Out />{t.openOriginal}</a>{#if w.canEdit}<DocMenu doc={d} ondeleted={() => go(w.href("knowledge"))} />{/if}{/snippet}
    </Head>
    {#if d.status === "pending"}<Banner tone="work" title={t.pendingTitle}>{t.pendingBody}</Banner>
    {:else if d.status === "failed"}<Banner title={t.failedTitle}>{d.failure || t.noFailureReason}{#snippet action()}{#if w.canEdit}<button class="btn btn-quiet btn-sm" disabled={retry.isPending} onclick={again}><Again />{t.retry}</button>{/if}{/snippet}</Banner>
    {:else}{#key d.id}<Reader doc={d} />{/key}{/if}
  {:else if query.isPending}<Skel />
  {:else if isApiError(query.error) && (query.error.status === 404 || query.error.status === 400)}<Empty title={t.notFound} />
  {:else}<Failed error={query.error} retry={() => query.refetch()} />{/if}
</div>
