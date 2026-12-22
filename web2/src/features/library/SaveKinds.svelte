<script lang="ts">
  import { untrack } from "svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { toast } from "@/lib/toast.svelte"
  import { librarySettingsQuery, useSaveLibrarySettings } from "@/queries/library"
  import Failed from "@/ui/Failed.svelte"
  import Note from "@/ui/Note.svelte"
  import Row from "@/ui/Row.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  /** Which kinds of media are kept for reuse. A switch takes effect at once. */
  const w = useWorkspace()
  const t = m.library.settings
  const settings = useQuery(() => librarySettingsQuery(w.id))
  const save = untrack(() => useSaveLibrarySettings(w.id))
  const KINDS = ["music", "video", "photo"] as const
  const hints = { music: t.musicHint, video: t.videoHint, photo: t.photoHint }
  async function change(kind: (typeof KINDS)[number], on: boolean) {
    try {
      await save.mutateAsync({ ...settings.data!, [kind]: on })
      toast.success(t.saved)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

{#if !w.canManage}<Note text={t.readOnly} />{/if}
<h2 class="text-[1.0625rem]">{t.title}</h2>
<p class="mt-1 mb-4 max-w-[42rem] text-sm text-muted">{t.description}</p>
{#if settings.isPending}<Skel rows={3} />
{:else if settings.isError}<Failed error={settings.error} retry={() => settings.refetch()} />
{:else}
  <div class="rows max-w-[42rem]">
    {#each KINDS as k (k)}<div class="py-4"><Row line label={t[k]} hint={hints[k]}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} checked={save.isPending && save.variables ? save.variables[k] : settings.data[k]} disabled={!w.canManage || save.isPending} onchange={(on) => change(k, on)} />{/snippet}</Row></div>{/each}
  </div>
{/if}
