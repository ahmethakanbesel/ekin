<script lang="ts">
  import { untrack } from "svelte"
  import Out from "@lucide/svelte/icons/external-link"
  import type { Privacy, YouTubeIntegration } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useConnectYouTube, useDisconnectYouTube, useSetYouTubePrivacy } from "@/queries/integrations"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  let { youtube: y }: { youtube: YouTubeIntegration } = $props()
  const w = useWorkspace()
  const t = m.youtube
  const [connect, privacy, disconnect] = untrack(() => [useConnectYouTube(w.id), useSetYouTubePrivacy(w.id), useDisconnectYouTube(w.id)] as const)
  let away = $state(false)
  let asking = $state(false)
  const busy = $derived(connect.isPending || away)
  async function start() {
    try {
      const url = await connect.mutateAsync()
      away = true
      location.assign(url)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  async function set(p: string) {
    if (p === y.privacy) return
    try {
      await privacy.mutateAsync(p as Privacy)
      toast.success(t.privacySaved)
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }
  async function leave() {
    try {
      await disconnect.mutateAsync()
      toast.success(t.disconnected)
    } catch {
      return false // shown in the dialog
    }
  }
</script>

<Panel title={t.title} description={t.description}>
  <div class="grid gap-5">
    {#if !y.configured}<Banner tone="warning" title={t.notConfiguredTitle}>{t.notConfiguredBody}{#snippet action()}<a class="btn btn-quiet btn-sm" href="/system">{t.systemLink}</a>{/snippet}</Banner>{/if}
    <div class="flex flex-wrap items-center justify-between gap-4">
      {#if y.connected}
        <div class="min-w-0"><p class="flex items-center gap-1.5 text-lg font-semibold">{y.channelTitle || y.channelId}{#if y.channelId}<a class="btn btn-bare btn-icon btn-sm" href="https://www.youtube.com/channel/{encodeURIComponent(y.channelId)}" target="_blank" rel="noreferrer" aria-label={t.openChannel} title={t.openChannel}><Out /></a>{/if}</p>{#if y.connectedAt}<p class="text-sm text-muted">{t.connectedAt(formatDateTime(y.connectedAt, w.ws.timezone))}</p>{/if}</div>
      {:else}<div><p class="font-medium">{t.notConnected}</p>{#if y.configured}<p class="text-sm text-muted">{t.notConnectedBody}</p>{/if}</div>{/if}
      {#if w.canManage && (y.configured || y.connected)}
        <div class="flex gap-2">
          {#if y.configured}<button class={["btn", y.connected ? "btn-quiet" : "btn-ink"]} disabled={busy} onclick={start}>{busy ? t.connecting : y.connected ? t.reconnect : t.connect}</button>{/if}
          {#if y.connected}<button class="btn btn-bare text-red" onclick={() => (asking = true)}>{t.disconnect}</button>{/if}
        </div>
      {/if}
    </div>
    {#if y.connected}<Row label={t.privacy} hint={t.privacyHint}>{#snippet children({ id, describedby })}<div class="max-w-xs"><Pick {id} {describedby} value={y.privacy ?? "private"} disabled={!w.canManage || privacy.isPending} options={(["private", "unlisted", "public"] as const).map((p) => ({ value: p, text: m.values.privacy[p] }))} onpick={set} /></div>{/snippet}</Row>{/if}
  </div>
</Panel>
<Confirm bind:open={asking} title={t.disconnectTitle} body={t.disconnectBody(y.channelTitle || y.channelId || t.title)} action={t.disconnect} run={leave} onclose={() => disconnect.reset()}>{#if disconnect.error}<Banner title={errorMessage(disconnect.error)} />{/if}</Confirm>
