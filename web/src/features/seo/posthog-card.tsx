import { useState, type FormEvent } from "react"
import { useQuery } from "@tanstack/react-query"
import { RefreshCwIcon } from "lucide-react"
import { toast } from "sonner"

import type { PostHog } from "@/api/client"
import { Banner, ErrorState } from "@/components/page"
import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Skeleton } from "@/components/ui/skeleton"
import { Textarea } from "@/components/ui/textarea"
import { Row } from "@/features/pipelines/form-parts"
import { useCan, useWorkspace } from "@/features/workspaces/context"
import { m } from "@/i18n"
import { errorMessage } from "@/lib/errors"
import { formatDateTime } from "@/lib/time"
import {
  postHogQuery,
  useDisconnectPostHog,
  useSavePostHog,
  useSyncPostHog,
} from "@/queries/conversions"

const t = m.posthog
const REGIONS = ["eu", "us"] as const
type Region = (typeof REGIONS)[number]

/** Settings › SEO: the PostHog project Ekin reads conversions from. Owners edit. */
export function PostHogCard() {
  const workspace = useWorkspace()
  const query = useQuery(postHogQuery(workspace.id))
  if (query.isPending) return <Skeleton className="h-32" />
  if (query.isError)
    return (
      <ErrorState error={query.error} onRetry={() => void query.refetch()} />
    )
  // A saved change reloads the form from the server's copy.
  return (
    <PostHogForm
      key={
        workspace.id + (query.data.lastSyncAt ?? "") + query.data.goals.join()
      }
      data={query.data}
    />
  )
}

function PostHogForm({ data }: { data: PostHog }) {
  const workspace = useWorkspace()
  const canEdit = useCan("edit")
  const save = useSavePostHog(workspace.id)
  const sync = useSyncPostHog(workspace.id)
  const disconnect = useDisconnectPostHog(workspace.id)
  const [region, setRegion] = useState<Region>(data.region ?? "eu")
  const [confirm, setConfirm] = useState(false)
  const busy = save.isPending || disconnect.isPending

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    if (busy) return
    const form = new FormData(e.currentTarget)
    const apiKey = String(form.get("key")).trim()
    try {
      await save.mutateAsync({
        region,
        projectId: String(form.get("project")).trim(),
        apiKey: apiKey || undefined,
        goals: String(form.get("goals"))
          .split(/[\n,]/)
          .map((g) => g.trim())
          .filter(Boolean),
      })
      toast.success(t.saved)
      e.currentTarget.reset()
    } catch (err) {
      toast.error(errorMessage(err))
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>{t.title}</CardTitle>
        <CardDescription>{t.hint}</CardDescription>
      </CardHeader>
      <CardContent className="grid gap-4">
        {data.lastError ? (
          <Banner title={t.failed}>
            <p className="break-words">{data.lastError}</p>
          </Banner>
        ) : null}
        {data.connected ? (
          <div className="flex flex-wrap items-center justify-between gap-3 rounded-xl border px-4 py-3">
            <div className="min-w-0 space-y-0.5">
              <p className="text-xs text-muted-foreground">{t.status}</p>
              <p className="font-medium">
                {data.syncedThrough
                  ? t.syncedThrough(data.syncedThrough)
                  : t.firstSync}
              </p>
              {data.lastSyncAt ? (
                <p className="text-xs text-muted-foreground">
                  {formatDateTime(data.lastSyncAt, workspace.timezone)}
                </p>
              ) : null}
            </div>
            {canEdit ? (
              <Button
                variant="outline"
                disabled={sync.isPending}
                onClick={() =>
                  sync.mutate(undefined, {
                    onSuccess: () => toast.success(t.syncStarted),
                    onError: (err) => toast.error(errorMessage(err)),
                  })
                }
              >
                <RefreshCwIcon data-icon="inline-start" />
                {t.syncNow}
              </Button>
            ) : null}
          </div>
        ) : null}
        <form onSubmit={(e) => void submit(e)}>
          <fieldset disabled={busy} className="grid gap-4">
            <div className="grid gap-4 sm:grid-cols-2">
              <Row label={t.region} htmlFor="ph-region">
                <Select
                  items={REGIONS.map((r) => ({
                    value: r,
                    label: t.regions[r],
                  }))}
                  value={region}
                  onValueChange={(v) =>
                    typeof v === "string" && setRegion(v as Region)
                  }
                >
                  <SelectTrigger id="ph-region" className="w-full">
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {REGIONS.map((r) => (
                      <SelectItem key={r} value={r}>
                        {t.regions[r]}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </Row>
              <Row label={t.project} htmlFor="ph-project" hint={t.projectHint}>
                <Input
                  id="ph-project"
                  name="project"
                  inputMode="numeric"
                  required
                  maxLength={12}
                  defaultValue={data.projectId ?? ""}
                />
              </Row>
            </div>
            <Row
              label={t.key}
              htmlFor="ph-key"
              hint={data.connected ? `${t.keep} ${t.keyHint}` : t.keyHint}
            >
              <Input
                id="ph-key"
                name="key"
                type="password"
                autoComplete="new-password"
                required={!data.connected}
                maxLength={4096}
              />
            </Row>
            <Row label={t.goals} htmlFor="ph-goals" hint={t.goalsHint}>
              <Textarea
                id="ph-goals"
                name="goals"
                rows={3}
                className="font-mono text-[13px]"
                defaultValue={data.goals.join("\n")}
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
                      disconnect.mutate(undefined, {
                        onSuccess: () => toast.success(t.removed),
                        onError: (err) => toast.error(errorMessage(err)),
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
                  <Button type="submit">
                    {save.isPending ? t.saving : t.save}
                  </Button>
                  {data.connected ? (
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
