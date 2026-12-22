<script lang="ts">
  import { untrack } from "svelte"
  import { useWorkspace } from "@/features/workspaces/context"
  import { workspaceNameError } from "@/features/workspaces/validation"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { now } from "@/lib/now.svelte"
  import { formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useUpdateWorkspace } from "@/queries/workspaces"
  import Banner from "@/ui/Banner.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Text from "@/ui/Text.svelte"
  import Zone from "@/ui/Zone.svelte"
  const w = useWorkspace()
  const update = untrack(() => useUpdateWorkspace(w.id))
  const form = untrack(() => useForm({
    initial: { name: w.ws.name, timezone: w.ws.timezone },
    validate: (v) => ({ name: workspaceNameError(v.name) }),
    async submit(v) {
      const patch: { name?: string; timezone?: string } = {}
      if (v.name.trim() !== w.ws.name) patch.name = v.name.trim()
      if (v.timezone !== w.ws.timezone) patch.timezone = v.timezone
      try {
        await update.mutateAsync(patch)
        toast.success(m.workspace.updated)
      } catch {
        // shown in the form
      }
    },
  }))
</script>

<form novalidate onsubmit={form.submit} class="grid max-w-[34rem] gap-5">
  <Text {form} name="name" label={m.workspace.name} autocomplete="off" disabled={!w.canManage} />
  <Row label={m.workspace.timezone} hint={formatDateTime(new Date(now()).toISOString(), form.values.timezone)}>{#snippet children({ id })}<Zone {id} value={form.values.timezone} onpick={(z) => (form.values.timezone = z)} disabled={!w.canManage} />{/snippet}</Row>
  {#if update.error}<Banner title={errorMessage(update.error)} />{/if}
  {#if w.canManage}<Save dirty={form.dirty} saving={form.submitting} />{/if}
</form>
