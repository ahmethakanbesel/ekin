<script lang="ts">
  import Radar from "@lucide/svelte/icons/radar"
  import Check from "@lucide/svelte/icons/check"
  import Minus from "@lucide/svelte/icons/minus"
  import Link from "@lucide/svelte/icons/link"
  import Alert from "@lucide/svelte/icons/circle-alert"
  import type { VisibilityAnswer, VisibilityPrompt } from "@/api/client"
  import { useWorkspace } from "@/features/workspaces/context"
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { useRetained } from "@/lib/retained.svelte"
  import { formatDateTime } from "@/lib/time"
  import { visibilityReportQuery } from "@/queries/visibility"
  import Badge from "@/ui/Badge.svelte"
  import Dialog from "@/ui/Dialog.svelte"
  import Empty from "@/ui/Empty.svelte"
  import Failed from "@/ui/Failed.svelte"
  import Figures from "@/ui/Figures.svelte"
  import Skel from "@/ui/Skel.svelte"
  /** What the assistants answered in the latest check. */
  let { prompts, version }: { prompts: VisibilityPrompt[]; version: string } = $props()
  const w = useWorkspace()
  const t = m.visibility.results
  const query = useQuery(() => visibilityReportQuery(w.id, "", version))
  const rep = $derived(query.data)
  const run = $derived(rep?.run)
  const answers = $derived(new Map((rep?.answers ?? []).map((a) => [`${a.promptId} ${a.model}`, a])))
  const asked = $derived(prompts.filter((p) => rep?.answers.some((a) => a.promptId === p.id)))
  const sum = (pick: (x: { answers: number; mentioned: number }) => number) => rep?.models.reduce((n, x) => n + pick(x), 0) ?? 0
  const answered = $derived(sum((x) => x.answers))
  const mentioned = $derived(sum((x) => x.mentioned))
  const loudest = $derived(Math.max(1, ...(rep?.voices ?? []).map((v) => v.mentions)))
  const cited = $derived(Math.max(1, ...(rep?.domains ?? []).map((d) => d.count)))
  let opened = $state.raw<VisibilityAnswer | null>(null)
  const kept = useRetained(() => opened)
  const a = $derived(kept.current)
  const says = (a: VisibilityAnswer) => (a.error ? t.failed : a.mentioned ? t.named(a.position, a.cited) : a.competitors.length ? t.missingFor(a.competitors.join(", ")) : t.missing)
</script>

{#snippet bars(rows: { name: string; n: number }[], max: number)}
  <ul class="grid gap-2.5">{#each rows as r, i (r.name)}<li><p class="flex justify-between gap-4"><span class="truncate">{r.name}</span><span class="num text-muted">{r.n}</span></p><span class="mt-1 block h-1.5 rounded-full bg-fill"><span class={["block h-full rounded-full", i === 0 ? "bg-blue" : "bg-blue/45"]} style="width:{(r.n / max) * 100}%"></span></span></li>{/each}</ul>
{/snippet}

{#if query.isPending}<Skel />
{:else if query.isError}<Failed error={query.error} retry={() => query.refetch()} />
{:else if !rep || !run}<Empty icon={Radar} title={t.emptyTitle} body={t.emptyBody} />
{:else}
  <div class="grid gap-10">
    <div class="grid gap-4">
      <p class="text-sm text-muted">{t.runLine(formatDateTime(run.finishedAt ?? run.createdAt, w.ws.timezone), run.done, run.failed, run.cost.toFixed(3))}{run.status === "capped" ? ` ${t.capped}` : ""}</p>
      <Figures items={[{ label: t.mentionRate, value: answered ? `${Math.round((mentioned / answered) * 100)}%` : "—", hint: t.mentionRateHint(mentioned, answered) }, ...rep.models.map((x) => ({ label: x.model, value: x.answers ? `${x.mentioned}/${x.answers}` : "—", hint: x.mentioned ? t.modelHint(x.avgPosition.toFixed(1), x.cited) : t.never }))]} />
    </div>
    <div class="grid items-start gap-x-12 gap-y-9 lg:grid-cols-2">
      <section><h2 class="mb-4 text-[1.0625rem]">{t.voice}</h2>{@render bars(rep.voices.map((v) => ({ name: v.name, n: v.mentions })), loudest)}<p class="mt-3 text-sm text-muted">{t.voiceHint}</p></section>
      <section><h2 class="mb-4 text-[1.0625rem]">{t.domains}</h2>{#if rep.domains.length}{@render bars(rep.domains.map((d) => ({ name: d.domain, n: d.count })), cited)}{:else}<p class="text-muted">{t.noCitations}</p>{/if}</section>
    </div>
    <section>
      <h2 class="mb-3 text-[1.0625rem]">{t.byPrompt}</h2>
      <div class="panel scroll px-5">
        <table class="table [&_tr:last-child_td]:border-b-0">
          <thead><tr><th>{t.prompt}</th>{#each rep.models as x (x.model)}<th class="max-w-36 truncate text-center!" title={x.model}>{x.model.split("/").at(-1)}</th>{/each}</tr></thead>
          <tbody>
            {#each asked as p (p.id)}
              <tr>
                <td class="min-w-56">{p.text}</td>
                {#each rep.models as x (x.model)}
                  {const c = $derived(answers.get(`${p.id} ${x.model}`))}
                  <td class="text-center">{#if c}<button class={["inline-flex h-8 min-w-12 items-center justify-center gap-1 rounded-lg px-2 text-sm font-medium transition-colors hover:brightness-95", c.error ? "bg-red-soft text-red" : c.mentioned ? "bg-green-soft text-green" : "bg-fill text-muted"]} aria-label="{x.model}: {says(c)}" title={says(c)} onclick={() => (opened = c)}>{#if c.error}<Alert />{:else if c.mentioned}<Check /><span class="num">#{c.position}</span>{#if c.cited}<Link />{/if}{:else}<Minus />{/if}</button>{/if}</td>
                {/each}
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    </section>
  </div>
{/if}
<Dialog open={!!opened} onclose={() => (opened = null)} size="lg" title={a?.model ?? ""} description={prompts.find((p) => p.id === a?.promptId)?.text}>
  {#if a}
    <div class="grid gap-4">
      <p class="flex flex-wrap gap-1.5"><Badge text={a.mentioned ? t.named(a.position, a.cited) : t.missing} tone={a.mentioned ? "success" : "muted"} />{#each a.competitors as c (c)}<Badge text={c} />{/each}</p>
      {#if a.error}<p class="break-words text-red">{a.error}</p>{:else if a.text}<p class="leading-relaxed whitespace-pre-wrap">{a.text}</p>{:else}<p class="text-muted">{t.textForgotten}</p>{/if}
      {#if a.citations.length}<div><h3 class="mb-1.5">{t.citations}</h3><ul class="grid gap-1 text-sm">{#each a.citations as c (c)}<li><a class="link break-all" href={/^https?:/i.test(c) ? c : undefined} target="_blank" rel="noopener noreferrer">{c}</a></li>{/each}</ul></div>{/if}
    </div>
  {/if}
</Dialog>
