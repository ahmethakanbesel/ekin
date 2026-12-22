<script lang="ts">
  import User from "@lucide/svelte/icons/user"
  import Server from "@lucide/svelte/icons/server"
  import Out from "@lucide/svelte/icons/log-out"
  import Sun from "@lucide/svelte/icons/sun-medium"
  import Moon from "@lucide/svelte/icons/moon"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { initials } from "@/lib/format"
  import { useQuery, useQueryClient } from "@/lib/query"
  import { go } from "@/lib/router.svelte"
  import { theme, toggleTheme } from "@/lib/theme.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { meQuery, useLogout } from "@/queries/auth"
  import Menu from "@/ui/Menu.svelte"
  let { wide = false }: { wide?: boolean } = $props()
  const me = useQuery(() => meQuery())
  const logout = useLogout()
  const qc = useQueryClient()
  async function signOut() {
    try {
      await logout.mutateAsync()
    } catch (err) {
      return void toast.error(m.auth.signOutFailed, { description: errorMessage(err) })
    }
    await go("/login", { force: true })
    // Nothing of this user survives for the next one.
    qc.removeQueries()
  }
</script>

{#if me.data}
  {const u = $derived(me.data)}
  <Menu
    label="{u.name || u.email}. {m.auth.userMenu}"
    side={wide ? "top" : "bottom"}
    align="start"
    class={wide ? "flex min-w-0 flex-1 items-center gap-2.5 rounded-xl p-1.5 text-left transition-colors hover:bg-fill" : "rounded-full"}
    items={[
      { text: m.auth.account, icon: User, href: "/account" },
      { text: m.nav.system, icon: Server, href: "/system" },
      { text: theme.current === "dark" ? m.theme.toLight : m.theme.toDark, icon: theme.current === "dark" ? Sun : Moon, run: toggleTheme },
      { text: m.auth.signOut, icon: Out, apart: true, disabled: logout.isPending, run: signOut },
    ]}
  >
    {#snippet trigger()}<span class="grid size-8 shrink-0 place-items-center rounded-full bg-blue-soft text-xs font-semibold text-blue-ink">{initials(u.name || u.email)}</span>{#if wide}<span class="min-w-0 truncate text-sm font-medium">{u.name}</span>{/if}{/snippet}
    {#snippet head()}<p class="font-medium">{u.name}</p><p class="max-w-60 truncate text-sm text-muted">{u.email}</p>{/snippet}
  </Menu>
{/if}
