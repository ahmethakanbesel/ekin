<script lang="ts">
  import { untrack } from "svelte"
  import type { ProductionValues } from "@/features/pipelines/model"
  import { fromProduction } from "@/features/pipelines/model"
  import type { VoiceOverrideValues } from "@/features/voice/model"
  import VoiceOverride from "@/features/voice/VoiceOverride.svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { workspaceProductionQuery } from "@/queries/production"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { countSet, layerResolved, serverResolved } from "./production"
  import ProductionFields from "./ProductionFields.svelte"
  /** What a pipeline or a request changes about how stories are made; the rest comes from the workspace. */
  let { layer, value, onchange, voice, onvoice, language, video, longVideo, readOnly = false }: { layer: "pipeline" | "request"; value: ProductionValues; onchange: (v: ProductionValues) => void; voice: VoiceOverrideValues; onvoice: (v: VoiceOverrideValues) => void; language: string; video: boolean; longVideo: boolean; readOnly?: boolean } = $props()
  const w = useWorkspace()
  const defaults = useQuery(() => workspaceProductionQuery(w.id))
  const t = m.settings.production
  const here = $derived(layer === "pipeline" ? t.thisPipeline : t.thisRequest)
  const changed = $derived(countSet(value, { video, longVideo }).set + [voice.engine, voice.voice, voice.speed].filter(Boolean).length)
  const summary = $derived(changed ? t.changed(changed, here.toLowerCase()) : t.allInherited(w.ws.name))
  let open = $state(untrack(() => changed > 0))
</script>

<Panel title={t.title} description={layer === "pipeline" ? t.pipelineDescription : t.requestDescription}>
  <div class="flex flex-wrap items-center gap-x-4 gap-y-2">
    <p class="flex-1">{summary}. <a class="link" href={w.href("settings/production")}>{t.workspaceLink}</a></p>
    {#if !open}<button type="button" class="btn btn-quiet" onclick={() => (open = true)}>{t.change}</button>{/if}
  </div>
  {#if open}
    <div class="mt-6">
      {#if defaults.isPending}<Skel />
      {:else if defaults.isError}<Failed error={defaults.error} retry={() => defaults.refetch()} />
      {:else}
        <ProductionFields {value} {onchange} inherited={layerResolved(fromProduction(defaults.data.defaults, defaults.data.selfReviewRounds), serverResolved(defaults.data.server), w.ws.name)} {here} {video} {longVideo} {readOnly} />
        {#if video}<VoiceOverride {language} value={voice} onchange={onvoice} {readOnly} />{/if}
      {/if}
    </div>
  {/if}
</Panel>
