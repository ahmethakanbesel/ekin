<script lang="ts">
  import { untrack } from "svelte"
  import type { DeliverableKind, Template } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { useQueryClient } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { keys } from "@/queries/keys"
  import { useGenerateTemplate } from "@/queries/templates"
  import Banner from "@/ui/Banner.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  import { watchDraft } from "./drafts.svelte"
  import Kinds from "./Kinds.svelte"
  import { TEMPLATE_LIMITS } from "./model"
  /** Asks the agent to draft a template from a channel or a site. */
  let { open = $bindable(false), kind }: { open: boolean; kind: DeliverableKind } = $props()
  const w = useWorkspace()
  const qc = useQueryClient()
  const t = m.templates.generate
  const generate = untrack(() => useGenerateTemplate(w.id))
  const form = useForm({
    initial: { channel: "", notes: "", kinds: ["video"] as DeliverableKind[] },
    validate: (v) => ({
      channel: !v.channel.trim() ? t.channelRequired : [...v.channel.trim()].length > TEMPLATE_LIMITS.channel ? t.channelTooLong : undefined,
      notes: [...v.notes.trim()].length > TEMPLATE_LIMITS.notes ? t.notesTooLong : undefined,
      kinds: v.kinds.length ? undefined : t.kindsRequired,
    }),
    async submit(v) {
      const channel = v.channel.trim()
      let job
      try {
        job = await generate.mutateAsync({ channel, notes: v.notes.trim() || undefined, kinds: v.kinds })
      } catch {
        return // shown in the dialog
      }
      watchDraft(w.id, job.id, channel, qc.getQueryData<Template[]>(keys.templates(w.id)))
      toast.success(t.queued, { description: t.queuedBody, action: { label: t.viewJobs, onClick: () => void go(w.href("jobs")) } })
      open = false
    },
  })
  $effect(() => { if (open) untrack(() => { form.reset({ channel: "", notes: "", kinds: [kind] }); generate.reset() }) })
</script>

<Dialog bind:open title={t.title} description={t.description} hold={form.dirty}>
  <form id="generate" novalidate onsubmit={form.submit} class="grid gap-5">
    <Text {form} name="channel" label={t.channel} placeholder={t.channelPlaceholder} autocomplete="off" spellcheck="false" />
    <Text {form} name="notes" rows={3} label={t.notes} hint={t.notesHint} placeholder={t.notesPlaceholder} />
    <Row label={t.kinds} error={form.error("kinds")}>{#snippet children({ invalid })}<Kinds value={form.values.kinds} {invalid} onchange={(k) => (form.values.kinds = k)} />{/snippet}</Row>
    {#if generate.error}<Banner title={errorMessage(generate.error)} />{/if}
  </form>
  {#snippet footer()}<button class="btn btn-bare" onclick={() => (open = false)}>{m.common.cancel}</button><button class="btn btn-ink" form="generate" disabled={form.submitting}>{form.submitting ? t.submitting : t.submit}</button>{/snippet}
</Dialog>
