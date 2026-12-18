import { useState, type FormEvent } from "react"
import { useQuery, useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import { api, call, type Schemas } from "@/api/client"
import { ErrorState } from "@/components/page"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Skeleton } from "@/components/ui/skeleton"
import { Row } from "@/features/pipelines/form-parts"
import { useWorkspace } from "@/features/workspaces/context"
import { m } from "@/i18n"
import { errorMessage } from "@/lib/errors"
import { keys } from "@/queries/keys"

const path = "/workspaces/{workspaceId}/seo/o11"
const t = m.wallet
const usd = new Intl.NumberFormat("en-US", {
  style: "currency",
  currency: "USD",
  maximumFractionDigits: 6,
})

export function WalletCard() {
  const { id: workspaceId } = useWorkspace()
  const status = useQuery({
    queryKey: keys.wallet(workspaceId),
    queryFn: ({ signal }) =>
      call(api.GET(path, { params: { path: { workspaceId } }, signal })),
  })
  if (status.isPending) return <Skeleton className="h-32" />
  if (status.isError)
    return (
      <ErrorState error={status.error} onRetry={() => void status.refetch()} />
    )
  return (
    <WalletForm
      key={workspaceId + status.data.revision}
      workspaceId={workspaceId}
      data={status.data}
    />
  )
}

function WalletForm({
  workspaceId,
  data,
}: {
  workspaceId: string
  data: Schemas["WalletSettings"]
}) {
  const cache = useQueryClient()
  const [busy, setBusy] = useState(false)
  const [confirm, setConfirm] = useState(false)
  // Keep the key in the password input only, outside the query and mutation caches.
  async function save(body: Schemas["WalletUpdate"]) {
    setBusy(true)
    try {
      const next = await call(
        api.PUT(path, { params: { path: { workspaceId } }, body })
      )
      cache.setQueryData(keys.wallet(workspaceId), next)
      toast.success(body.disconnect ? t.removed : t.saved)
    } catch (err) {
      toast.error(errorMessage(err))
    } finally {
      setBusy(false)
    }
  }
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (busy || confirm) return
    const form = new FormData(e.currentTarget)
    const amount = String(form.get("limit")).trim()
    const [whole, fraction = ""] = amount.split(".")
    const monthlyMicros = Number(whole + fraction.padEnd(6, "0"))
    if (
      !/^\d+(\.\d{1,6})?$/.test(amount) ||
      !Number.isSafeInteger(monthlyMicros)
    ) {
      toast.error(t.invalid)
      return
    }
    void save({
      revision: data.revision,
      monthlyMicros,
      cardId: String(form.get("card")).trim(),
      apiKey: String(form.get("key")).trim() || undefined,
    })
  }
  return (
    <Card>
      <CardHeader>
        <CardTitle>{t.title}</CardTitle>
        <CardDescription>{t.hint}</CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={submit}>
          <fieldset disabled={busy} className="grid gap-4">
            <dl className="flex flex-wrap gap-8 text-sm">
              <div>
                <dt className="text-muted-foreground">{t.billed}</dt>
                <dd className="font-mono">
                  {usd.format(data.billedMicros / 1e6)}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground">{t.reserved}</dt>
                <dd className="font-mono">
                  {usd.format(data.reservedMicros / 1e6)}
                </dd>
              </div>
            </dl>
            <Row
              label={t.key}
              htmlFor="wallet-key"
              hint={data.configured ? t.keep : undefined}
            >
              <Input
                id="wallet-key"
                name="key"
                type="password"
                autoComplete="new-password"
                required={!data.configured}
                maxLength={4096}
              />
            </Row>
            <Row label={t.card} htmlFor="wallet-card" hint={t.cardHint}>
              <Input id="wallet-card" name="card" defaultValue={data.cardId} />
            </Row>
            <Row label={t.limit} htmlFor="wallet-limit" hint={t.limitHint}>
              <Input
                id="wallet-limit"
                name="limit"
                inputMode="decimal"
                required
                defaultValue={String(data.monthlyMicros / 1e6)}
              />
            </Row>
            {confirm ? (
              <p role="alert" className="text-sm">
                {t.confirm}
              </p>
            ) : null}
            <div className="flex gap-2">
              {confirm ? (
                <>
                  <Button
                    type="button"
                    variant="destructive"
                    onClick={() =>
                      void save({
                        revision: data.revision,
                        disconnect: true,
                        cardId: "",
                        monthlyMicros: 0,
                      })
                    }
                  >
                    {t.disconnect}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    onClick={() => setConfirm(false)}
                  >
                    {t.cancel}
                  </Button>
                </>
              ) : (
                <>
                  <Button type="submit">{busy ? t.saving : t.save}</Button>
                  {data.configured ? (
                    <Button
                      type="button"
                      variant="outline"
                      onClick={() => setConfirm(true)}
                    >
                      {t.disconnect}
                    </Button>
                  ) : null}
                </>
              )}
            </div>
          </fieldset>
        </form>
      </CardContent>
    </Card>
  )
}
