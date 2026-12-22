<script lang="ts">
  import Ok from "@lucide/svelte/icons/circle-check"
  import Bad from "@lucide/svelte/icons/circle-x"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { meQuery } from "@/queries/auth"
  import { systemQuery } from "@/queries/system"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Standalone from "@/ui/Standalone.svelte"
  import Credentials from "./Credentials.svelte"
  import Hosts from "./Hosts.svelte"
  const me = useQuery(meQuery)
  const status = useQuery(systemQuery)
  const t = m.system
  // The parts load on their own; a link to one of them waits for it.
  $effect(() => {
    if (!me.data || status.isPending || !location.hash) return
    const id = location.hash.slice(1)
    const timer = setTimeout(() => document.getElementById(id)?.scrollIntoView(), 300)
    return () => clearTimeout(timer)
  })
</script>

<Standalone>
  <Head title={t.title} description={status.data ? `${t.description} ${t.version(status.data.version)}.` : t.description} />
  <Panel wide title={t.checksTitle} description={t.checksDescription}>
    {#if status.isPending}<Skel rows={6} />
    {:else if status.isError}<Failed error={status.error} retry={() => status.refetch()} />
    {:else}
      <ul class="grid grid-cols-1 gap-x-10 sm:grid-cols-2">
        {#each status.data.checks as c (c.name)}<li class="flex gap-3 border-b border-line py-3"><span class={["mt-0.5", c.ok ? "text-green" : "text-red"]}>{#if c.ok}<Ok aria-label={t.ok} />{:else}<Bad aria-label={t.notOk} />{/if}</span><div class="min-w-0"><p class="font-medium">{c.name}</p>{#if c.detail}<p class="text-sm break-words text-muted">{c.detail}</p>{/if}</div></li>{/each}
      </ul>
    {/if}
  </Panel>
  {#if me.data?.isAdmin}<Credentials checks={status.data?.checks} /><Hosts />{/if}
</Standalone>
