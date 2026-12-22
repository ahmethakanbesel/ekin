<script lang="ts">
  import { isApiError, type User } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useChangePassword, useUpdateMe } from "@/queries/auth"
  import Banner from "@/ui/Banner.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Row from "@/ui/Row.svelte"
  import Text from "@/ui/Text.svelte"
  import Toggle from "@/ui/Toggle.svelte"
  import { confirmError, newPasswordError, personNameError } from "./validation"
  let { me }: { me: User } = $props()
  const update = useUpdateMe()
  const digest = useUpdateMe()
  const change = useChangePassword()
  const name = useForm({
    // svelte-ignore state_referenced_locally
    initial: { name: me.name },
    validate: (v) => ({ name: personNameError(v.name) }),
    submit: async (v) => {
      try {
        await update.mutateAsync({ name: v.name.trim() })
        toast.success(m.account.nameSaved)
      } catch (err) {
        toast.error(errorMessage(err))
      }
    },
  })
  const password = useForm({
    initial: { currentPassword: "", newPassword: "", confirm: "" },
    validate: (v) => ({ currentPassword: v.currentPassword ? undefined : m.auth.passwordRequired, newPassword: newPasswordError(v.newPassword), confirm: confirmError(v.newPassword, v.confirm) }),
    submit: async (v) => {
      try {
        await change.mutateAsync({ currentPassword: v.currentPassword, newPassword: v.newPassword })
        toast.success(m.account.passwordChanged)
        password.reset()
        change.reset()
      } catch {
        // shown in the banner
      }
    },
  })
  // Shows the requested state while the request is in flight.
  const digests = $derived(digest.isPending ? (digest.variables?.emailNotifications ?? me.emailNotifications) : me.emailNotifications)
  async function setDigests(on: boolean) {
    try {
      await digest.mutateAsync({ emailNotifications: on })
      toast.success(on ? m.account.emailDigestsOn : m.account.emailDigestsOff)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
</script>

<Panel title={m.account.profileTitle} description={m.account.profileDescription}>
  <form class="grid gap-5" novalidate onsubmit={name.submit}>
    <Text form={name} name="name" label={m.account.name} autocomplete="name" />
    <Row label={m.account.email} hint={m.account.emailHint}>{#snippet children({ id, describedby })}<input {id} class="input" type="email" value={me.email} disabled aria-describedby={describedby} />{/snippet}</Row>
    <div><button class="btn btn-ink" disabled={name.submitting || !name.dirty}>{name.submitting ? m.common.saving : m.common.save}</button></div>
  </form>
</Panel>
<Panel title={m.account.notificationsTitle} description={m.account.notificationsDescription}>
  <Row line label={m.account.emailDigests} hint={m.account.emailDigestsHint}>{#snippet children({ id, describedby })}<Toggle {id} {describedby} checked={digests} disabled={digest.isPending} onchange={setDigests} />{/snippet}</Row>
</Panel>
<Panel title={m.account.passwordTitle} description={m.account.passwordDescription}>
  <form class="grid gap-5" novalidate onsubmit={password.submit}>
    <Text form={password} name="currentPassword" label={m.account.currentPassword} type="password" autocomplete="current-password" />
    <Text form={password} name="newPassword" label={m.account.newPassword} type="password" autocomplete="new-password" hint={m.account.newPasswordHint} />
    <Text form={password} name="confirm" label={m.account.confirmPassword} type="password" autocomplete="new-password" />
    <!-- The new password is checked above, so the server's ValidationFailed is about the current one. -->
    {#if change.error}<Banner title={isApiError(change.error, "ValidationFailed") ? m.account.wrongPassword : errorMessage(change.error)} />{/if}
    <div><button class="btn btn-ink" disabled={password.submitting}>{password.submitting ? m.common.saving : m.account.changePassword}</button></div>
  </form>
</Panel>
