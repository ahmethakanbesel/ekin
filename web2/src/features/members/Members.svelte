<script lang="ts">
  import { untrack } from "svelte"
  import UserPlus from "@lucide/svelte/icons/user-plus"
  import UserMinus from "@lucide/svelte/icons/user-minus"
  import LogOut from "@lucide/svelte/icons/log-out"
  import X from "@lucide/svelte/icons/x"
  import type { Invitation, Member, Role } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { now } from "@/lib/now.svelte"
  import { useQuery, useQueryClient } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { go } from "@/lib/router.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { meQuery } from "@/queries/auth"
  import { forgetWorkspace, invitationsQuery, membersQuery, useChangeMemberRole, useRemoveMember, useRevokeInvitation } from "@/queries/members"
  import Badge from "@/ui/Badge.svelte"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Invite from "./Invite.svelte"
  import { roleItems } from "./roles"
  const w = useWorkspace()
  const qc = useQueryClient()
  const t = m.members
  const me = useQuery(meQuery)
  const selfId = $derived(me.data?.id ?? "")
  const members = useQuery(() => membersQuery(w.id))
  const invitations = useQuery(() => ({ ...invitationsQuery(w.id), enabled: w.canManage }))
  const self = $derived(members.data?.find((x) => x.userId === selfId))
  const [change, remove, revoke] = untrack(() => [useChangeMemberRole(w.id, selfId), useRemoveMember(w.id, selfId), useRevokeInvitation(w.id)] as const)
  let inviting = $state(false)
  let removing = $state.raw<Member | null>(null)
  let revoking = $state.raw<Invitation | null>(null)
  const target = useRetained(() => removing)
  const invitation = useRetained(() => revoking)
  const leaving = $derived(target.current?.userId === selfId)
  async function setRole(x: Member, role: Role) {
    if (role === x.role) return
    try {
      await change.mutateAsync({ userId: x.userId, role })
      toast.success(t.roleChanged(x.name, m.roles[role]))
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  async function dismiss() {
    const x = target.current!
    const { id, ws } = w
    const self = leaving
    try {
      await remove.mutateAsync(x.userId)
    } catch {
      return false // shown in the dialog
    }
    if (self) {
      toast.success(t.left(ws.name))
      await go("/")
      forgetWorkspace(qc, id)
    } else toast.success(t.removed(x.name))
  }
  async function withdraw() {
    try {
      await revoke.mutateAsync(invitation.current!.id)
      toast.success(t.revoked)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
</script>

<div class="mb-4 flex flex-wrap gap-2">
  {#if w.canManage}<button class="btn btn-ink" onclick={() => (inviting = true)}><UserPlus />{t.invite}</button>{/if}
  {#if self}<button class="btn btn-quiet" onclick={() => (removing = self)}><LogOut />{t.leave}</button>{/if}
</div>
{#if members.isPending}<Skel rows={3} />
{:else if members.isError}<Failed error={members.error} retry={() => members.refetch()} />
{:else}
  <div class="panel scroll px-5">
    <table class="table [&_tr:last-child_td]:border-b-0">
      <thead><tr><th>{t.columns.name}</th><th>{t.columns.role}</th><th class="max-md:hidden">{t.columns.joined}</th><th><span class="sr-only">{m.common.actions}</span></th></tr></thead>
      <tbody>
        {#each members.data as x (x.userId)}
          <tr>
            <td><p class="flex items-center gap-2 font-medium">{x.name}{#if x.userId === selfId}<Badge text={t.you} tone="muted" />{/if}</p><p class="text-sm break-all text-muted">{x.email}</p></td>
            <td class="w-40">{#if w.canManage}<Pick small label="{t.role}: {x.name}" value={x.role} disabled={change.isPending} options={roleItems.map((r) => ({ value: r.value, text: r.label }))} onpick={(r) => setRole(x, r as Role)} />{:else}{m.roles[x.role]}{/if}</td>
            <td class="num whitespace-nowrap max-md:hidden">{formatDateTime(x.joinedAt, w.ws.timezone)}</td>
            <td class="w-10">{#if w.canManage && x.userId !== selfId}<button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.remove}: {x.name}" title={t.remove} onclick={() => (removing = x)}><UserMinus /></button>{/if}</td>
          </tr>
        {/each}
      </tbody>
    </table>
  </div>
{/if}
{#if w.canManage}
  <h2 class="mt-10 mb-3 text-[1.0625rem]">{t.invitationsTitle}</h2>
  {#if invitations.isPending}<Skel rows={2} />
  {:else if invitations.isError}<Failed error={invitations.error} retry={() => invitations.refetch()} />
  {:else if !invitations.data.length}<p class="text-muted">{t.invitationsEmpty}</p>
  {:else}
    <ul class="panel divide-y divide-line px-5">
      {#each invitations.data as i (i.id)}
        <li class="flex items-center gap-4 py-3"><div class="min-w-0 flex-1"><p class="font-medium break-all">{i.email}</p><p class="text-sm text-muted">{t.columns.invited} {formatDateTime(i.createdAt, w.ws.timezone)} · {t.columns.expires} <span title={formatDateTime(i.expiresAt, w.ws.timezone)}>{formatRelative(i.expiresAt, now())}</span></p></div><Badge text={m.roles[i.role]} /><button class="btn btn-bare btn-icon btn-sm text-muted" aria-label="{t.revoke}: {i.email}" title={t.revoke} onclick={() => (revoking = i)}><X /></button></li>
      {/each}
    </ul>
  {/if}
{/if}
<Invite bind:open={inviting} />
<Confirm open={!!removing} title={leaving ? t.leaveTitle : t.removeTitle} body={leaving ? t.leaveBody(w.ws.name) : t.removeBody(target.current?.name ?? "", w.ws.name)} action={leaving ? t.leave : t.remove} run={dismiss} onclose={() => { removing = null; remove.reset() }}>{#if remove.error}<Banner title={errorMessage(remove.error)} />{/if}</Confirm>
<Confirm open={!!revoking} title={t.revokeTitle} body={t.revokeBody(invitation.current?.email ?? "")} action={t.revoke} cancel={t.keep} run={withdraw} onclose={() => (revoking = null)} />
