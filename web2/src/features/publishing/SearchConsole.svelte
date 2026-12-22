<script lang="ts">
  import { untrack } from "svelte"
  import Sync from "@lucide/svelte/icons/refresh-cw"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useQuery } from "@/lib/query"
  import { formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { searchConsoleQuery, searchPropertiesQuery, useChooseSearchProperty, useConnectSearchConsole, useDisconnectSearchConsole, useSyncSearchConsole } from "@/queries/search"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Skel from "@/ui/Skel.svelte"
  const w = useWorkspace()
  const t = m.searchConsole
  const query = useQuery(() => searchConsoleQuery(w.id))
  const sc = $derived(query.data)
  const props = useQuery(() => ({ ...searchPropertiesQuery(w.id), enabled: w.canManage && !!sc?.connected }))
  const [connect, choose, sync, disconnect] = untrack(() => [useConnectSearchConsole(w.id), useChooseSearchProperty(w.id), useSyncSearchConsole(w.id), useDisconnectSearchConsole(w.id)] as const)
  let away = $state(false)
  let asking = $state(false)
  const busy = $derived(connect.isPending || away)
  const urls = $derived.by(() => {
    const all = (props.data?.properties ?? []).map((p) => p.url)
    return sc?.property && !all.includes(sc.property) ? [sc.property, ...all] : all
  })
  async function attempt(run: () => Promise<unknown>, done?: string) {
    try {
      await run()
      if (done) toast.success(done)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  const start = () => attempt(async () => {
    const url = await connect.mutateAsync()
    away = true
    location.assign(url)
  })
  async function leave() {
    try {
      await disconnect.mutateAsync()
      toast.success(t.disconnected)
    } catch {
      return false // shown in the dialog
    }
  }
</script>

{#snippet button()}{#if w.canManage}<button class={["btn", sc?.connected ? "btn-quiet" : "btn-ink"]} disabled={busy} onclick={start}>{busy ? t.connecting : sc?.connected ? t.reconnect : t.connect}</button>{/if}{/snippet}

<Panel title={t.title} description={t.description}>
  {#if query.isPending}<Skel rows={2} />
  {:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
  {:else if sc && !sc.configured}<Banner tone="warning" title={t.notConfiguredTitle}>{t.notConfiguredBody}{#snippet action()}<a class="btn btn-quiet btn-sm" href="/system">{m.youtube.systemLink}</a>{/snippet}</Banner>
  {:else if sc && !sc.connected}<div class="flex flex-wrap items-center justify-between gap-4"><div><p class="font-medium">{t.notConnected}</p><p class="text-sm text-muted">{t.notConnectedBody}</p></div>{@render button()}</div>
  {:else if sc}
    <div class="grid gap-5">
      {#if sc.lastError}<Banner title={t.syncFailed}>{sc.lastError}</Banner>{/if}
      <div class="flex flex-wrap items-center justify-between gap-4">
        <div><p class="font-medium">{sc.syncedThrough ? t.syncedThrough(sc.syncedThrough) : sc.property ? t.firstSync : t.chooseFirst}</p>{#if sc.lastSyncAt}<p class="text-sm text-muted">{t.lastSync(formatDateTime(sc.lastSyncAt, w.ws.timezone))}</p>{/if}</div>
        <div class="flex flex-wrap gap-2">{#if w.canEdit && sc.property}<button class="btn btn-quiet" disabled={sync.isPending} onclick={() => attempt(() => sync.mutateAsync(), t.syncStarted)}><Sync />{t.syncNow}</button>{/if}{@render button()}{#if w.canManage}<button class="btn btn-bare text-red" onclick={() => (asking = true)}>{t.disconnect}</button>{/if}</div>
      </div>
      {#if w.canManage}<Row label={t.property} hint={props.isError ? errorMessage(props.error) : t.propertyHint}>{#snippet children({ id, describedby })}<Pick {id} {describedby} value={sc!.property ?? ""} placeholder={props.isPending ? m.common.loading : t.choose} disabled={choose.isPending || props.isPending} options={urls.map((u) => ({ value: u, text: u }))} onpick={(u) => u !== sc!.property && attempt(() => choose.mutateAsync(u), t.propertySaved)} />{/snippet}</Row>
      {:else}<p><span class="text-muted">{t.property}:</span> {sc.property ?? t.none}</p>{/if}
    </div>
  {/if}
</Panel>
<Confirm bind:open={asking} title={t.disconnectTitle} body={t.disconnectBody} action={t.disconnect} run={leave} onclose={() => disconnect.reset()}>{#if disconnect.error}<Banner title={errorMessage(disconnect.error)} />{/if}</Confirm>
