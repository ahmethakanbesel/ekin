<script lang="ts">
  import type { MediaKind, MediaSource } from "@/features/pipelines/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { librarySizeQuery } from "@/queries/library"
  /** How much of a kind the library has for a setting that takes from it. */
  let { kind, source }: { kind: MediaKind; source: MediaSource } = $props()
  const w = useWorkspace()
  const size = useQuery(() => librarySizeQuery(w.id, kind))
  const t = m.pipelineForm.production
</script>

{#if size.data}
  {size.data.count === 0 && source === "library" ? t.emptyLibraryOnly : t.inLibrary(size.data.count, size.data.more)}
  {#if size.data.count === 0}<a class="link" href="{w.href('library')}?kind={kind}">{t.openLibrary}</a>{/if}
{/if}
