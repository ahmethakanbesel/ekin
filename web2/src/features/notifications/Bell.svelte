<script lang="ts">
  import { Popover } from "bits-ui"
  import BellIcon from "@lucide/svelte/icons/bell"
  import Inbox from "@lucide/svelte/icons/inbox"
  import Alert from "@lucide/svelte/icons/circle-alert"
  import Check from "@lucide/svelte/icons/circle-check"
  import Play from "@lucide/svelte/icons/play"
  import Trend from "@lucide/svelte/icons/trending-up"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { useInfiniteQuery, useQueryClient } from "@/lib/query"
  import { formatAgo, formatDateTime } from "@/lib/time"
  import { notificationsQuery } from "@/queries/notifications"
  import More from "@/ui/More.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { readSeen, writeSeen } from "./seen.svelte"
  let { timezone }: { timezone: string } = $props()
  const w = useWorkspace()
  const options = notificationsQuery(w.id)
  const list = useInfiniteQuery(() => ({ ...options, refetchIntervalInBackground: true }))
  const qc = useQueryClient()
  const kinds = {
    review: { icon: Inbox, tone: "text-blue-ink bg-blue-soft" },
    failed: { icon: Alert, tone: "text-red bg-red-soft" },
    published: { icon: Check, tone: "text-green bg-green-soft" },
    run: { icon: Play, tone: "text-work bg-work-soft" },
    search: { icon: Trend, tone: "text-amber bg-amber-soft" },
  }
  const time = (iso: string) => new Date(iso).getTime() || 0
  const items = $derived(list.data ?? [])
  const seen = $derived(readSeen(w.id))
  // Server times, so a skewed browser clock cannot hide new items.
  const newest = $derived(items.reduce((max, n) => Math.max(max, time(n.createdAt)), 0))
  const fresh = $derived(items.filter((n) => time(n.createdAt) > seen).length)
  let open = $state(false)
  // The mark the list was opened with, so what was new stays marked until it closes.
  let openedWith = $state<number | null>(null)
  function change(next: boolean) {
    if (next) {
      openedWith = seen
      if (newest > seen) writeSeen(w.id, newest)
    } else {
      openedWith = null
      // Back to the first page, so polling refetches one page, not every page that was read.
      qc.setQueryData(options.queryKey, (d) => d && d.pages.length > 1 ? { pages: d.pages.slice(0, 1), pageParams: d.pageParams.slice(0, 1) } : d)
    }
  }
</script>

<Popover.Root bind:open onOpenChange={change}>
  <Popover.Trigger class="btn btn-bare btn-icon relative text-muted" aria-label={fresh ? m.notifications.openUnread : m.notifications.open} title={m.notifications.title}>
    <BellIcon />{#if fresh}<span class="absolute top-0.5 right-0.5 grid h-4 min-w-4 place-items-center rounded-full bg-blue px-1 text-[0.625rem] font-semibold text-on" aria-hidden="true">{fresh > 9 ? "9+" : fresh}</span>{/if}
  </Popover.Trigger>
  <Popover.Portal>
    <Popover.Content class="float menu scroll max-h-[min(34rem,80dvh)] w-[min(24rem,100vw-1.5rem)] p-2!" align="start" sideOffset={8} collisionPadding={12}>
      <h2 class="px-2.5 pt-1.5 pb-2 font-semibold">{m.notifications.title}</h2>
      {#if list.isPending}<div class="p-2"><Skel rows={3} /></div>
      {:else if list.isLoadingError}<p class="px-2.5 pb-3 text-red">{errorMessage(list.error)}</p>
      {:else if !items.length}<p class="px-2.5 pb-4 text-muted">{m.notifications.empty}</p>
      {:else}
        <ul>
          {#each items as n (n.id)}
            {const k = $derived(kinds[n.kind] ?? kinds.run)}
            <li>
              <svelte:element this={n.storyId ? "a" : "div"} href={n.storyId ? w.href(`stories/${n.storyId}`) : undefined} role={n.storyId ? undefined : "group"} class={["flex gap-3 rounded-xl p-2.5 transition-colors", n.storyId && "hover:bg-fill"]} onclick={() => { if (n.storyId) open = false }}>
                <span class={["grid size-8 shrink-0 place-items-center rounded-full", k.tone]}><k.icon aria-label={m.notifications.kinds[n.kind]} /></span>
                <span class="min-w-0 flex-1 text-sm"><span class="flex gap-2"><span class="min-w-0 flex-1 font-medium">{n.title}</span>{#if openedWith !== null && time(n.createdAt) > openedWith}<span class="mt-1.5 size-2 shrink-0 rounded-full bg-blue"></span>{/if}</span>
                  {#if n.detail}<span class="line-clamp-2 text-muted">{n.detail}</span>{/if}
                  <time class="block text-xs text-muted" title={formatDateTime(n.createdAt, timezone)}>{formatAgo(n.createdAt, now())}</time></span>
              </svelte:element>
            </li>
          {/each}
        </ul>
        <More query={list} />
      {/if}
    </Popover.Content>
  </Popover.Portal>
</Popover.Root>
