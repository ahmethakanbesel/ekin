<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { formatInteger } from "@/lib/format"
  import { useQuery } from "@/lib/query"
  import { meQuery } from "@/queries/auth"
  import { openSeoStatusQuery } from "@/queries/seo"
  import Badge from "@/ui/Badge.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  const w = useWorkspace()
  const t = m.seo
  const status = useQuery(() => openSeoStatusQuery(w.id))
  const me = useQuery(meQuery)
  const s = $derived(status.data)
</script>

{#snippet link()}{#if me.data?.isAdmin}<a class="link" href="/system#credentials">{t.openseoCredentials}</a>{/if}{/snippet}

<Panel title={t.openseoTitle} description={t.openseoDescription}>
  {#if status.isPending}<Skel rows={2} />
  {:else if status.isError}<Failed error={status.error} retry={() => status.refetch()} />
  {:else if s && !s.configured}<Badge text={t.openseoNotConnected} tone="muted" /><p class="mt-3">{t.openseoPlugin}</p><p class="mt-1.5 text-sm text-muted">{t.openseoSetUp} {me.data?.isAdmin ? "" : t.openseoAskAdmin} {@render link()}</p>
  {:else if s?.error}<Badge text={t.openseoFailed} tone="danger" /><p class="mt-3 break-words">{s.error}</p><p class="mt-1.5 text-sm text-muted">{t.openseoErrorHint} {@render link()}</p>
  {:else if s}
    <Badge text={t.openseoConnected} tone="success" />
    <dl class="rows mt-3 [&>div]:flex [&>div]:justify-between [&>div]:gap-6 [&>div]:py-2.5 [&_dt]:text-muted">
      {#if s.email}<div><dt>{t.openseoAccount}</dt><dd class="truncate">{s.email}</dd></div>{/if}
      {#if s.creditsRemaining !== undefined}<div><dt>{t.openseoCredits}</dt><dd class="num">{formatInteger(s.creditsRemaining)}</dd></div>{/if}
      <div><dt>{t.openseoProjects}</dt><dd class="num">{s.projects.length}</dd></div>
    </dl>
  {/if}
</Panel>
