<script lang="ts">
  import { untrack } from "svelte"
  import { toInt } from "@/features/pipelines/model"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { formatInteger } from "@/lib/format"
  import { go } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useRefreshOpportunities } from "@/queries/seo"
  import Banner from "@/ui/Banner.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Num from "@/ui/Num.svelte"
  import Row from "@/ui/Row.svelte"
  import { CONFIRM_CREDITS, seedList } from "./openseo"
  import { useRefreshPlan } from "./plan.svelte"
  let { open = $bindable(false) }: { open: boolean } = $props()
  const w = useWorkspace()
  const t = m.seo
  const plan = useRefreshPlan()
  const refresh = untrack(() => useRefreshOpportunities(w.id))
  let confirming = $state(false)
  const spend = $derived(plan.credits ? formatInteger(plan.credits) : "")
  const warning = $derived.by(() => {
    const p = plan.profile
    if (!p) return
    if (!plan.direct) return p.domain ? undefined : t.refreshNoDomain
    if (!p.projectId) return t.refreshNoProject
    return seedList(p.seeds ?? [], p.topics).length || p.competitors?.length ? undefined : t.refreshNoSeeds
  })
  async function queue(count: number) {
    try {
      await refresh.mutateAsync(count)
      toast.success(t.refreshQueued, { description: t.refreshQueuedBody, action: { label: t.viewJobs, onClick: () => void go(w.href("jobs")) } })
      open = false
    } catch {
      // shown in the dialog
    }
  }
  const form = useForm({
    initial: { count: "20" },
    validate: (v) => { const n = toInt(v.count); return { count: n !== undefined && n >= 1 && n <= 50 ? undefined : t.refreshCountInvalid } },
    // A large spend is asked about once more.
    submit: (v) => (plan.credits && plan.credits > CONFIRM_CREDITS ? void (confirming = true) : queue(Number(v.count))),
  })
  $effect(() => { if (open) untrack(() => { form.reset({ count: "20" }); refresh.reset() }) })
</script>

<Dialog bind:open size="sm" title={t.refreshTitle} description={plan.direct ? t.refreshDescriptionDirect : t.refreshDescription}>
  <form id="refresh" novalidate onsubmit={form.submit} class="grid gap-5">
    <p class="text-sm"><a class="link" href={w.href("jobs")}>{t.jobsLink}</a></p>
    {#if warning}<Banner tone="warning" title={warning} />{/if}
    <Row label={t.refreshCount} hint={t.refreshCountHint} error={form.error("count")}>{#snippet children(x)}<Num {...x} class="max-w-32" min={1} max={50} value={form.values.count} onchange={(s) => (form.values.count = s)} onblur={() => form.touch("count")} />{/snippet}</Row>
    {#if spend}<p>{t.refreshEstimate(spend)}</p>{/if}
    {#if refresh.error}<Banner title={errorMessage(refresh.error)} />{/if}
  </form>
  {#snippet footer()}<button class="btn btn-bare" onclick={() => (open = false)}>{m.common.cancel}</button><button class="btn btn-ink" form="refresh" disabled={refresh.isPending}>{spend ? t.refreshSubmitCredits(spend) : t.refreshSubmit}</button>{/snippet}
</Dialog>
<Confirm bind:open={confirming} danger={false} title={t.refreshConfirmTitle(spend)} body={t.refreshConfirmBody} action={t.refreshConfirm} run={() => queue(Number(form.values.count))} />
