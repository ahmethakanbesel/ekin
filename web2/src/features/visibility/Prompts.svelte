<script lang="ts">
  import { untrack } from "svelte"
  import Trash from "@lucide/svelte/icons/trash-2"
  import type { VisibilityPrompt } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { x } from "@/i18n/ui"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { useQuery } from "@/lib/query"
  import { toast } from "@/lib/toast.svelte"
  import { useAddPrompt, useDeletePrompt, useDraftPrompts, useUpdatePrompt, visibilityQuery } from "@/queries/visibility"
  import Badge from "@/ui/Badge.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  /** The questions put to the assistants. */
  let { prompts, setUp }: { prompts: VisibilityPrompt[]; setUp: boolean } = $props()
  const w = useWorkspace()
  const t = m.visibility.prompts
  const [add, draft, update, remove] = untrack(() => [useAddPrompt(w.id), useDraftPrompts(w.id), useUpdatePrompt(w.id), useDeletePrompt(w.id)] as const)
  let text = $state("")
  // Drafting is a job; look for its prompts until they come, or for five minutes.
  let waiting = $state.raw<{ count: number; until: number }>()
  const polling = $derived(!!waiting && prompts.length <= waiting.count && now() < waiting.until)
  useQuery(() => ({ ...visibilityQuery(w.id, polling), enabled: polling }))
  async function attempt(run: () => Promise<unknown>) {
    try {
      await run()
      return true
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
  async function submit(e: Event) {
    e.preventDefault()
    if (text.trim() && (await attempt(() => add.mutateAsync(text.trim())))) text = ""
  }
  async function start() {
    const count = prompts.length
    if (!(await attempt(() => draft.mutateAsync(10)))) return
    waiting = { count, until: Date.now() + 5 * 60_000 }
    toast.success(t.drafting)
  }
  async function drop(p: VisibilityPrompt) {
    if (await attempt(() => remove.mutateAsync(p.id))) toast.success(x.removed(p.text), { action: { label: x.undo, onClick: () => void attempt(() => add.mutateAsync(p.text)) } })
  }
</script>

{#if w.canEdit}
  <div class="mb-5 flex flex-wrap gap-2">
    <form onsubmit={submit} class="flex min-w-0 flex-1 basis-80 gap-2"><input class="input" aria-label={t.add} placeholder={t.placeholder} maxlength="500" bind:value={text} /><button class="btn btn-quiet" disabled={!text.trim() || add.isPending}>{t.add}</button></form>
    <button class="btn btn-quiet" disabled={!setUp || draft.isPending || polling} title={setUp ? undefined : t.setUpFirst} onclick={start}>{#if polling}<span class="spinner"></span>{/if}{t.draft}</button>
  </div>
{/if}
{#if prompts.length}
  <ul class="panel divide-y divide-line px-5">
    {#each prompts as p (p.id)}
      <li class="flex items-center gap-4 py-3.5"><Toggle label="{p.active ? t.turnOff : t.turnOn}: {p.text}" checked={p.active} disabled={!w.canEdit || update.isPending} onchange={(active) => attempt(() => update.mutateAsync({ id: p.id, active }))} /><p class={["min-w-0 flex-1", !p.active && "text-muted"]}>{p.text}</p>{#if p.source === "agent"}<Badge text={t.byAgent} tone="muted" />{/if}{#if p.coveredBy}<a class="link text-sm" href={w.href(`stories/${p.coveredBy}`)}>{t.covered}</a>{/if}{#if w.canEdit}<button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.remove}: {p.text}" title={t.remove} disabled={remove.isPending} onclick={() => drop(p)}><Trash /></button>{/if}</li>
    {/each}
  </ul>
{:else}<p class="text-muted">{t.empty}</p>{/if}
<p class="mt-3 text-sm text-muted">{t.count(prompts.length)}</p>
