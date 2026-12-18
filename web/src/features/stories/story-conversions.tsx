import { useQuery } from "@tanstack/react-query"

import type { PageConversions, Story } from "@/api/client"
import { m } from "@/i18n"
import { cn } from "@/lib/utils"
import { storyConversionsQuery } from "@/queries/conversions"
import { compare, hasLivePage } from "./story-search"

const t = m.conversions

/**
 * How the story's live pages did in PostHog: per page, its views and goal
 * events over the 28 days before against the days since, per day so the
 * windows compare. It shows nothing without PostHog, so a workspace that
 * does not use it sees no empty block.
 */
export function StoryConversions({
  workspaceId,
  story,
}: {
  workspaceId: string
  story: Story
}) {
  const query = useQuery({
    ...storyConversionsQuery(workspaceId, story.id),
    enabled: hasLivePage(story),
  })
  if (!query.data || query.data.pages.length === 0) return null
  return (
    <div className="mt-6 grid gap-4">
      <h4 className="text-sm font-semibold">{t.storyTitle}</h4>
      <ul className="grid gap-4">
        {query.data.pages.map((p) => (
          <PageRow key={p.url} page={p} goals={query.data.goals} />
        ))}
      </ul>
    </div>
  )
}

function PageRow({
  page: p,
  goals,
}: {
  page: PageConversions
  goals: string[]
}) {
  // Live since the last day synced: nothing to compare with yet.
  const fresh = p.afterDays === 0
  const rows = [
    { label: t.views, before: p.before.views, after: p.after.views },
    ...goals.map((g) => ({
      label: g,
      before: p.before.goals[g] ?? 0,
      after: p.after.goals[g] ?? 0,
    })),
  ].map((r) => {
    const before = perDay(r.before, p.beforeDays)
    const after = perDay(r.after, p.afterDays)
    return { label: r.label, before, after, better: compare(after, before) }
  })
  return (
    <li className="grid gap-2">
      <a
        href={p.url}
        target="_blank"
        rel="noopener noreferrer"
        className="truncate font-mono text-xs hover:underline"
        title={p.url}
      >
        {p.url}
      </a>
      <p className="text-xs text-muted-foreground">
        {fresh ? t.storyFresh : t.storyBody(p.afterDays)}
      </p>
      <table className="w-full text-sm">
        <thead>
          <tr className="text-xs text-muted-foreground">
            <th className="text-left font-normal">
              <span className="sr-only">{t.page}</span>
            </th>
            <th className="text-right font-normal">{t.before}</th>
            <th className="text-right font-normal">{t.since}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => (
            <tr key={r.label}>
              <th
                className="max-w-40 truncate py-0.5 text-left font-normal text-muted-foreground"
                title={r.label}
              >
                {r.label}
              </th>
              <td className="tabular text-right">{t.perDay(r.before)}</td>
              <td
                className={cn(
                  "tabular text-right font-medium",
                  !fresh && r.better === true && "text-success",
                  !fresh && r.better === false && "text-destructive"
                )}
              >
                {fresh ? "—" : t.perDay(r.after)}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </li>
  )
}

function perDay(n: number, days: number): number {
  return days ? n / days : 0
}
