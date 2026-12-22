<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus"
  import Play from "@lucide/svelte/icons/play"
  import Pencil from "@lucide/svelte/icons/pencil"
  import Trash from "@lucide/svelte/icons/trash-2"
  import Flow from "@lucide/svelte/icons/workflow"
  import type { Pipeline } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { useQuery } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { go } from "@/lib/router.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { pipelineHue } from "@/lib/tones"
  import { pipelinesQuery, useDeletePipeline, usePausePipeline, useResumePipeline } from "@/queries/pipelines"
  import Confirm from "@/ui/Confirm.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Head from "@/ui/Head.svelte"
  import Menu from "@/ui/Menu.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  import Run from "./Run.svelte"
  import { outputLines, scheduleText } from "./summary"
  import Week from "./Week.svelte"
  const w = useWorkspace()
  const t = m.pipelines
  const list = useQuery(() => pipelinesQuery(w.id))
  // svelte-ignore state_referenced_locally
  const pause = usePausePipeline(w.id), resume = useResumePipeline(w.id), del = useDeletePipeline(w.id)
  let turning = $state<Record<string, boolean>>({})
  let running = $state.raw<Pipeline | null>(null)
  let deleting = $state.raw<Pipeline | null>(null)
  const target = useRetained(() => deleting)
  async function turn(p: Pipeline, on: boolean) {
    if (p.id in turning) return
    turning[p.id] = on
    try {
      await (on ? resume : pause).mutateAsync(p.id)
      toast.success(on ? t.resumed(p.definition.name) : t.paused(p.definition.name))
    } catch (err) {
      toast.error(errorMessage(err))
    }
    delete turning[p.id]
  }
  async function remove() {
    const p = target.current
    if (!p) return
    try {
      await del.mutateAsync(p.id)
      toast.success(t.deleted(p.definition.name))
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
</script>

{#snippet add()}{#if w.canEdit}<a class="btn btn-ink" href={w.href("pipelines/new")}><Plus />{t.new}</a>{/if}{/snippet}

<div class="page">
  <Head title={t.title} description={t.description}>{#snippet actions()}{#if list.data?.length}{@render add()}{/if}{/snippet}</Head>
  {#if list.isPending}<Skel />
  {:else if list.isError}<Failed error={list.error} retry={() => list.refetch()} />
  {:else if !list.data.length}<Empty icon={Flow} title={t.emptyTitle} body={t.emptyBody}>{@render add()}</Empty>
  {:else}
    <ul class="panel divide-y divide-line px-5">
      {#each list.data as p (p.id)}
        {const def = $derived(p.definition)}
        {const on = $derived(turning[p.id] ?? p.status === "active")}
        {const s = $derived(def.schedule)}
        <li class="grid items-center gap-x-6 gap-y-3 py-5 md:grid-cols-[auto_minmax(0,1.5fr)_minmax(0,1fr)_auto] xl:grid-cols-[auto_minmax(0,1.6fr)_minmax(0,1fr)_minmax(0,1fr)_auto]">
          <Toggle checked={on} disabled={!w.canEdit} label="{on ? t.pause : t.resume}: {def.name}" onchange={(v) => turn(p, v)} />
          <div class={["min-w-0 transition-opacity", !on && "opacity-65"]}>
            <p class="flex items-center gap-2.5"><span class={["size-2.5 shrink-0 rounded-[0.1875rem]", pipelineHue(p.id).bg]}></span><a class="truncate font-medium hover:underline" href={w.href(`pipelines/${p.id}`)}>{def.name}</a></p>
            {#each outputLines(def) as l (l.kind)}<p class="mt-0.5 text-sm text-muted">{l.text}{l.lead ? ` · ${t.lead}` : ""}</p>{/each}
            <p class="mt-0.5 text-sm text-muted">{m.pipelineForm.sourceKinds[def.source.kind]}{def.source.kind === "knowledge" && def.source.refs?.length ? ` · ${def.source.refs.length}` : ""} · {m.values.language[def.language] ?? def.language}</p>
          </div>
          <div class="min-w-0 text-sm max-md:col-span-full">
            {#if s}<p class="font-medium" title={s.cron}>{scheduleText(s.cron) ?? s.cron}</p><p class="truncate text-muted">{s.timezone} · {t.batch(s.batch)}</p>{:else}<p class="text-muted">{m.common.manual}</p>{/if}
          </div>
          <div class="min-w-0 text-sm max-xl:hidden">{#if p.nextRunAt}<p class="text-muted">{t.columns.nextRun}</p><p title={formatDateTime(p.nextRunAt, w.ws.timezone)}>{formatRelative(p.nextRunAt, now())}</p>{:else if !on}<p class="text-muted">{t.status.paused}</p>{/if}</div>
          {#if w.canEdit}
            <div class="flex items-center gap-1.5 max-md:col-span-full">
              <button class="btn btn-quiet btn-sm" aria-label="{t.runNow}: {def.name}" onclick={() => (running = p)}><Play />{t.runNow}</button>
              <Menu label="{m.common.actions}: {def.name}" items={[{ text: m.common.edit, icon: Pencil, run: () => go(w.href(`pipelines/${p.id}`)) }, { text: m.common.delete, icon: Trash, danger: true, apart: true, run: () => (deleting = p) }]} />
            </div>
          {/if}
        </li>
      {/each}
    </ul>
    <Week pipelines={list.data} />
  {/if}
</div>

<Run pipeline={running} onclose={() => (running = null)} />
<Confirm open={!!deleting} title={t.deleteTitle} body={t.deleteBody(target.current?.definition.name ?? "")} action={m.common.delete} run={remove} onclose={() => (deleting = null)} />
