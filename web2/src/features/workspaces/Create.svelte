<script lang="ts">
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { go } from "@/lib/router.svelte"
  import { browserTimezone } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useCreateWorkspace } from "@/queries/workspaces"
  import Dialog from "@/ui/Dialog.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  import Zone from "@/ui/Zone.svelte"
  import { workspaceNameError } from "./validation"
  let { open = $bindable(false) }: { open: boolean } = $props()
  const create = useCreateWorkspace()
  const form = useForm({
    initial: { name: "", timezone: browserTimezone() },
    validate: (v) => ({ name: workspaceNameError(v.name) }),
    submit: async (v) => {
      try {
        const ws = await create.mutateAsync({ name: v.name.trim(), timezone: v.timezone })
        toast.success(m.workspace.created(ws.name))
        open = false
        void go(`/w/${ws.id}/pipelines`)
      } catch (err) {
        toast.error(errorMessage(err))
      }
    },
  })
</script>

<Dialog bind:open title={m.workspace.createTitle} description={m.workspace.createDescription} onclose={() => form.reset()}>
  <form id="ws-create" class="grid gap-5" novalidate onsubmit={form.submit}>
    <Text {form} name="name" label={m.workspace.name} placeholder={m.workspace.namePlaceholder} autocomplete="off" />
    <Row label={m.workspace.timezone}>{#snippet children({ id })}<Zone {id} value={form.values.timezone} onpick={(z) => (form.values.timezone = z)} />{/snippet}</Row>
  </form>
  {#snippet footer()}
    <button class="btn btn-quiet" onclick={() => (open = false)}>{m.common.cancel}</button>
    <button class="btn btn-ink" form="ws-create" disabled={form.submitting}>{form.submitting ? m.common.creating : m.common.create}</button>
  {/snippet}
</Dialog>
