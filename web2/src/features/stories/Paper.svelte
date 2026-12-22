<script lang="ts">
  import type { Deliverable, Revision, Story } from "@/api/client"
  import { m } from "@/i18n"
  import { fileUrl, fmList, fmText, parseMetadata, splitFrontmatter, useArtifactText, type ArtifactRef } from "./artifacts"
  import Change from "./Change.svelte"
  import Markdown from "./Markdown.svelte"
  import Tags from "./Tags.svelte"
  import TextState from "./TextState.svelte"
  /** What reads like a page: an article, a script waiting for approval, or a change to the site. */
  let { story, deliverable: d, revision, artifacts: a, loading }: { story: Story; deliverable: Deliverable; revision?: Revision; artifacts?: ArtifactRef; loading: boolean } = $props()
  const none = { workspaceId: "", storyId: "", deliverableId: "", revision: 0 }
  const has = (name: string) => !!a && !!revision?.artifacts.includes(name)
  const text = (name: string) => useArtifactText(() => ({ a: a ?? none, name, has: has(name) && d.kind !== "change" }))
  const article = text("article.md")
  const cover = text("cover.json")
  const script = text("script.md")
  const narration = text("narration.txt")
  const metadata = text("metadata.json")
  const doc = $derived(article.data !== undefined ? splitFrontmatter(article.data) : undefined)
  const meta = $derived(parseMetadata(metadata.data))
  const image = $derived(revision?.artifacts.find((n) => /^cover\.(jpe?g|png|webp|avif|gif)$/i.test(n)))
  const credit = $derived.by(() => {
    try {
      const c = JSON.parse(cover.data ?? "{}")
      return { alt: String(c.alt ?? ""), by: String(c.credit ?? "") }
    } catch {
      return { alt: "", by: "" }
    }
  })
</script>

<article class="panel mx-auto w-full max-w-[46rem] px-6 py-8 text-[1.0625rem] leading-[1.7] sm:px-12 sm:py-11">
  {#if !a || !revision}
    <h1 class="text-3xl leading-tight outline-none" tabindex="-1" lang={story.language}>{story.title}</h1>
    {#if story.angle}<p class="mt-3 text-muted" lang={story.language}>{story.angle}</p>{/if}
    <p class="mt-6 flex items-center gap-2.5 text-base text-muted">{#if loading || ["queued", "drafting"].includes(d.status)}<span class="spinner"></span>{/if}{loading ? m.common.loading : m.preview.nothingYet}</p>
  {:else if d.kind === "change"}
    <Change {a} {revision} title={story.title} lang={story.language} />
  {:else if d.kind === "article"}
    {#if !has("article.md")}<p class="text-muted">{m.preview.noArticle}</p>
    {:else if !doc}<TextState query={article} />
    {:else}
      {const title = $derived(fmText(doc.data, "title"))}
      {const description = $derived(fmText(doc.data, "description"))}
      {const slug = $derived(fmText(doc.data, "slug"))}
      {const seo = $derived(fmText(doc.data, "seoTitle"))}
      {const tags = $derived(fmList(doc.data, "tags"))}
      {#if image}<figure class="mb-8"><img src={fileUrl(a, image)} alt={credit.alt} class="w-full rounded-xl" /><figcaption class="mt-2 text-sm text-muted">{[m.preview.featuredImage, credit.by, credit.alt].filter(Boolean).join(" · ")}</figcaption></figure>{/if}
      <header class="mb-8 border-b border-line pb-7">
        <h1 class="text-[2.125rem] leading-[1.15] outline-none" tabindex="-1" lang={d.language}>{title ?? story.title}</h1>
        {#if description}<p class="mt-3 text-lg leading-snug text-muted" lang={d.language}>{description}</p>{/if}
        {#if slug || seo || tags.length}<dl class="mt-5 grid grid-cols-[auto_minmax(0,1fr)] gap-x-5 gap-y-1.5 text-sm [&_dt]:text-muted">
          {#if slug}<dt>{m.preview.slug}</dt><dd class="font-mono break-all">/{slug.replace(/^\//, "")}</dd>{/if}
          {#if seo}<dt>{m.preview.seoTitle}</dt><dd lang={d.language}>{seo}</dd>{/if}
          {#if tags.length}<dt>{m.preview.tags}</dt><dd><Tags {tags} label={m.preview.tags} lang={d.language} /></dd>{/if}
        </dl>{/if}
      </header>
      <Markdown source={doc.body} lang={d.language} />
    {/if}
  {:else}
    <header class="mb-7 border-b border-line pb-6">
      <h1 class="text-3xl leading-tight outline-none" tabindex="-1" lang={d.language}>{meta?.title ?? story.title}</h1>
      {#if meta?.description}<p class="mt-3 text-base whitespace-pre-line text-muted" lang={d.language}>{meta.description}</p>{/if}
      {#if meta?.tags.length}<div class="mt-4"><Tags tags={meta.tags} label={m.preview.tags} lang={d.language} /></div>{/if}
    </header>
    {#if !has("script.md")}<p class="text-muted">{m.preview.noScript}</p>{:else if script.data !== undefined}<Markdown source={script.data} lang={d.language} />{:else}<TextState query={script} />{/if}
    {#if has("narration.txt")}
      <h2 class="mt-9 mb-3 text-lg">{m.preview.narrationText}</h2>
      {#if narration.data !== undefined}<div class="grid gap-3 whitespace-pre-line" lang={d.language}>{#each narration.data.split(/\n\s*\n/).map((p) => p.trim()).filter(Boolean) as p, i (i)}<p>{p}</p>{/each}</div>{:else}<TextState query={narration} />{/if}
    {/if}
  {/if}
</article>
