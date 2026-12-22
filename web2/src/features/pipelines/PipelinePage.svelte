<script lang="ts">
  import { untrack } from "svelte"
  import { isApiError, type Pipeline, type PipelineDefinition } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { pipelineQuery, useCreatePipeline, useRedefinePipeline } from "@/queries/pipelines"
  import Back from "@/ui/Back.svelte"
  import Badge from "@/ui/Badge.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Note from "@/ui/Note.svelte"
  import Skel from "@/ui/Skel.svelte"
  import { defaultValues, fromDefinition } from "./model"
  import PipelineForm from "./PipelineForm.svelte"
  /** One pipeline's definition: a new one, or one to change. */
  let { pipelineId }: { pipelineId?: string } = $props()
  const w = useWorkspace()
  const t = m.pipelineForm
  const query = useQuery(() => ({ ...pipelineQuery(w.id, pipelineId ?? ""), enabled: !!pipelineId, refetchOnWindowFocus: false }))
  const gone = $derived(isApiError(query.error) && (query.error.status === 404 || query.error.status === 400))
  // The version being edited: a newer one replaces it only when asked for.
  let base = $state.raw<Pipeline>()
  $effect(() => { if (query.data && !untrack(() => base)) base = query.data })
  const create = untrack(() => useCreatePipeline(w.id))
  const redefine = untrack(() => useRedefinePipeline(w.id, pipelineId ?? ""))
  let error = $state.raw<unknown>(null)
  let reloading = $state(false)
  const stale = $derived(isApiError(error, "StaleVersion"))
  async function submit(definition: PipelineDefinition) {
    error = null
    try {
      if (base) await redefine.mutateAsync({ version: base.version, definition })
      else await create.mutateAsync(definition)
    } catch (err) {
      error = err
      if (!isApiError(err, "StaleVersion")) toast.error(errorMessage(err))
      return false
    }
    toast.success(base ? t.updated : t.created)
    void go(w.href("pipelines"), { force: true })
    return true
  }
  async function reload() {
    reloading = true
    const fresh = (await query.refetch()).data
    if (fresh) { base = fresh; error = null }
    reloading = false
  }
</script>

<div class="page page-narrow">
  <Back href={w.href("pipelines")} text={m.nav.pipelines} />
  {#if pipelineId && query.isError && !base}
    {#if gone}<Empty title={t.notFound} />{:else}<Failed error={query.error} retry={() => query.refetch()} />{/if}
  {:else if pipelineId && !base}<Skel />
  {:else if !pipelineId && !w.canEdit}<Empty title={t.createForbidden} />
  {:else}
    <Head title={base ? (w.canEdit ? t.editTitle : t.viewTitle) : t.createTitle} description={base?.definition.name}>{#snippet actions()}{#if base}<Badge text={m.pipelines.status[base.status]} tone={base.status === "active" ? "success" : "muted"} />{/if}{/snippet}</Head>
    {#if !w.canEdit}<Note text={t.readOnlyHint} />{/if}
    {#key base?.version}
      <PipelineForm initial={base ? fromDefinition(base.definition, w.ws.timezone) : defaultValues(w.ws.timezone)} {submit} text={base ? t.submitSave : t.submitCreate} readOnly={!w.canEdit}>
        {#snippet banner()}
          {#if stale}<Banner tone="warning" title={t.staleTitle}>{t.staleBody}{#snippet action()}<button type="button" class="btn btn-sm btn-quiet" disabled={reloading} onclick={reload}>{m.common.reload}</button>{/snippet}</Banner>
          {:else if error}<Banner title={t.serverError}>{errorMessage(error)}</Banner>{/if}
        {/snippet}
      </PipelineForm>
    {/key}
  {/if}
</div>
