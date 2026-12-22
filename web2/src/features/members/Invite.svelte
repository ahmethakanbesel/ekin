<script lang="ts">
  import { untrack } from "svelte"
  import Copy from "@lucide/svelte/icons/copy"
  import Check from "@lucide/svelte/icons/check"
  import type { Role } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useCreateInvitation } from "@/queries/members"
  import Banner from "@/ui/Banner.svelte"
  import Choice from "@/ui/Choice.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  import { ROLES } from "./roles"
  /** Invites someone by address, then shows the link that lets them in. */
  let { open = $bindable(false) }: { open: boolean } = $props()
  const w = useWorkspace()
  const t = m.members
  const create = untrack(() => useCreateInvitation(w.id))
  let made = $state.raw<{ email: string; url: string; expiresAt: string; emailed: boolean }>()
  let copied = $state(false)
  let field = $state<HTMLInputElement>()
  const form = useForm({
    initial: { email: "", role: "editor" as Role },
    validate: (v) => ({ email: /^[^\s@]+@[^\s@]+$/.test(v.email.trim()) ? undefined : t.emailInvalid }),
    async submit(v) {
      try {
        const res = await create.mutateAsync({ email: v.email.trim(), role: v.role })
        made = { email: res.invitation.email, url: new URL(res.url, location.origin).href, expiresAt: res.invitation.expiresAt, emailed: res.emailed ?? false }
      } catch {
        // shown in the dialog
      }
    },
  })
  $effect(() => { if (open) untrack(() => { form.reset(); create.reset(); made = undefined; copied = false }) })
  async function copy() {
    try {
      await navigator.clipboard.writeText(made!.url)
      copied = true
      toast.success(t.copied)
    } catch {
      field?.select()
      toast.error(t.copyFailed)
    }
  }
</script>

<Dialog bind:open size="sm" title={made ? t.linkTitle : t.inviteTitle} description={made ? (made.emailed ? t.linkEmailed(made.email) : t.linkDescription(made.email)) : t.inviteDescription}>
  {#if made}
    <Row label={t.link} hint={t.linkExpires(formatDateTime(made.expiresAt, w.ws.timezone))}>{#snippet children({ id, describedby })}<div class="flex gap-2"><input bind:this={field} {id} class="input" readonly value={made!.url} aria-describedby={describedby} onfocus={(e) => e.currentTarget.select()} /><button class="btn btn-quiet" onclick={copy}>{#if copied}<Check />{:else}<Copy />{/if}{t.copy}</button></div>{/snippet}</Row>
  {:else}
    <form id="invite" novalidate onsubmit={form.submit} class="grid gap-5">
      <Text {form} name="email" type="email" label={t.email} placeholder={t.emailPlaceholder} autocomplete="off" />
      <Row label={t.role}><Choice column name={t.role} value={form.values.role} options={ROLES.map((r) => ({ value: r, text: m.roles[r], hint: m.roleHints[r] }))} onpick={(r) => (form.values.role = r)} /></Row>
      {#if create.error}<Banner title={errorMessage(create.error)} />{/if}
    </form>
  {/if}
  {#snippet footer()}{#if made}<button class="btn btn-ink" onclick={() => (open = false)}>{t.done}</button>{:else}<button class="btn btn-bare" onclick={() => (open = false)}>{m.common.cancel}</button><button class="btn btn-ink" form="invite" disabled={form.submitting}>{form.submitting ? m.common.creating : t.createInvite}</button>{/if}{/snippet}
</Dialog>
