<script lang="ts">
  import { tick, untrack } from "svelte"
  import Pencil from "@lucide/svelte/icons/pencil"
  import Sticky from "@lucide/svelte/icons/sticky-note"
  import type { Revision } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { useAnnotateRevision } from "@/queries/stories"
  /** The one team note on a revision, written or changed in place. Saving blank text removes it. */
  let { workspaceId, storyId, deliverableId, revision: r, canEdit, nameOf, timezone, lang }: { workspaceId: string; storyId: string; deliverableId: string; revision: Revision; canEdit: boolean; nameOf: (id: string | undefined) => string | undefined; timezone: string; lang: string } = $props()
  const MAX = 4000
  const uid = $props.id()
  let draft = $state<string | null>(null)
  let field = $state<HTMLTextAreaElement>()
  let opener = $state<HTMLButtonElement>()
  const save = untrack(() => useAnnotateRevision(workspaceId, storyId, deliverableId))
  const length = $derived([...(draft ?? "").trim()].length)
  async function open(text: string) {
    draft = text
    await tick()
    field?.focus()
  }
  async function close() {
    draft = null
    save.reset()
    await tick()
    opener?.focus()
  }
  const submit = (text: string) => save.mutate({ number: r.number, text }, { onSuccess: close })
  function key(e: KeyboardEvent) {
    if (e.key === "Escape") void close()
    else if (e.key === "Enter" && (e.metaKey || e.ctrlKey) && length <= MAX) submit(draft!)
    else return
    e.preventDefault()
    e.stopPropagation()
  }
</script>

{#if draft !== null}
  <form class="mt-2 grid gap-2" onsubmit={(e) => { e.preventDefault(); if (length <= MAX) submit(draft!) }}>
    <label for={uid} class="text-xs text-muted"><span class="font-medium text-ink">{m.annotation.label}</span> · {m.annotation.hint}</label>
    <textarea id={uid} bind:this={field} class="input" {lang} rows="3" placeholder={m.annotation.placeholder} bind:value={draft} disabled={save.isPending} aria-invalid={length > MAX || !!save.error || undefined} onkeydown={key}></textarea>
    {#if save.error}<p role="alert" class="text-sm text-red">{errorMessage(save.error)}</p>{/if}
    <div class="flex items-center gap-1.5"><button class="btn btn-ink btn-sm" disabled={length > MAX || save.isPending}>{m.annotation.save}</button><button type="button" class="btn btn-bare btn-sm" onclick={close}>{m.annotation.cancel}</button>{#if r.annotation}<button type="button" class="btn btn-bare btn-sm" onclick={() => submit("")}>{m.annotation.remove}</button>{/if}<span class={["num ml-auto text-xs", length > MAX ? "text-red" : "text-muted"]}>{m.annotation.count(length, MAX)}</span></div>
  </form>
{:else if r.annotation}
  <div class="mt-2 rounded-xl bg-fill px-3 py-2"><p class="flex items-center gap-1.5 text-xs text-muted"><Sticky class="size-3.5!" /><span class="min-w-0 flex-1" title={formatDateTime(r.annotation.at, timezone)}>{m.annotation.label} · {m.annotation.by(nameOf(r.annotation.by), formatRelative(r.annotation.at, now()))}</span>{#if canEdit}<button bind:this={opener} class="btn btn-bare btn-icon btn-sm -my-1" aria-label={m.annotation.edit} onclick={() => open(r.annotation!.text)}><Pencil /></button>{/if}</p><p class="mt-0.5 text-sm whitespace-pre-wrap" {lang}>{r.annotation.text}</p></div>
{:else if canEdit}<button bind:this={opener} class="mt-1.5 inline-flex items-center gap-1.5 text-xs text-muted hover:text-ink" onclick={() => open("")}><Sticky class="size-3.5!" />{m.annotation.add}</button>{/if}
