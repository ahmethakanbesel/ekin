<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus"
  import Layers from "@lucide/svelte/icons/layers"
  import Right from "@lucide/svelte/icons/chevron-right"
  import { announceReturn } from "@/features/publishing/youtube-return"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { initials } from "@/lib/format"
  import { workspacesQuery } from "@/queries/workspaces"
  import Badge from "@/ui/Badge.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Standalone from "@/ui/Standalone.svelte"
  import Create from "./Create.svelte"
  const all = useQuery(() => workspacesQuery())
  let creating = $state(false)
  announceReturn()
</script>

<svelte:head><title>{m.workspace.listTitle} · Ekin</title></svelte:head>
{#snippet add()}<button class="btn btn-ink" onclick={() => (creating = true)}><Plus />{m.nav.newWorkspace}</button>{/snippet}
<Standalone>
  <Head title={m.workspace.listTitle} description={m.workspace.listDescription} actions={all.data?.length ? add : undefined} />
  {#if all.isPending}<Skel rows={3} h="4.5rem" />
  {:else if all.isError}<Failed error={all.error} retry={() => all.refetch()} />
  {:else if !all.data.length}<Empty icon={Layers} title={m.workspace.emptyTitle} body={m.workspace.emptyBody}>{@render add()}</Empty>
  {:else}
    <ul class="panel overflow-hidden">
      {#each all.data as w (w.id)}
        <li class="border-t border-line first:border-0"><a class="group flex items-center gap-4 px-5 py-4 transition-colors hover:bg-fill" href="/w/{w.id}/stories" aria-label={m.workspace.open(w.name)}>
          <span class="grid size-10 shrink-0 place-items-center rounded-xl bg-blue-soft font-semibold text-blue-ink">{initials(w.name)}</span>
          <span class="min-w-0 flex-1"><span class="block truncate font-medium">{w.name}</span><span class="block text-sm text-muted">{w.timezone}</span></span>
          <Badge text={m.roles[w.role]} /><Right class="text-muted transition-transform group-hover:translate-x-0.5" />
        </a></li>
      {/each}
    </ul>
  {/if}
</Standalone>
<Create bind:open={creating} />
