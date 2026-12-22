<script lang="ts">
  import { untrack, type Snippet } from "svelte"
  import Inbox from "@lucide/svelte/icons/inbox"
  import Pipe from "@lucide/svelte/icons/workflow"
  import Books from "@lucide/svelte/icons/library"
  import Images from "@lucide/svelte/icons/images"
  import Palette from "@lucide/svelte/icons/palette"
  import Trend from "@lucide/svelte/icons/trending-up"
  import Globe from "@lucide/svelte/icons/globe"
  import Quote from "@lucide/svelte/icons/message-square-quote"
  import Jobs from "@lucide/svelte/icons/list-checks"
  import Cog from "@lucide/svelte/icons/settings"
  import Search from "@lucide/svelte/icons/search"
  import Plus from "@lucide/svelte/icons/plus"
  import Dots from "@lucide/svelte/icons/ellipsis"
  import Fold from "@lucide/svelte/icons/panel-left"
  import { isApiError } from "@/api/client"
  import { TAB_STATUSES } from "@/features/stories/model"
  import Bell from "@/features/notifications/Bell.svelte"
  import TemplateWatch from "@/features/templates/TemplateWatch.svelte"
  import { m } from "@/i18n"
  import { x } from "@/i18n/ui"
  import { useQuery } from "@/lib/query"
  import { match, route } from "@/lib/router.svelte"
  import { storyWindowQuery, windowCount } from "@/queries/stories"
  import { workspaceQuery } from "@/queries/workspaces"
  import Count from "@/ui/Count.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { provideWorkspace } from "./context"
  import Find from "./Find.svelte"
  import Switcher from "./Switcher.svelte"
  import UserMenu from "@/features/auth/UserMenu.svelte"

  let { id, children }: { id: string; children: Snippet } = $props()
  const ws = useQuery(() => workspaceQuery(id))
  // The review queue in one request, shared with the "Needs review" count and the story page.
  const review = useQuery(() => ({ ...storyWindowQuery(id, TAB_STATUSES.review), enabled: ws.isSuccess, refetchInterval: 30_000, refetchIntervalInBackground: true }))
  provideWorkspace(() => ws.data!)
  const root = $derived(`/w/${encodeURIComponent(id)}/`)
  const part = $derived(route.path.split("/")[3] ?? "")
  const nav = [
    { id: "stories", text: m.nav.review, icon: Inbox },
    { id: "pipelines", text: m.nav.pipelines, icon: Pipe },
    { id: "knowledge", text: m.nav.knowledge, icon: Books, group: x.make },
    { id: "library", text: m.nav.library, icon: Images },
    { id: "templates", text: m.nav.templates, icon: Palette },
    { id: "seo", text: m.nav.seo, icon: Trend, group: x.grow },
    { id: "site", text: m.nav.site, icon: Globe },
    { id: "visibility", text: m.nav.visibility, icon: Quote },
    { id: "jobs", text: m.nav.jobs, icon: Jobs, group: m.nav.workspace },
    { id: "settings", text: m.nav.settings, icon: Cog },
  ]
  const n = $derived(review.data?.stories.length ?? 0)
  const badge = $derived(review.data && n > 0 ? windowCount(review.data) : null)

  // A story wants the width: the sidebar folds on entering one and returns to the reader's choice after.
  const onStory = $derived(!!match("/w/:ws/stories/:id") && !route.path.endsWith("/new"))
  let chosen = $state(true)
  let wide = $state(untrack(() => !onStory))
  $effect(() => { wide = onStory ? false : untrack(() => chosen) })
  const fold = () => { wide = !wide; if (!onStory) chosen = wide }

  let list = $state<HTMLElement>()
  let box = $state<{ y: number; h: number }>()
  $effect(() => {
    void part; void wide
    if (!list) return
    const measure = () => {
      const on = list?.querySelector<HTMLElement>('[aria-current="page"]')
      box = on ? { y: on.offsetTop, h: on.offsetHeight } : undefined
    }
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(list)
    return () => ro.disconnect()
  })
  let finding = $state(false)
  let moreOpen = $state(false)
  $effect(() => { void route.path; moreOpen = false })
  $effect(() => { document.title = `${nav.find((i) => i.id === part)?.text ?? ""} · ${ws.data?.name ?? ""} · Ekin` })
</script>

<svelte:window onkeydown={(e) => { if (e.key.toLowerCase() === "k" && (e.metaKey || e.ctrlKey)) { e.preventDefault(); finding = !finding } }} />

{#if ws.isPending}
  <div class="p-10"><Skel rows={6} /></div>
{:else if ws.isError}
  <main class="mx-auto max-w-xl p-8">
    {#if isApiError(ws.error) && (ws.error.status === 404 || ws.error.status === 400)}
      <Empty title={m.workspace.notFound}><a class="btn btn-ink" href="/">{m.errors.goHome}</a></Empty>
    {:else}<Failed error={ws.error} retry={() => ws.refetch()} />{/if}
  </main>
{:else}
  <TemplateWatch />
  <a href="#main" class="btn btn-ink fixed top-3 left-3 z-[99] -translate-y-20 focus:translate-y-0">{m.nav.skipToContent}</a>
  <div class="flex h-dvh flex-col lg:flex-row">
    <aside class={["hidden shrink-0 flex-col border-r border-line bg-surface p-3 transition-[width] duration-(--move) ease-(--settle) lg:flex", wide ? "w-60" : "w-[4.25rem]"]} aria-label={m.nav.workspace}>
      <Switcher current={ws.data} {wide} />
      <button class="mt-4 flex min-h-9 items-center gap-3 overflow-hidden rounded-xl bg-fill px-3 text-sm text-muted transition-colors hover:bg-press hover:text-ink" onclick={() => (finding = true)} title={x.find} aria-label={x.find}><Search />{#if wide}{x.find}<kbd class="ml-auto font-sans text-xs">⌘K</kbd>{/if}</button>
      <nav bind:this={list} class="scroll relative -mx-1 mt-4 min-h-0 flex-1 px-1 [scrollbar-width:none]" aria-label={m.nav.sections}>
        {#if box}<span class="here" style="translate:0 {box.y}px;height:{box.h}px"></span>{/if}
        {#each nav as i (i.id)}
          {#if i.group}<p class={["overflow-hidden px-3 pt-5 pb-1.5 text-xs whitespace-nowrap text-muted", !wide && "invisible"]}>{i.group}</p>{/if}
          <a class="relative flex min-h-9 items-center gap-3 rounded-[0.6875rem] px-3 text-sm font-medium whitespace-nowrap text-muted transition-colors hover:text-ink aria-[current]:font-semibold aria-[current]:text-blue-ink" href={root + i.id} aria-current={part === i.id ? "page" : undefined} title={wide ? undefined : i.text} aria-label={i.id === "stories" && badge ? `${i.text}, ${m.nav.reviewCount(n)}` : i.text}>
            <i.icon />{#if wide}{i.text}{/if}
            {#if i.id === "stories" && badge}<span data-nav-badge class={["grid h-5 min-w-5 place-items-center rounded-full bg-blue px-1.5 text-xs font-semibold text-on", wide ? "ml-auto" : "absolute top-0.5 right-0.5 h-4! text-[0.625rem]"]}><Count value={badge} /></span>{/if}
          </a>
        {/each}
      </nav>
      <div class={["mt-3 flex gap-1 border-t border-line pt-3", wide ? "items-center" : "flex-col items-center"]}>
        <UserMenu {wide} />
        <Bell timezone={ws.data.timezone} />
        <button class="btn btn-bare btn-icon text-muted" onclick={fold} aria-label={wide ? x.collapse : x.expand} title={wide ? x.collapse : x.expand} aria-expanded={wide}><Fold /></button>
      </div>
    </aside>

    <header class="flex items-center gap-1 border-b border-line bg-surface px-3 py-2 lg:hidden">
      <div class="min-w-0 flex-1"><Switcher current={ws.data} wide /></div>
      <button class="btn btn-bare btn-icon" aria-label={x.find} onclick={() => (finding = true)}><Search /></button>
      <Bell timezone={ws.data.timezone} />
      <UserMenu />
    </header>
    <main id="main" class="scroll relative min-h-0 min-w-0 flex-1">{@render children()}</main>
    <nav class="flex justify-around border-t border-line bg-surface px-1 pt-1.5 pb-[max(0.375rem,env(safe-area-inset-bottom))] lg:hidden" aria-label={m.nav.sections}>
      {#each nav.filter((i) => ["stories", "pipelines", "library", "site"].includes(i.id)) as i (i.id)}
        <a class="relative grid min-w-16 justify-items-center gap-0.5 rounded-lg py-1 text-[0.6875rem] font-medium text-muted aria-[current]:text-blue-ink" href={root + i.id} aria-current={part === i.id ? "page" : undefined}><i.icon />{i.text}{#if i.id === "stories" && badge}<span class="absolute -top-0.5 right-2 grid h-4 min-w-4 place-items-center rounded-full bg-blue px-1 text-[0.625rem] font-semibold text-on">{badge}</span>{/if}</a>
      {/each}
      <button class="grid min-w-16 justify-items-center gap-0.5 rounded-lg py-1 text-[0.6875rem] font-medium text-muted" aria-expanded={moreOpen} onclick={() => (moreOpen = !moreOpen)}><Dots />{x.more}</button>
    </nav>
    {#if moreOpen}
      <div class="float fixed inset-x-3 bottom-18 z-40 grid grid-cols-2 gap-1 p-2 lg:hidden" data-state="open">
        {#each nav.filter((i) => !["stories", "pipelines", "library", "site"].includes(i.id)) as i (i.id)}<a class="menu-item min-h-11 hover:bg-fill" href={root + i.id}><i.icon class="text-muted" />{i.text}</a>{/each}
        <a class="menu-item min-h-11 hover:bg-fill" href="{root}stories/new"><Plus class="text-muted" />{m.stories.newRequest}</a>
      </div>
    {/if}
  </div>
  <Find bind:open={finding} pages={nav.map((i) => ({ ...i, href: root + i.id }))} />
{/if}

<style>
  .here {
    position: absolute;
    inset-inline: 0.25rem;
    top: 0;
    border-radius: 0.6875rem;
    background: var(--c-blue-soft);
    transition:
      translate var(--move) var(--spring),
      height var(--move) var(--settle);
  }
</style>
