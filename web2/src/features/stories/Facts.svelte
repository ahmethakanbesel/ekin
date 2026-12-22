<script lang="ts">
  import type { Deliverable, Story } from "@/api/client"
  import { ruleText, severityTone, shortURL } from "@/features/site/rules"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { now } from "@/lib/now.svelte"
  import { useQuery } from "@/lib/query"
  import { query } from "@/lib/router.svelte"
  import { formatDateTime, formatRelative } from "@/lib/time"
  import { pipelineHue } from "@/lib/tones"
  import { allDocumentsQuery } from "@/queries/documents"
  import Badge from "@/ui/Badge.svelte"
  import { deliverableLabel } from "./model"
  import Status from "./Status.svelte"
  let { story: s, shown, pipeline, onpick }: { story: Story; shown: Deliverable; pipeline?: string; onpick: (id: string) => void } = $props()
  const w = useWorkspace()
  const docs = useQuery(() => ({ ...allDocumentsQuery(w.id), enabled: !!s.refs?.length }))
  const others = $derived(s.deliverables.filter((d) => d.id !== shown.id))
</script>

<dl class="facts grid grid-cols-[6.5rem_minmax(0,1fr)] gap-x-4 gap-y-2 text-sm">
  <dt>{m.story.origin}</dt><dd><span class={["mr-1.5 inline-block size-2 rounded-full", pipelineHue(s.pipelineId).bg]}></span>{#if s.pipelineId && pipeline}<a class="link" href={w.href(`pipelines/${s.pipelineId}`)}>{pipeline}</a> · {m.stories.origin[s.origin]}{:else}{s.pipelineId ? m.stories.deletedPipeline : m.stories.origin.adhoc}{/if}</dd>
  <dt>{m.story.language}</dt><dd>{m.values.language[s.language] ?? s.language}</dd>
  {#if s.templateName}<dt>{m.story.template}</dt><dd>{s.templateName}</dd>{/if}
  {#if s.keyword}<dt>{m.story.keyword}</dt><dd lang={s.language}>{s.keyword}</dd>{/if}
  <dt>{m.story.created}</dt><dd title={formatDateTime(s.createdAt, w.ws.timezone)}>{formatRelative(s.createdAt, now())}</dd>
  {#if s.keywords.length}<dt>{m.story.keywords}</dt><dd lang={s.language}>{s.keywords.join(", ")}</dd>{/if}
  {#if others.length}<dt>{m.feed.outputs}</dt><dd class="grid gap-1.5">{#each others as d (d.id)}<button class="flex flex-wrap items-center gap-2 text-left hover:text-blue-ink" onclick={() => onpick(d.id)}>{deliverableLabel(d)}<Status status={d.status} revision={d.revision} /></button>{/each}</dd>{/if}
</dl>
<div class="mt-3 grid gap-2 text-sm">
  {#if s.instructions}<details><summary class="cursor-pointer font-medium">{m.story.instructions}</summary><p class="mt-1.5 whitespace-pre-wrap text-muted">{s.instructions}</p></details>{/if}
  {#if s.findings?.length}<details><summary class="cursor-pointer font-medium">{m.story.findings(s.findings.length)}</summary><ul class="mt-1.5 grid gap-2">{#each s.findings as f (f.id)}<li><Badge text={m.site.severityOne[f.severity] ?? f.severity} tone={severityTone[f.severity]} /> {ruleText(f.rule).title}<span class="block truncate text-xs text-muted" title={f.url}>{shortURL(f.url, undefined)}</span></li>{/each}</ul><a class="link mt-2 inline-block" href={w.href("site")}>{m.story.openSite}</a></details>{/if}
  {#if s.refs?.length}<details><summary class="cursor-pointer font-medium">{m.story.refs(s.refs.length)}</summary><ul class="mt-1.5 grid gap-1">{#each s.refs as r, i (i)}{const doc = $derived(docs.data?.find((d) => d.id.toLowerCase() === r.documentId.toLowerCase()))}<li>{#if doc}<a class="link" href={w.href(`knowledge/${doc.id}`) + query({ page: r.fromPage || undefined })}>{doc.title}</a>{:else}<span class="text-muted">{m.pipelineForm.unknownDocument}</span>{/if} <span class="text-xs text-muted">{r.fromPage && r.toPage ? m.knowledge.viewer.rangeSummary(r.fromPage, r.toPage) : m.story.wholeDocument}</span></li>{/each}</ul></details>{/if}
</div>

<style>
  .facts dt { color: var(--c-muted); }
</style>
