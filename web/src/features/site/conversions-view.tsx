import { useState } from "react"
import { Link } from "@tanstack/react-router"
import { useQuery } from "@tanstack/react-query"
import { MousePointerClickIcon } from "lucide-react"

import type { ConversionSummary } from "@/api/client"
import { EmptyState, ErrorState, TableSkeleton } from "@/components/page"
import { Button } from "@/components/ui/button"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { useCan, useWorkspace } from "@/features/workspaces/context"
import { m } from "@/i18n"
import { formatInteger } from "@/lib/format"
import { conversionOverviewQuery, postHogQuery } from "@/queries/conversions"

const t = m.conversions
const WINDOWS = [7, 28, 90] as const

/** Visits turned into goal conversions per channel (AI assistants first) and page, from PostHog. */
export function ConversionsView() {
  const workspace = useWorkspace()
  const canManage = useCan("manage")
  const [days, setDays] = useState<number>(28)
  const status = useQuery(postHogQuery(workspace.id))
  const overview = useQuery({
    ...conversionOverviewQuery(workspace.id, days),
    enabled: !!status.data?.syncedThrough,
  })

  if (status.isPending) return <TableSkeleton rows={4} />
  if (status.isError)
    return (
      <ErrorState error={status.error} onRetry={() => void status.refetch()} />
    )
  if (!status.data.connected || !status.data.syncedThrough)
    return (
      <EmptyState
        icon={<MousePointerClickIcon />}
        title={status.data.connected ? t.waitingTitle : t.notConnectedTitle}
        body={status.data.connected ? t.waitingBody : t.notConnectedBody}
        action={
          canManage && !status.data.connected ? (
            <Button
              variant="outline"
              render={
                <Link
                  to="/w/$workspaceId/settings/seo"
                  params={{ workspaceId: workspace.id }}
                />
              }
              nativeButton={false}
            >
              {t.connect}
            </Button>
          ) : null
        }
      />
    )

  return (
    <div className="grid gap-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-sm text-muted-foreground">
          {overview.data?.start && overview.data.end
            ? t.range(overview.data.start, overview.data.end)
            : null}
        </p>
        <Tabs value={String(days)} onValueChange={(v) => setDays(Number(v))}>
          <TabsList aria-label={t.window}>
            {WINDOWS.map((d) => (
              <TabsTrigger key={d} value={String(d)}>
                {t.days(d)}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>
      </div>
      {overview.isPending ? (
        <TableSkeleton rows={4} />
      ) : overview.isError ? (
        <ErrorState
          error={overview.error}
          onRetry={() => void overview.refetch()}
        />
      ) : (
        <>
          {overview.data.goals.length === 0 ? (
            <p className="text-sm text-muted-foreground">{t.noGoals}</p>
          ) : null}
          {overview.data.ai ? (
            <AiSummary ai={overview.data.ai} goals={overview.data.goals} />
          ) : null}
          <Block title={t.channels}>
            <SummaryTable
              rows={overview.data.channels}
              goals={overview.data.goals}
              label={t.channel}
              visits="sessions"
              render={channelName}
            />
          </Block>
          <Block title={t.pages}>
            <SummaryTable
              rows={overview.data.pages}
              goals={overview.data.goals}
              label={t.page}
              visits="views"
              render={(k) => k}
            />
          </Block>
        </>
      )}
    </div>
  )
}

const channelName = (key: string) => t.names[key] ?? key
const visitsOf = (s: ConversionSummary) => s.sessions || s.views
const percent = (x: number) => `${(x * 100).toFixed(1)}%`
const rateOf = (s: ConversionSummary, goal: string) =>
  visitsOf(s) ? (s.goals[goal] ?? 0) / visitsOf(s) : 0

function AiSummary({ ai, goals }: { ai: ConversionSummary; goals: string[] }) {
  return (
    <section
      aria-label={t.aiTitle}
      className="grid gap-3 rounded-xl border bg-muted/20 p-4 sm:grid-cols-2"
    >
      <div>
        <h3 className="font-medium">{t.aiTitle}</h3>
        <p className="text-sm text-muted-foreground">{t.aiHint}</p>
      </div>
      <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3">
        <div>
          <dt className="text-xs text-muted-foreground">{t.sessions}</dt>
          <dd className="tabular text-lg font-semibold">
            {formatInteger(ai.sessions)}
          </dd>
        </div>
        {goals.map((g) => (
          <div key={g}>
            <dt className="truncate text-xs text-muted-foreground" title={g}>
              {g}
            </dt>
            <dd className="tabular text-lg font-semibold">
              {t.rate(ai.goals[g] ?? 0, percent(rateOf(ai, g)))}
            </dd>
          </div>
        ))}
      </dl>
    </section>
  )
}

function Block({
  title,
  children,
}: {
  title: string
  children: React.ReactNode
}) {
  return (
    <section className="min-w-0">
      <h3 className="mb-2 text-sm font-semibold">{title}</h3>
      {children}
    </section>
  )
}

function SummaryTable({
  rows,
  goals,
  label,
  visits,
  render,
}: {
  rows: ConversionSummary[]
  goals: string[]
  label: string
  visits: "sessions" | "views"
  render: (key: string) => string
}) {
  if (rows.length === 0)
    return (
      <p className="rounded-xl border border-dashed px-4 py-6 text-center text-sm text-muted-foreground">
        {t.noRows}
      </p>
    )
  return (
    <div className="overflow-hidden rounded-xl border">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{label}</TableHead>
            <TableHead className="text-right">
              {visits === "sessions" ? t.sessions : t.views}
            </TableHead>
            {goals.map((g) => (
              <TableHead
                key={g}
                className="max-w-40 truncate text-right"
                title={g}
              >
                {g}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((r) => (
            <TableRow key={r.key}>
              <TableCell className="max-w-72 truncate" title={r.key}>
                {render(r.key)}
              </TableCell>
              <TableCell className="tabular text-right">
                {formatInteger(visits === "sessions" ? visitsOf(r) : r.views)}
              </TableCell>
              {goals.map((g) => (
                <TableCell key={g} className="tabular text-right">
                  {t.rate(r.goals[g] ?? 0, percent(rateOf(r, g)))}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  )
}
