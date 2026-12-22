<script lang="ts">
  import { untrack } from "svelte"
  import Sync from "@lucide/svelte/icons/refresh-cw"
  import type { PostHog } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { formatDateTime } from "@/lib/time"
  import { toast } from "@/lib/toast.svelte"
  import { useDisconnectPostHog, useSavePostHog, useSyncPostHog } from "@/queries/conversions"
  import Banner from "@/ui/Banner.svelte"
  import Choice from "@/ui/Choice.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Row from "@/ui/Row.svelte"
  import Save from "@/ui/Save.svelte"
  import Text from "@/ui/Text.svelte"
  let { data }: { data: PostHog } = $props()
  const w = useWorkspace()
  const t = m.posthog
  const [save, sync, disconnect] = untrack(() => [useSavePostHog(w.id), useSyncPostHog(w.id), useDisconnectPostHog(w.id)] as const)
  let asking = $state(false)
  async function attempt(run: () => Promise<unknown>, done: string) {
    try {
      await run()
      toast.success(done)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
  const form = untrack(() => useForm({
    initial: { region: data.region ?? ("eu" as const), projectId: data.projectId ?? "", key: "", goals: data.goals.join("\n") },
    validate: (v) => ({ projectId: /^\d+$/.test(v.projectId.trim()) ? undefined : t.projectHint, key: !data.connected && !v.key.trim() ? t.keyHint : undefined }),
    async submit(v) {
      const body = { region: v.region, projectId: v.projectId.trim(), apiKey: v.key.trim() || undefined, goals: v.goals.split(/[\n,]/).map((g) => g.trim()).filter(Boolean) }
      if ((await attempt(() => save.mutateAsync(body), t.saved)) !== false) form.reset({ ...v, key: "" })
    },
  }))
</script>

<div class="grid gap-5">
  {#if data.lastError}<Banner title={t.failed}>{data.lastError}</Banner>{/if}
  {#if data.connected}
    <div class="flex flex-wrap items-center justify-between gap-4"><div><p class="font-medium">{data.syncedThrough ? t.syncedThrough(data.syncedThrough) : t.firstSync}</p>{#if data.lastSyncAt}<p class="text-sm text-muted">{formatDateTime(data.lastSyncAt, w.ws.timezone)}</p>{/if}</div><button class="btn btn-quiet" disabled={sync.isPending} onclick={() => attempt(() => sync.mutateAsync(), t.syncStarted)}><Sync />{t.syncNow}</button></div>
  {/if}
  <form novalidate onsubmit={form.submit} class="grid gap-5">
    <Row label={t.region}><Choice name={t.region} value={form.values.region} options={(["eu", "us"] as const).map((r) => ({ value: r, text: t.regions[r] }))} onpick={(r) => (form.values.region = r)} /></Row>
    <Text {form} name="projectId" label={t.project} hint={t.projectHint} inputmode="numeric" maxlength={12} autocomplete="off" />
    <Text {form} name="key" type="password" autocomplete="new-password" maxlength={4096} label={t.key} hint={data.connected ? `${t.keep} ${t.keyHint}` : t.keyHint} />
    <Text {form} name="goals" rows={3} label={t.goals} hint={t.goalsHint} />
    <div class="flex gap-2"><Save dirty={form.dirty} saving={form.submitting} text={t.save} />{#if data.connected}<button type="button" class="btn btn-bare text-red" onclick={() => (asking = true)}>{t.disconnect}</button>{/if}</div>
  </form>
</div>
<Confirm bind:open={asking} title={t.disconnect} body={t.confirm} action={t.disconnect} cancel={t.cancel} run={() => attempt(() => disconnect.mutateAsync(), t.removed)} />
