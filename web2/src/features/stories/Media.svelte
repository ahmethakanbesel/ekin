<script lang="ts">
  import { untrack } from "svelte"
  import Music from "@lucide/svelte/icons/music"
  import Film from "@lucide/svelte/icons/film"
  import Photo from "@lucide/svelte/icons/image"
  import type { RevisionMedia } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { query } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useSaveRevisionMedia } from "@/queries/library"
  /** A revision's stock and music: what is in the library already, and a button to save the rest. */
  let { of, media }: { of: { storyId: string; deliverableId: string; number: number }; media: RevisionMedia[] } = $props()
  const w = useWorkspace()
  const t = m.library.revision
  const icon = { music: Music, video: Film, photo: Photo }
  const save = untrack(() => useSaveRevisionMedia(w.id, of))
</script>

<ul class="rows text-sm">{#each media as x (x.key)}{const Icon = $derived(icon[x.kind])}<li class="flex items-center gap-3 py-2.5"><Icon class="shrink-0 text-muted" /><div class="min-w-0 flex-1"><p class="truncate">{x.title}</p><p class="truncate text-xs text-muted">{[t.sources[x.source], x.author].filter(Boolean).join(" · ")}</p></div>
  {#if x.asset}<a class="link text-xs whitespace-nowrap" href={w.href("library") + query({ asset: x.asset.id })} aria-label={t.open(x.title)}>{x.asset.provisional ? t.provisional : t.inLibrary}</a>{/if}
  {#if w.canEdit && (!x.asset || x.asset.provisional) && x.source !== "library"}{const saving = $derived(save.isPending && save.variables === x.key)}<button class="btn btn-quiet btn-sm" disabled={save.isPending} onclick={() => save.mutate(x.key, { onSuccess: (a) => void toast.success(t.saved(a.title)), onError: (e) => void toast.error(errorMessage(e)) })}>{#if saving}<span class="spinner"></span>{/if}{saving ? t.saving : t.save}</button>{/if}</li>{/each}</ul>
