<script lang="ts">
  import { untrack } from "svelte"
  import Open from "@lucide/svelte/icons/book-open"
  import Pencil from "@lucide/svelte/icons/pencil"
  import Again from "@lucide/svelte/icons/rotate-cw"
  import Trash from "@lucide/svelte/icons/trash-2"
  import type { Document } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useDeleteDocument, useRenameDocument, useRetryDocument } from "@/queries/documents"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Menu from "@/ui/Menu.svelte"
  import Row from "@/ui/Row.svelte"
  let { doc, listed = false, ondeleted }: { doc: Document; listed?: boolean; ondeleted?: () => void } = $props()
  const w = useWorkspace()
  const t = m.knowledge
  const [retry, rename, del] = untrack(() => [useRetryDocument(w.id), useRenameDocument(w.id), useDeleteDocument(w.id)] as const)
  let renaming = $state(false)
  let deleting = $state(false)
  let title = $state("")
  const problem = $derived(!title.trim() ? t.titleRequired : [...title.trim()].length > 200 ? t.titleTooLong : undefined)
  async function again() {
    try {
      await retry.mutateAsync(doc.id)
      toast.success(t.retried(doc.title))
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  async function save(e: Event) {
    e.preventDefault()
    if (problem) return
    if (title.trim() !== doc.title) {
      try {
        await rename.mutateAsync({ documentId: doc.id, title: title.trim() })
        toast.success(t.renamed)
      } catch {
        return // shown in the dialog
      }
    }
    renaming = false
  }
  async function remove() {
    const name = doc.title
    try {
      await del.mutateAsync(doc.id)
    } catch {
      return false // shown in the dialog
    }
    toast.success(t.deleted(name))
    ondeleted?.()
  }
</script>

<Menu
  label="{m.common.actions}: {doc.title}"
  items={[
    listed && { text: t.open, icon: Open, run: () => go(w.href(`knowledge/${doc.id}`)) },
    { text: t.rename, icon: Pencil, run: () => { title = doc.title; rename.reset(); renaming = true } },
    doc.status !== "pending" && { text: doc.status === "failed" ? t.retry : t.reextract, icon: Again, disabled: retry.isPending, run: again },
    { text: m.common.delete, icon: Trash, danger: true, apart: true, run: () => (deleting = true) },
  ]}
/>
<Dialog bind:open={renaming} size="sm" title={t.renameTitle} description={t.renameDescription}>
  <form id="rename-{doc.id}" novalidate onsubmit={save} class="grid gap-4">
    <Row label={t.titleLabel} error={problem}>{#snippet children({ id, describedby, invalid })}<input {id} class="input" autocomplete="off" maxlength="220" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={title} />{/snippet}</Row>
    {#if rename.error}<Banner title={errorMessage(rename.error)} />{/if}
  </form>
  {#snippet footer()}<button class="btn btn-bare" onclick={() => (renaming = false)}>{m.common.cancel}</button><button class="btn btn-ink" form="rename-{doc.id}" disabled={rename.isPending}>{rename.isPending ? m.common.saving : m.common.save}</button>{/snippet}
</Dialog>
<Confirm bind:open={deleting} title={t.deleteTitle} body={t.deleteBody(doc.title)} action={m.common.delete} run={remove} onclose={() => del.reset()}>{#if del.error}<Banner title={errorMessage(del.error)} />{/if}</Confirm>
