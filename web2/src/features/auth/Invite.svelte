<script lang="ts">
  import MailX from "@lucide/svelte/icons/mail-x"
  import { isApiError } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { useQuery } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { browserTimezone, formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { invitationQuery, meQuery, useAcceptInvitation } from "@/queries/auth"
  import Badge from "@/ui/Badge.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Text from "@/ui/Text.svelte"
  import Guest from "./Guest.svelte"
  import { confirmError, newPasswordError, personNameError } from "./validation"
  let { token }: { token: string } = $props()
  const gone = (err: unknown) => isApiError(err) && (err.status === 404 || err.status === 400)
  // svelte-ignore state_referenced_locally
  const code = token
  const preview = useQuery(() => invitationQuery(code))
  // Only to warn about switching accounts; a 401 just means signed out.
  const me = useQuery(() => meQuery())
  const accept = useAcceptInvitation(code)
  const existing = $derived(!!preview.data?.accountExists)
  const form = useForm({
    initial: { name: "", password: "", confirm: "" },
    validate: (v) => existing ? { password: v.password ? undefined : m.auth.passwordRequired } : { name: personNameError(v.name), password: newPasswordError(v.password), confirm: confirmError(v.password, v.confirm) },
    submit: async (v) => {
      try {
        const res = await accept.mutateAsync(existing ? { password: v.password } : { name: v.name.trim(), password: v.password })
        toast.success(m.invite.joined(preview.data!.workspaceName))
        void go(`/w/${res.workspaceId}`, { replace: true })
      } catch {
        // shown in the banner
      }
    },
  })
</script>

<Guest>
  {#if preview.isPending}<Skel rows={3} />
  {:else if preview.isError}
    {#if gone(preview.error)}<Empty icon={MailX} title={m.invite.notFoundTitle} body={m.invite.notFoundBody}>{#if me.data}<a class="btn btn-ink" href="/">{m.errors.goHome}</a>{:else}<a class="btn btn-ink" href="/login">{m.invite.goToSignIn}</a>{/if}</Empty>
    {:else}<Failed error={preview.error} retry={() => preview.refetch()} />{/if}
  {:else}
    {const inv = $derived(preview.data)}
    <form class="panel grid gap-5 p-7" novalidate onsubmit={form.submit}>
      <div><h1 class="text-xl">{m.invite.title(inv.workspaceName)}</h1><p class="mt-1 text-muted">{m.invite.description}</p></div>
      <dl class="grid grid-cols-[auto_1fr] gap-x-5 gap-y-2 [&_dt]:text-muted">
        <dt>{m.invite.invitedEmail}</dt><dd class="break-all">{inv.email}</dd>
        <dt>{m.invite.role}</dt><dd><Badge text={m.roles[inv.role]} /> <span class="text-sm text-muted">{m.roleHints[inv.role]}</span></dd>
        <dt>{m.invite.expires}</dt><dd>{formatDateTime(inv.expiresAt, browserTimezone())}</dd>
      </dl>
      {#if me.data && !me.isError && me.data.email.toLowerCase() !== inv.email.toLowerCase()}<Banner tone="warning" title={m.invite.switchNote(me.data.email, inv.email)} />{/if}
      <p>{existing ? m.invite.existingAccount : m.invite.newAccount}</p>
      <!-- Lets password managers file the new password under the right account. -->
      <input type="email" name="email" value={inv.email} autocomplete="username" readonly hidden />
      {#if !existing}<Text {form} name="name" label={m.invite.name} autocomplete="name" />{/if}
      <Text {form} name="password" label={m.invite.password} type="password" autocomplete={existing ? "current-password" : "new-password"} hint={existing ? undefined : m.account.newPasswordHint} />
      {#if !existing}<Text {form} name="confirm" label={m.invite.confirmPassword} type="password" autocomplete="new-password" />{/if}
      {#if accept.error}
        {#if isApiError(accept.error) && accept.error.status === 401}<Banner title={m.invite.wrongPassword} />
        {:else if gone(accept.error)}<Banner title={m.invite.notFoundTitle}>{m.invite.notFoundBody}</Banner>
        {:else}<Banner title={errorMessage(accept.error)} />{/if}
      {/if}
      <button class="btn btn-ink min-h-10.5" disabled={form.submitting}>{form.submitting ? m.invite.joining : existing ? m.invite.signInToJoin : m.invite.createAndJoin}</button>
    </form>
  {/if}
</Guest>
