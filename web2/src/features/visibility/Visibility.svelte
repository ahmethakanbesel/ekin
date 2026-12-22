<script lang="ts">
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { runActive, visibilityQuery } from "@/queries/visibility"
  import Banner from "@/ui/Banner.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Check from "./Check.svelte"
  import Prompts from "./Prompts.svelte"
  import Results from "./Results.svelte"
  import Setup from "./Setup.svelte"
  const w = useWorkspace()
  const t = m.visibility
  const query = useQuery(() => visibilityQuery(w.id))
  const o = $derived(query.data)
  let view = $state<string>()
  const shown = $derived(view ?? (o?.settings ? (o.runs.length ? "results" : "prompts") : "settings"))
  const latest = $derived(o?.runs[0])
</script>

<div class="page">
  <Head title={t.title} description={t.description}>{#snippet actions()}{#if o?.settings && w.canEdit}<Check overview={o} />{/if}{/snippet}</Head>
  {#if query.isPending}<Skel />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else if o}
    <div class="mb-6 grid gap-3 empty:hidden">
      {#if !o.ready}<Banner tone="warning" title={t.notReadyTitle}>{t.notReadyBody}{#snippet action()}<a class="btn btn-quiet btn-sm" href="/system">{m.youtube.systemLink}</a>{/snippet}</Banner>{/if}
      {#if latest && runActive(o)}<div role="status"><Banner tone="work" title={latest.status === "queued" ? t.queued : t.running(latest.done + latest.failed, latest.planned)} /></div>{/if}
    </div>
    <div class="mb-6"><Segmented name={t.title} value={shown} items={[...(o.settings ? [{ id: "results", text: t.tabs.results }] : []), { id: "prompts", text: t.tabs.prompts(o.prompts.length) }, { id: "settings", text: t.tabs.settings }]} onpick={(v) => (view = v)} /></div>
    {#if shown === "results"}<Results prompts={o.prompts} version={latest ? `${latest.id}:${latest.status}` : ""} />
    {:else if shown === "prompts"}<Prompts prompts={o.prompts} setUp={!!o.settings} />
    {:else}{#key JSON.stringify(o.settings ?? o.suggested)}<Setup initial={o.settings ?? o.suggested} onsaved={() => { if (!o.settings) view = "prompts" }} />{/key}{/if}
  {/if}
</div>
