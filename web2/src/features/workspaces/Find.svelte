<script lang="ts">
  import { Command, Dialog } from "bits-ui"
  import type { Component } from "svelte"
  import Search from "@lucide/svelte/icons/search"
  import Plus from "@lucide/svelte/icons/plus"
  import File from "@lucide/svelte/icons/file-text"
  import { TAB_STATUSES } from "@/features/stories/model"
  import { m } from "@/i18n"
  import { x } from "@/i18n/ui"
  import { useInfiniteQuery } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { storiesQuery } from "@/queries/stories"
  import { useWorkspace } from "./context"

  let { open = $bindable(false), pages }: { open: boolean; pages: { id: string; text: string; href: string; icon: Component<{ class?: string }> }[] } = $props()
  const w = useWorkspace()
  let q = $state("")
  let asked = $state("")
  $effect(() => { const t = q.trim(); const h = setTimeout(() => (asked = t), 160); return () => clearTimeout(h) })
  $effect(() => { if (!open) q = asked = "" })
  const stories = useInfiniteQuery(() => ({ ...storiesQuery(w.id, { status: TAB_STATUSES.all, q: asked }), enabled: open }))
  const hits = $derived(pages.filter((p) => p.text.toLowerCase().includes(q.trim().toLowerCase())))
  const pick = (href: string) => { open = false; void go(href) }
</script>

<Dialog.Root bind:open>
  <Dialog.Portal>
    <Dialog.Overlay class="veil" />
    <Dialog.Content class="float fixed top-[14vh] left-1/2 z-[70] w-[min(38rem,100vw-1.5rem)] -translate-x-1/2 overflow-hidden rounded-2xl! outline-none">
      <Dialog.Title class="sr-only">{x.find}</Dialog.Title>
      <Command.Root shouldFilter={false} label={x.find}>
        <label class="flex items-center gap-3 border-b border-line px-5"><Search class="text-muted" /><Command.Input bind:value={q} placeholder={x.findPlaceholder} class="min-h-14 flex-1 bg-transparent text-base outline-none placeholder:text-muted" /></label>
        <Command.List class="scroll max-h-[24rem] p-2">
          {#if (stories.data ?? []).length}
            <Command.Group><Command.GroupHeading class="px-2.5 pt-1.5 pb-1 text-xs text-muted">{x.findStories}</Command.GroupHeading>
              <Command.GroupItems>{#each (stories.data ?? []).slice(0, 7) as s (s.id)}<Command.Item value="s-{s.id}" class="menu-item min-h-9" onSelect={() => pick(w.href(`stories/${s.id}`))}><File class="text-muted" /><span class="truncate" lang={s.language}>{s.title}</span></Command.Item>{/each}</Command.GroupItems>
            </Command.Group>
          {/if}
          {#if hits.length}
            <Command.Group><Command.GroupHeading class="px-2.5 pt-2.5 pb-1 text-xs text-muted">{x.findPages}</Command.GroupHeading>
              <Command.GroupItems>
                {#each hits as p (p.id)}<Command.Item value="p-{p.id}" class="menu-item min-h-9" onSelect={() => pick(p.href)}><p.icon class="text-muted" />{p.text}</Command.Item>{/each}
              </Command.GroupItems>
            </Command.Group>
          {/if}
          {#if w.canEdit && !q.trim()}<Command.Item value="new" class="menu-item min-h-9" onSelect={() => pick(w.href("stories/new"))}><Plus class="text-muted" />{m.stories.newRequest}</Command.Item>{/if}
          {#if !hits.length && !(stories.data ?? []).length}<p class="px-3 py-8 text-center text-muted">{stories.isFetching ? m.common.loading : x.findNothing}</p>{/if}
        </Command.List>
      </Command.Root>
    </Dialog.Content>
  </Dialog.Portal>
</Dialog.Root>
