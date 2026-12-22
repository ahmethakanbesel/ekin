<script lang="ts">
  import { isApiError } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { go, route } from "@/lib/router.svelte"
  import { useLogin } from "@/queries/auth"
  import Banner from "@/ui/Banner.svelte"
  import Text from "@/ui/Text.svelte"
  import Guest from "./Guest.svelte"
  import { safeNext, validateLoginSearch } from "./search"
  const login = useLogin()
  const form = useForm({
    initial: { email: "", password: "" },
    validate: (v) => ({ email: v.email.trim() ? undefined : m.auth.emailRequired, password: v.password.trim() ? undefined : m.auth.passwordRequired }),
    submit: async (v) => {
      try {
        await login.mutateAsync({ email: v.email.trim(), password: v.password })
      } catch {
        return // shown in the banner
      }
      await go(safeNext(validateLoginSearch(route.search).next), { replace: true })
    },
  })
</script>

<svelte:head><title>{m.auth.signInTitle} · Ekin</title></svelte:head>
<Guest>
  <form class="panel grid gap-5 p-7" novalidate onsubmit={form.submit}>
    <div><h1 class="text-xl">{m.auth.signInTitle}</h1><p class="mt-1 text-muted">{m.auth.signInDescription}</p></div>
    <Text {form} name="email" label={m.auth.email} type="email" autocomplete="username" />
    <Text {form} name="password" label={m.auth.password} type="password" autocomplete="current-password" />
    <!-- Here a 401 is a wrong email or password, not an ended session. -->
    {#if login.error}<Banner title={isApiError(login.error) && login.error.status === 401 ? m.auth.wrongCredentials : errorMessage(login.error)} />{/if}
    <button class="btn btn-ink min-h-10.5" disabled={form.submitting}>{#if form.submitting}<span class="spinner"></span>{/if}{form.submitting ? m.auth.signingIn : m.auth.signIn}</button>
  </form>
  <p class="mt-5 text-center text-sm text-muted">{m.auth.noAccount} <code class="font-mono text-ink">{m.auth.noAccountCommand}</code>.</p>
</Guest>
