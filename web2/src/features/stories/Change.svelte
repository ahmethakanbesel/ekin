<script lang="ts">
  import Down from "@lucide/svelte/icons/download"
  import Right from "@lucide/svelte/icons/chevron-right"
  import type { Revision } from "@/api/client"
  import { m } from "@/i18n"
  import Badge from "@/ui/Badge.svelte"
  import { fileUrl, useArtifactText, type ArtifactRef } from "./artifacts"
  import Markdown from "./Markdown.svelte"
  import { parsePatch, type ChangeManifest } from "./patch"
  import TextState from "./TextState.svelte"
  let { a, revision, title, lang }: { a: ArtifactRef; revision: Revision; title: string; lang: string } = $props()
  const text = (name: string) => useArtifactText(() => ({ a, name, has: revision.artifacts.includes(name) }))
  const summary = text("summary.md")
  const manifestText = text("change.json")
  const patch = text("change.patch")
  const info = $derived.by<ChangeManifest | undefined>(() => {
    try {
      return manifestText.data ? JSON.parse(manifestText.data) : undefined
    } catch {
      return undefined
    }
  })
  const files = $derived(patch.data ? parsePatch(patch.data) : [])
  const sum = (k: "additions" | "deletions") => info?.files.reduce((n, f) => n + f[k], 0) ?? 0
  const LINES = 400
  let whole = $state<Record<string, boolean>>({})
  const tone = { add: "bg-green-soft", del: "bg-red-soft", ctx: "", hunk: "bg-fill text-muted", meta: "text-muted italic" }
</script>

<h1 class="text-2xl leading-tight outline-none" tabindex="-1" {lang}>{title}</h1>
{#if !revision.artifacts.includes("change.patch")}<p class="mt-4 text-muted">{m.change.noPatch}</p>
{:else}
  {#if summary.data}<section class="mt-5"><h2 class="sr-only">{m.change.summary}</h2><Markdown source={summary.data} /></section>{/if}
  <div class="mt-6 flex flex-wrap items-center gap-3 text-sm">
    <Badge text={!info?.build ? m.change.noBuild : info.build.ok ? m.change.buildPassed(Math.round(info.build.seconds)) : m.change.buildFailed(info.build.exitCode)} tone={!info?.build ? "neutral" : info.build.ok ? "success" : "danger"} />
    {#if info}<span class="text-muted">{m.change.stats(info.files.length, sum("additions"), sum("deletions"))}{info.base.repo ? ` · ${m.change.base(info.base.repo, info.base.branch ?? "", (info.base.sha ?? "").slice(0, 7))}` : info.base.dir ? ` · ${info.base.dir}` : ""}</span>{/if}
    <a class="btn btn-quiet btn-sm ml-auto" href={fileUrl(a, "change.patch", true)} download><Down />{m.change.downloadPatch}</a>
  </div>
  {#if info?.build && !info.build.ok}<pre class="scroll mt-4 max-h-80 rounded-xl bg-fill p-4 font-mono text-xs leading-relaxed">{info.build.output}</pre>{/if}
  <div class="mt-5 grid gap-3">
    <TextState query={patch} />
    {#each files as f (f.path)}
      {const status = $derived(info?.files.find((x) => x.path === f.path)?.status)}
      <details open class="group overflow-hidden rounded-xl border border-line text-sm">
        <summary class="flex cursor-pointer list-none items-center gap-2 bg-fill px-3 py-2"><Right class="transition-transform group-open:rotate-90" /><span class="min-w-0 flex-1 truncate font-mono text-[0.8125rem]">{f.path}</span>{#if status}<Badge text={m.change.fileStatus[status] ?? status} tone={status === "deleted" ? "danger" : status === "added" ? "success" : "neutral"} />{/if}</summary>
        {#if f.binary}<p class="p-3 text-muted">{m.change.binary}</p>
        {:else}
          <div class="scroll"><table class="w-full border-collapse font-mono text-xs leading-[1.65]"><tbody>
            {#each whole[f.path] ? f.lines : f.lines.slice(0, LINES) as l, i (i)}<tr class={tone[l.kind]}><td class="num w-10 px-2 text-right text-muted select-none">{l.old ?? ""}</td><td class="num w-10 px-2 text-right text-muted select-none">{l.new ?? ""}</td><td class="w-4 text-center select-none">{l.kind === "add" ? "+" : l.kind === "del" ? "−" : ""}</td><td class="pr-3 whitespace-pre">{l.text}</td></tr>{/each}
          </tbody></table></div>
          {#if !whole[f.path] && f.lines.length > LINES}<button class="btn btn-bare btn-sm m-2" onclick={() => (whole[f.path] = true)}>{m.change.showAll(f.lines.length - LINES)}</button>{/if}
        {/if}
      </details>
    {/each}
  </div>
{/if}
