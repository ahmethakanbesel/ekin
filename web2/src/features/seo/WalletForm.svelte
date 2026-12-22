<script lang="ts">
  import { untrack } from "svelte"
  import { api, call, type Schemas } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { useForm } from "@/lib/form.svelte"
  import { useQueryClient } from "@/lib/query"
  import { toast } from "@/lib/toast.svelte"
  import { keys } from "@/queries/keys"
  import Confirm from "@/ui/Confirm.svelte"
  import Save from "@/ui/Save.svelte"
  import Text from "@/ui/Text.svelte"
  let { data }: { data: Schemas["WalletSettings"] } = $props()
  const w = useWorkspace()
  const qc = useQueryClient()
  const t = m.wallet
  const usd = new Intl.NumberFormat("en-US", { style: "currency", currency: "USD", maximumFractionDigits: 6 })
  let asking = $state(false)
  /** Dollars with up to six decimals, as whole micro-dollars. */
  function micros(amount: string): number | undefined {
    const s = amount.trim()
    if (!/^\d+(\.\d{1,6})?$/.test(s)) return
    const [whole = "", fraction = ""] = s.split(".")
    const n = Number(whole + fraction.padEnd(6, "0"))
    return Number.isSafeInteger(n) ? n : undefined
  }
  async function put(body: Schemas["WalletUpdate"]) {
    try {
      const next = await call(api.PUT("/workspaces/{workspaceId}/seo/o11", { params: { path: { workspaceId: w.id } }, body }))
      qc.setQueryData(keys.wallet(w.id), next)
      toast.success(body.disconnect ? t.removed : t.saved)
    } catch (err) {
      toast.error(errorMessage(err))
      return false
    }
  }
  const form = untrack(() => useForm({
    initial: { key: "", card: data.cardId, limit: String(data.monthlyMicros / 1e6) },
    validate: (v) => ({ key: !data.configured && !v.key.trim() ? t.key : undefined, limit: micros(v.limit) === undefined ? t.invalid : undefined }),
    submit: (v) => put({ revision: data.revision, monthlyMicros: micros(v.limit)!, cardId: v.card.trim(), apiKey: v.key.trim() || undefined }),
  }))
</script>

<form novalidate onsubmit={form.submit} class="grid gap-5">
  <dl class="flex flex-wrap gap-x-10 gap-y-3 [&_dd]:text-xl [&_dd]:font-semibold [&_dt]:text-sm [&_dt]:text-muted"><div><dt>{t.billed}</dt><dd class="num">{usd.format(data.billedMicros / 1e6)}</dd></div><div><dt>{t.reserved}</dt><dd class="num">{usd.format(data.reservedMicros / 1e6)}</dd></div></dl>
  <Text {form} name="key" type="password" autocomplete="new-password" maxlength={4096} label={t.key} hint={data.configured ? t.keep : undefined} />
  <Text {form} name="card" label={t.card} hint={t.cardHint} autocomplete="off" />
  <Text {form} name="limit" inputmode="decimal" label={t.limit} hint={t.limitHint} autocomplete="off" />
  <div class="flex gap-2"><Save dirty={form.dirty} saving={form.submitting} text={t.save} />{#if data.configured}<button type="button" class="btn btn-bare text-red" onclick={() => (asking = true)}>{t.disconnect}</button>{/if}</div>
</form>
<Confirm bind:open={asking} title={t.disconnect} body={t.confirm} action={t.disconnect} cancel={t.cancel} run={() => put({ revision: data.revision, disconnect: true, cardId: "", monthlyMicros: 0 })} />
