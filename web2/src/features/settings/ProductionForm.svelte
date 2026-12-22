<script lang="ts">
  import { untrack } from "svelte"
  import type { WorkspaceProduction } from "@/api/client"
  import { fromProduction, toProduction, toSelfReview } from "@/features/pipelines/model"
  import TemplatePick from "@/features/templates/TemplatePick.svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { guardLeave } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { pipelinesQuery } from "@/queries/pipelines"
  import { useSaveWorkspaceProduction } from "@/queries/production"
  import Group from "@/ui/Group.svelte"
  import SaveBar from "@/ui/SaveBar.svelte"
  import { changedLabels, countSet, serverResolved } from "./production"
  import ProductionFields from "./ProductionFields.svelte"
  let { stored, readOnly }: { stored: WorkspaceProduction; readOnly: boolean } = $props()
  const w = useWorkspace()
  const t = m.settings.production
  const save = untrack(() => useSaveWorkspaceProduction(w.id))
  const pipelines = useQuery(() => pipelinesQuery(w.id))
  const initial = untrack(() => fromProduction(stored.defaults, stored.selfReviewRounds))
  const template = untrack(() => stored.templateId ?? "")
  let value = $state.raw(initial)
  let templateId = $state(template)
  const counted = countSet(initial, { video: true, longVideo: true })
  const changed = $derived([...(templateId !== template ? [t.defaultTemplate] : []), ...changedLabels(value, initial)])
  const overriding = $derived((pipelines.data ?? []).filter(({ definition: d }) => d.production !== undefined || d.selfReviewRounds !== undefined || d.templateId !== undefined || !!d.noTemplate).length)
  guardLeave(() => (changed.length ? m.editor.discardTitle : null))
  async function submit(e: Event) {
    e.preventDefault()
    try {
      await save.mutateAsync({ defaults: toProduction(value) ?? {}, selfReviewRounds: toSelfReview(value), templateId: templateId || undefined })
      toast.success(t.saved)
    } catch {
      // shown in the bar
    }
  }
</script>

<form novalidate onsubmit={submit}>
  <p class="mb-7 text-sm text-muted">{t.serverNote(stored.server.profile)} {m.settings.setCount(counted.set + (template ? 1 : 0), counted.total + 1, w.ws.name)}{#if pipelines.data}{" · "}<a class="link" href={w.href("pipelines")}>{overriding ? t.reach(overriding) : t.allFollow}</a>{/if}</p>
  <Group title={t.groups.style}><TemplatePick top kinds={["video", "article"]} label={t.defaultTemplate} hint={t.defaultTemplateHint} value={templateId} onchange={(id) => (templateId = id)} dirty={templateId !== template} {readOnly} /></Group>
  <ProductionFields {value} onchange={(v) => (value = v)} saved={initial} inherited={serverResolved(stored.server)} here={w.ws.name} video longVideo {readOnly} />
  {#if !readOnly}<SaveBar {changed} saving={save.isPending} text={t.save} error={save.error ? errorMessage(save.error) : undefined} ondiscard={() => { value = initial; templateId = template }} />{/if}
</form>
