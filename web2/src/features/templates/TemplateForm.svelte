<script lang="ts">
  import { untrack } from "svelte"
  import { isApiError, type Template, type TemplateInput } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { templateQuery, useCreateTemplate, useUpdateTemplate } from "@/queries/templates"
  import Back from "@/ui/Back.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Fields from "./Fields.svelte"
  import { emptyTemplateValues, fromTemplate, isEditable } from "./model"
  /** A new template, or one to change. */
  let { templateId }: { templateId?: string } = $props()
  const w = useWorkspace()
  const t = m.templates.form
  const query = useQuery(() => ({ ...templateQuery(w.id, templateId ?? ""), enabled: !!templateId, refetchOnWindowFocus: false }))
  let base = $state.raw<Template>()
  $effect(() => { if (query.data && !untrack(() => base)) base = query.data })
  const [create, update] = untrack(() => [useCreateTemplate(w.id), useUpdateTemplate(w.id, templateId ?? "")] as const)
  let error = $state.raw<unknown>(null)
  let reloading = $state(false)
  const back = $derived(templateId ? w.href(`templates/${templateId}`) : w.href("templates"))
  async function submit(input: TemplateInput) {
    error = null
    try {
      const saved = base ? await update.mutateAsync({ ...input, version: base.version }) : await create.mutateAsync(input)
      toast.success(base ? t.saved : t.created)
      void go(w.href(`templates/${saved.id}`), { force: true })
      return true
    } catch (err) {
      error = err
      if (!isApiError(err, "StaleVersion")) toast.error(errorMessage(err))
      return false
    }
  }
  async function reload() {
    reloading = true
    const fresh = (await query.refetch()).data
    if (fresh) { base = fresh; error = null }
    reloading = false
  }
</script>

<div class="page">
  <Back href={w.href("templates")} text={m.nav.templates} />
  {#if templateId && query.isError && !base}
    {#if isApiError(query.error) && (query.error.status === 404 || query.error.status === 400)}<Empty title={m.templates.notFound} />{:else}<Failed error={query.error} retry={() => query.refetch()} />{/if}
  {:else if templateId && !base}<Skel />
  {:else if !w.canEdit || (base && !isEditable(base))}<Empty title={w.canEdit ? m.templates.builtinReadOnly : t.forbidden}><a class="btn btn-quiet" href={back}>{m.common.back}</a></Empty>
  {:else}
    <Head title={base ? t.editTitle : t.createTitle} description={base?.name} />
    {#key base?.version}
      <Fields initial={base ? fromTemplate(base) : emptyTemplateValues()} text={base ? t.submitSave : t.submitCreate} {back} {submit}>
        {#snippet banner()}
          {#if isApiError(error, "StaleVersion")}<Banner tone="warning" title={t.staleTitle}>{t.staleBody}{#snippet action()}<button type="button" class="btn btn-quiet btn-sm" disabled={reloading} onclick={reload}>{m.common.reload}</button>{/snippet}</Banner>
          {:else if error}<Banner title={t.serverError}>{errorMessage(error)}</Banner>{/if}
        {/snippet}
      </Fields>
    {/key}
  {/if}
</div>
