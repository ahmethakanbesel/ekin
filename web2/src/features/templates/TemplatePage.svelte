<script lang="ts">
  import { untrack } from "svelte"
  import Copy from "@lucide/svelte/icons/copy"
  import Pencil from "@lucide/svelte/icons/pencil"
  import Trash from "@lucide/svelte/icons/trash-2"
  import { isApiError } from "@/api/client"
  import Markdown from "@/features/stories/Markdown.svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { useQuery } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { templateQuery, useDeleteTemplate, useDuplicateTemplate } from "@/queries/templates"
  import Back from "@/ui/Back.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Note from "@/ui/Note.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Card from "./Card.svelte"
  import { bodyStyle, headingStyle, HEX, isEditable } from "./model"
  let { templateId }: { templateId: string } = $props()
  const w = useWorkspace()
  const t = m.templates
  const query = useQuery(() => templateQuery(w.id, templateId))
  const x = $derived(query.data)
  const [duplicate, del] = untrack(() => [useDuplicateTemplate(w.id), useDeleteTemplate(w.id)] as const)
  let deleting = $state(false)
  async function copy() {
    try {
      const made = await duplicate.mutateAsync(templateId)
      toast.success(t.duplicated(made.name))
      void go(w.href(`templates/${made.id}`))
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  async function remove() {
    const name = x?.name ?? ""
    try {
      await del.mutateAsync(templateId)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
    toast.success(t.deleted(name))
    void go(w.href("templates"))
  }
</script>

<div class="page">
  <Back href={w.href("templates")} text={m.nav.templates} />
  {#if x}
    {const mine = $derived(isEditable(x))}
    {const palette = $derived(x.palette.filter((c) => HEX.test(c)))}
    <div class="grid items-center gap-x-10 gap-y-6 lg:grid-cols-[minmax(0,1.1fr)_minmax(0,1fr)]">
      <div class="overflow-hidden rounded-2xl shadow-float"><Card template={x} size="lg" /></div>
      <div>
        <h1 class="text-[1.75rem] leading-tight outline-none" tabindex="-1">{x.name}</h1>
        {#if x.description}<p class="mt-2 text-muted">{x.description}</p>{/if}
        <dl class="mt-4 grid grid-cols-[auto_minmax(0,1fr)] gap-x-6 gap-y-1.5 text-sm [&_dt]:text-muted">
          <dt>{t.kinds}</dt><dd>{x.kinds.map((k) => m.values.kind[k] ?? k).join(" + ")} · {t.source[x.source] ?? x.source}</dd>
          {#if x.inspiration}<dt>{t.inspiration}</dt><dd>{x.inspiration}</dd>{/if}
          {#if mine}<dt>{t.updated}</dt><dd title={formatDateTime(x.updatedAt, w.ws.timezone)}>{formatRelative(x.updatedAt, Math.max(now(), Date.parse(x.updatedAt)))}</dd>{/if}
        </dl>
        {#if w.canEdit}
          <div class="mt-6 flex flex-wrap gap-2">
            {#if mine}<a class="btn btn-ink" href={w.href(`templates/${x.id}/edit`)}><Pencil />{m.common.edit}</a>{/if}
            <button class="btn btn-quiet" disabled={duplicate.isPending} onclick={copy}><Copy />{t.duplicate}</button>
            {#if mine}<button class="btn btn-bare text-red" onclick={() => (deleting = true)}><Trash />{m.common.delete}</button>{/if}
          </div>
        {/if}
        <div class="mt-5 [&>p]:mb-0">{#if !w.canEdit}<Note text={t.readOnlyHint} />{:else if !mine}<Note text={t.builtinReadOnly} />{/if}</div>
      </div>
    </div>
    <div class="mt-12 grid items-start gap-x-12 gap-y-10 border-t border-line pt-10 lg:grid-cols-[minmax(0,1fr)_19rem]">
      <section><h2 class="mb-4 text-lg">{t.guide}</h2><div class="max-w-[46rem]"><Markdown source={x.guide} /></div></section>
      <aside class="grid gap-8">
        <section><h2 class="mb-3 text-base">{t.palette}</h2>{#if palette.length}<ul class="grid gap-2">{#each palette as c, i (i)}<li class="flex items-center gap-3"><span class="size-9 rounded-lg shadow-control" style="background:{c}"></span><span class="font-mono text-sm uppercase">{c}</span></li>{/each}</ul>{:else}<p class="text-sm text-muted">{t.noPalette}</p>{/if}</section>
        <section><h2 class="mb-3 text-base">{t.fonts}</h2><p class="text-sm text-muted">{t.headingFont} · {x.headingFont}</p><p class="text-2xl leading-tight break-words" style={headingStyle(x.headingFont)}>{x.name}</p><p class="mt-4 text-sm text-muted">{t.bodyFont} · {x.bodyFont}</p><p style={bodyStyle(x.bodyFont)}>{t.sampleBody}</p></section>
        {#if x.kinds.includes("video")}<section><h2 class="mb-2 text-base">{t.musicMood}</h2><p class={x.musicMood ? "" : "text-muted"}>{x.musicMood || t.noMusicMood}</p></section>{/if}
      </aside>
    </div>
    <Confirm bind:open={deleting} title={t.deleteTitle} body={t.deleteBody(x.name)} action={m.common.delete} run={remove} />
  {:else if query.isPending}<Skel />
  {:else if isApiError(query.error) && (query.error.status === 404 || query.error.status === 400)}<Empty title={t.notFound} />
  {:else}<Failed error={query.error} retry={() => query.refetch()} />{/if}
</div>
