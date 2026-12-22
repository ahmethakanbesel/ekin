<script lang="ts">
  import Updown from "@lucide/svelte/icons/chevrons-up-down"
  import Plus from "@lucide/svelte/icons/plus"
  import Grid from "@lucide/svelte/icons/layout-grid"
  import type { Workspace } from "@/api/client"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { go, route } from "@/lib/router.svelte"
  import { workspacesQuery } from "@/queries/workspaces"
  import Mark from "@/ui/Mark.svelte"
  import Menu from "@/ui/Menu.svelte"
  import Create from "./Create.svelte"
  let { current, wide = false }: { current: Workspace; wide?: boolean } = $props()
  const all = useQuery(() => workspacesQuery())
  let creating = $state(false)
  // The section stays when the workspace changes.
  const section = $derived(["stories", "pipelines", "knowledge", "library", "templates", "seo", "site", "visibility", "jobs", "settings"].find((s) => s === route.path.split("/")[3]) ?? "stories")
</script>

<Menu
  align="start"
  label="{current.name}, {m.roles[current.role]}. {m.nav.switchWorkspace}"
  class="flex w-full min-w-0 items-center gap-2.5 rounded-xl p-1.5 text-left transition-colors hover:bg-fill"
  items={[
    ...(all.data ?? [current]).map((w) => ({ text: w.name, on: w.id === current.id, run: () => { if (w.id !== current.id) void go(`/w/${w.id}/${section}`) } })),
    { text: m.nav.newWorkspace, icon: Plus, apart: true, run: () => (creating = true) },
    { text: m.nav.allWorkspaces, icon: Grid, href: "/" },
  ]}
>
  {#snippet trigger()}
    <Mark size={32} />
    {#if wide}<span class="min-w-0 flex-1 leading-tight"><span class="block truncate font-semibold">{current.name}</span><span class="block truncate text-xs text-muted">{m.roles[current.role]} · {current.timezone}</span></span><Updown class="text-muted" />{/if}
  {/snippet}
</Menu>
<Create bind:open={creating} />
