<script lang="ts" module>
  import type { Component } from "svelte"
  type Page = Component<Record<string, string>>
  type Load = () => Promise<{ default: Component<any> }>
  const outside: Record<string, Load> = {
    "/login": () => import("@/features/auth/Login.svelte"),
    "/invite/:token": () => import("@/features/auth/Invite.svelte"),
    "/": () => import("@/features/workspaces/Home.svelte"),
    "/account": () => import("@/features/auth/Account.svelte"),
    "/system": () => import("@/features/system/System.svelte"),
  }
  const inside: Record<string, Load> = {
    "stories": () => import("@/features/stories/Stories.svelte"),
    "stories/new": () => import("@/features/stories/NewRequest.svelte"),
    "stories/:storyId": () => import("@/features/stories/StoryPage.svelte"),
    "pipelines": () => import("@/features/pipelines/Pipelines.svelte"),
    "pipelines/new": () => import("@/features/pipelines/PipelinePage.svelte"),
    "pipelines/:pipelineId": () => import("@/features/pipelines/PipelinePage.svelte"),
    "knowledge": () => import("@/features/knowledge/Knowledge.svelte"),
    "knowledge/:documentId": () => import("@/features/knowledge/DocumentPage.svelte"),
    "library": () => import("@/features/library/Library.svelte"),
    "seo": () => import("@/features/seo/Seo.svelte"),
    "visibility": () => import("@/features/visibility/Visibility.svelte"),
    "site": () => import("@/features/site/Site.svelte"),
    "templates": () => import("@/features/templates/Templates.svelte"),
    "templates/new": () => import("@/features/templates/TemplateForm.svelte"),
    "templates/:templateId": () => import("@/features/templates/TemplatePage.svelte"),
    "templates/:templateId/edit": () => import("@/features/templates/TemplateForm.svelte"),
    "jobs": () => import("@/features/jobs/Jobs.svelte"),
    "settings/:section": () => import("@/features/settings/Settings.svelte"),
  }
  const cache = new Map<Load, Promise<Page>>()
  const load = (l: Load) => {
    let p = cache.get(l)
    if (!p) {
      p = l().then((mod) => mod.default as Page)
      p.catch(() => cache.delete(l))
      cache.set(l, p)
    }
    return p
  }
  function find(table: Record<string, Load>, path: string, prefix = "") {
    // A literal page ("stories/new") is listed before the pattern that would also match it.
    for (const [pattern, l] of Object.entries(table)) {
      const params = match(prefix + pattern, path)
      if (params) return { load: l, params }
    }
    return null
  }
</script>

<script lang="ts">
  import { MutationCache, QueryCache, QueryClient, QueryClientProvider } from "@tanstack/svelte-query"
  import { ApiError, isApiError } from "@/api/client"
  import { isPublicPath, safeNext } from "@/features/auth/search"
  import Workspace from "@/features/workspaces/Workspace.svelte"
  import { m } from "@/i18n"
  import { x } from "@/i18n/ui"
  import { asker, go, here, match, query, route } from "@/lib/router.svelte"
  import { currentUser, isUnauthenticated } from "@/queries/auth"
  import { keys } from "@/queries/keys"
  import Confirm from "@/ui/Confirm.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Toasts from "@/ui/Toasts.svelte"

  /**
   * A 401 anywhere means the session ended: forget the cached data and go to
   * the sign-in page, which brings the user back here afterwards. Only a
   * session that existed can end; the guard below handles "never signed in".
   */
  function onApiError(err: unknown) {
    if (!isUnauthenticated(err)) return
    if (qc.getQueryData(keys.me()) === undefined || isPublicPath(location.pathname)) return
    const next = here()
    qc.removeQueries()
    void go("/login" + query({ next }), { replace: true, force: true })
  }
  const qc: QueryClient = new QueryClient({
    queryCache: new QueryCache({ onError: onApiError }),
    mutationCache: new MutationCache({
      onError: (err, _vars, _result, mutation) => {
        if (!mutation.meta?.ownsUnauthenticated) onApiError(err)
        // Refused for the role: an owner may have changed it, so refetch the workspaces that carry it.
        if (isApiError(err, "Forbidden")) void qc.invalidateQueries({ predicate: (q) => q.queryKey[0] === "workspaces" && q.queryKey.length <= 2 })
      },
    }),
    defaultOptions: {
      queries: {
        staleTime: 10_000,
        // A 4xx will not get better by asking again.
        retry: (failures, err) => !(err instanceof ApiError && err.status >= 400 && err.status < 500) && failures < 2,
      },
    },
  })

  let ready = $state("")
  let failure = $state.raw<unknown>(null)
  let turn = 0
  async function guard(path: string) {
    const mine = ++turn
    failure = null
    try {
      if (path === "/login") {
        // Asks the server rather than the cache: a signed-in visitor moves on.
        if (await currentUser(qc, true)) return void go(safeNext(route.search.next as string | undefined), { replace: true })
      } else if (!isPublicPath(path) && !(await currentUser(qc))) {
        return void go("/login" + query({ next: here() }), { replace: true })
      }
      if (mine === turn) ready = path
    } catch (err) {
      if (mine === turn) failure = err
    }
  }
  const ws = $derived(/^\/w\/([^/]+)/.exec(route.path)?.[1])
  // Addresses that stand for another page.
  $effect(() => {
    const p = route.path.replace(/\/$/, "")
    const root = ws && `/w/${ws}`
    if (!root) return
    if (p === root) void go(`${root}/stories`, { replace: true })
    else if (p === `${root}/members`) void go(`${root}/settings/members`, { replace: true })
    else if (p === `${root}/settings`) {
      // Google's consent screens come back to /settings with ?youtube=… or ?searchconsole=….
      const to = route.search.youtube ? "publishing" : route.search.searchconsole ? "seo" : "general"
      void go(`${root}/settings/${to}${location.search}`, { replace: true })
    }
  })
  $effect(() => void guard(route.path))

  const page = $derived(ws ? find(inside, route.path, `/w/${ws}/`.replace(ws, ":ws")) : find(outside, route.path))
  // One kind of page at a time may be shown before its guard has answered: the ones inside a workspace already open.
  const open = $derived(isPublicPath(route.path) ? ready === route.path : ready !== "" && !isPublicPath(ready))

  let asking = $state<{ q: string; answer: (ok: boolean) => void } | null>(null)
  let askOpen = $state(false)
  asker.ask = (q) => new Promise((answer) => { asking = { q, answer }; askOpen = true })
</script>

<QueryClientProvider client={qc}>
  {#if failure}
    <main class="mx-auto max-w-xl p-8"><Failed error={failure} retry={() => guard(route.path)} /></main>
  {:else if open}
    {#if ws}
      {#key ws}<Workspace id={decodeURIComponent(ws)}>{@render body()}</Workspace>{/key}
    {:else}{@render body()}{/if}
  {/if}
  <Toasts />
</QueryClientProvider>
<Confirm bind:open={askOpen} title={asking?.q ?? ""} action={x.leave} cancel={x.stay} run={() => asking?.answer(true)} onclose={() => asking?.answer(false)} />

{#snippet body()}
  {#if page}
    {#await load(page.load)}
      <div class="p-8 lg:p-10"><Skel /></div>
    {:then Page}
      <!-- An item keeps its own params while it goes; a key block would hand it the next page's. -->
      {#each [page.params] as params (page.load.toString() + JSON.stringify(params.section ? 0 : params))}<Page {...params} />{/each}
    {:catch error}
      <div class="mx-auto max-w-xl p-8"><Failed {error} retry={() => location.reload()} /></div>
    {/await}
  {:else}
    <main><Empty title={m.errors.notFoundTitle} body={m.errors.notFoundBody}><a class="btn btn-ink" href="/">{m.errors.goHome}</a></Empty></main>
  {/if}
{/snippet}
