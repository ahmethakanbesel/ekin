<script lang="ts">
  import { untrack } from "svelte"
  import type { Deliverable, DeliverableContent, DeliverableEdit, Story } from "@/api/client"
  import { isApiError } from "@/api/client"
  import { m } from "@/i18n"
  import { errorMessage } from "@/lib/errors"
  import { guardLeave } from "@/lib/router.svelte"
  import { toast } from "@/lib/toast.svelte"
  import { useEditDeliverableContent } from "@/queries/stories"
  import Banner from "@/ui/Banner.svelte"
  import Chips from "@/ui/Chips.svelte"
  import Confirm from "@/ui/Confirm.svelte"
  import Row from "@/ui/Row.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import { sentence } from "./artifacts"
  import { articleErrors, buildArticle, countChars, countWords, FIELD_KEYS, normalizeNewlines, parseArticle } from "./frontmatter"
  import Markdown from "./Markdown.svelte"
  import { formatTimestamp } from "./model"
  let { workspaceId, story, d, content, onclose, ondirty, onreload }: { workspaceId: string; story: Story; d: Deliverable; content: DeliverableContent; onclose: () => void; ondirty: (dirty: boolean) => void; onreload: () => void } = $props()
  const video = untrack(() => d.kind === "video")
  const edit = untrack(() => useEditDeliverableContent(workspaceId, story.id, d.id))
  const a = m.editor.article
  const v = m.editor.video
  // The text as it was loaded; this form is made anew when it is loaded again.
  const doc = untrack(() => parseArticle(content.article ?? ""))
  const original = untrack(() => $state.snapshot(content))
  let fields = $state({ ...doc.fields, tags: [...doc.fields.tags] })
  let body = $state(doc.body)
  let narration = $state(original.narration ?? "")
  let meta = $state(original.metadata ? { ...original.metadata, tags: [...original.metadata.tags] } : undefined)
  let view = $state("write")
  const same = (x: unknown, y: unknown) => JSON.stringify(x) === JSON.stringify(y)

  const narrationChanged = $derived(original.narration !== undefined && normalizeNewlines(narration).trim() !== normalizeNewlines(original.narration).trim())
  const metaChanged = $derived(!!meta && !same(meta, original.metadata))
  const dirty = $derived(video ? narrationChanged || metaChanged : FIELD_KEYS.some((k) => !same(fields[k], doc.fields[k])) || normalizeNewlines(body) !== doc.body)
  const errors = $derived.by((): Record<string, string | undefined> => {
    if (!video) return articleErrors(fields, body)
    const out: Record<string, string | undefined> = {}
    if (narrationChanged && !narration.trim()) out.narration = v.narrationRequired
    if (!meta || !metaChanged) return out
    out.title = !meta.title.trim() ? v.titleRequired : countChars(meta.title) > 100 ? v.titleTooLong : /[<>]/.test(meta.title) ? v.angleBrackets : undefined
    out.description = countChars(meta.description) > 5000 ? v.descriptionTooLong : /[<>]/.test(meta.description) ? v.angleBrackets : undefined
    const tags = countChars(meta.tags.join(","))
    if (tags > 500) out.tags = v.tagsTooLong(tags)
    return out
  })
  const problems = $derived(dirty && Object.values(errors).some(Boolean))
  // A script waiting for approval is not narrated yet: nothing to time again.
  const retime = $derived(narrationChanged && d.stage !== "script")
  // Narration runs at about two words a second.
  const words = $derived(countWords(video ? narration : body))
  const estimate = $derived(Math.round(words / 2))
  const target = $derived(d.video?.durationSeconds)
  const pace = $derived(!target || !words ? undefined : estimate > target * 1.25 ? v.tooLong(formatTimestamp(estimate), formatTimestamp(target)) : estimate < target * 0.75 ? v.tooShort(formatTimestamp(estimate), formatTimestamp(target)) : undefined)
  const overShort = $derived(d.video?.format === "short" && estimate > 180)
  const otherKeys = doc.entries.map((e) => e.key).filter((k) => !(FIELD_KEYS as readonly string[]).includes(k))
  const title = $derived(video ? m.editor.titleVideo(content.revision) : m.editor.titleArticle(content.revision))

  $effect(() => ondirty(dirty && !edit.isSuccess))
  $effect(() => () => ondirty(false))
  guardLeave(() => (dirty && !edit.isSuccess ? m.editor.discardTitle : null))
  let leaving = $state(false)

  async function save() {
    let change: DeliverableEdit = { revision: content.revision }
    if (!video) change.article = buildArticle(doc, $state.snapshot(fields), body)
    if (narrationChanged) change.narration = normalizeNewlines(narration)
    if (video && metaChanged && meta) change = { ...change, metadata: { ...$state.snapshot(meta), title: meta.title.trim(), description: meta.description.trim() } }
    const again = retime
    let updated: Story
    try {
      updated = await edit.mutateAsync(change)
    } catch {
      return // shown above the buttons
    }
    toast.success(again ? m.editor.savedRetime : m.editor.saved(updated.deliverables.find((x) => x.id === d.id)?.revision ?? d.revision + 1))
    onclose()
  }
</script>

{#snippet counter(text: string, bad: boolean)}<span class={["num ml-auto text-xs", bad ? "text-red" : "text-muted"]}>{text}</span>{/snippet}

<section aria-label={title}>
  <header class="mb-6"><h1 class="text-2xl outline-none" tabindex="-1">{title}</h1><p class="mt-1 text-muted">{video ? m.editor.descriptionVideo : m.editor.descriptionArticle}</p></header>
  <div class="panel grid gap-6 p-6 sm:p-8">
    {#if !video}
      <Row label={a.title} error={errors.title}>{#snippet children({ id, describedby, invalid })}<input {id} class="input" lang={d.language} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={fields.title} />{/snippet}</Row>
      <Row label={a.description} hint={a.descriptionHint} error={errors.description}>{#snippet after()}{const n = $derived(countChars(fields.description))}{@render counter(m.editor.charsRange(n, 50, 200), n < 50 || n > 200)}{/snippet}{#snippet children({ id, describedby, invalid })}<textarea {id} class="input" rows="2" lang={d.language} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={() => fields.description, (s) => (fields.description = s.replace(/\n/g, " "))}></textarea>{/snippet}</Row>
      <div class="grid gap-6 sm:grid-cols-2">
        <Row label={a.slug} hint={a.slugHint} error={errors.slug}>{#snippet children({ id, describedby, invalid })}<input {id} class="input font-mono text-sm" autocomplete="off" spellcheck="false" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={() => fields.slug, (s) => (fields.slug = s.trim())} />{/snippet}</Row>
        <Row label={a.seoTitle} hint={a.seoTitleHint} error={errors.seoTitle}>{#snippet after()}{const n = $derived(countChars(fields.seoTitle))}{@render counter(m.editor.chars(n, 60), n > 60)}{/snippet}{#snippet children({ id, describedby, invalid })}<input {id} class="input" lang={d.language} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={fields.seoTitle} />{/snippet}</Row>
      </div>
      <Row label={a.tags} hint={m.editor.tagsHint} error={errors.tags}>{#snippet children({ id, describedby, invalid })}<Chips {id} {describedby} {invalid} lang={d.language} value={fields.tags} onchange={(t) => (fields.tags = t)} placeholder={m.editor.tagsAdd} />{/snippet}</Row>
      {#if otherKeys.length}<p class="text-sm text-muted">{a.otherKeys(otherKeys.join(", "))}</p>{/if}
      <div>
        <div class="mb-2 flex items-center gap-4"><span class="font-medium">{a.body}</span><Segmented name={a.body} value={view} onpick={(s) => (view = s)} items={[{ id: "write", text: a.write }, { id: "preview", text: a.preview }]} />{@render counter(d.article ? m.editor.wordsTarget(words, d.article.words) : m.editor.words(words), words < 100)}</div>
        {#if view === "write"}<textarea class="input min-h-[60vh] font-mono text-sm leading-relaxed" aria-label={a.body} lang={d.language} spellcheck="true" bind:value={body} aria-invalid={!!errors.body || undefined}></textarea>{#if errors.body}<p class="mt-1.5 text-sm text-red">{errors.body}</p>{/if}
        {:else}<div class="rounded-xl border border-line p-6 text-[1.0625rem] leading-[1.7]">{#if fields.title}<h1 class="mb-5 text-3xl" lang={d.language}>{fields.title}</h1>{/if}{#if body.trim()}<Markdown source={body} lang={d.language} />{:else}<p class="text-muted">{a.emptyPreview}</p>{/if}</div>{/if}
      </div>
    {:else}
      {#if original.narration === undefined}<p class="text-muted">{v.noNarration}</p>
      {:else}<Row label={v.narration} hint={v.narrationHint} error={errors.narration}>{#snippet after()}{@render counter(`${m.editor.words(words)} · ${v.estimate(formatTimestamp(estimate))}${target ? ` · ${v.target(formatTimestamp(target))}` : ""}`, false)}{/snippet}{#snippet children({ id, describedby, invalid })}<textarea {id} class="input min-h-80 leading-relaxed" lang={d.language} spellcheck="true" aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={narration}></textarea>{/snippet}</Row>{/if}
      {#if pace || overShort}<Banner tone="warning" title={overShort ? v.overShort : (pace ?? "")}>{overShort && pace ? pace : ""}</Banner>{/if}
      <h2 class="border-t border-line pt-6 text-lg">{v.metadata}</h2>
      {#if !meta}<p class="text-muted">{v.noMetadata}</p>
      {:else}
        <Row label={v.title} error={errors.title}>{#snippet after()}{const n = $derived(countChars(meta!.title))}{@render counter(m.editor.chars(n, 100), n > 100)}{/snippet}{#snippet children({ id, describedby, invalid })}<input {id} class="input" lang={d.language} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={meta!.title} />{/snippet}</Row>
        <Row label={v.description} error={errors.description}>{#snippet after()}{const n = $derived(countChars(meta!.description))}{@render counter(m.editor.chars(n, 5000), n > 5000)}{/snippet}{#snippet children({ id, describedby, invalid })}<textarea {id} class="input" rows="8" lang={d.language} aria-describedby={describedby} aria-invalid={invalid || undefined} bind:value={meta!.description}></textarea>{/snippet}</Row>
        <Row label={v.tags} hint={m.editor.tagsHint} error={errors.tags}>{#snippet children({ id, describedby, invalid })}<Chips {id} {describedby} {invalid} lang={d.language} value={meta!.tags} onchange={(t) => (meta!.tags = t)} placeholder={m.editor.tagsAdd} />{/snippet}</Row>
      {/if}
    {/if}
  </div>
  <div class="float sticky bottom-4 z-10! mt-5 grid gap-3 px-4 py-3">
    {#if retime}<p class="text-sm text-muted">{m.editor.retimeNote}</p>{/if}
    {#if edit.error}
      {#if isApiError(edit.error) && edit.error.status === 409}<Banner tone="warning" title={m.editor.conflictTitle}>{m.editor.conflictBody}{#snippet action()}<button class="btn btn-quiet btn-sm" onclick={onreload}>{m.editor.reload}</button>{/snippet}</Banner>
      {:else if isApiError(edit.error, "ValidationFailed")}<Banner title={m.editor.rejected}>{sentence(edit.error.message)}</Banner>
      {:else}<Banner title={errorMessage(edit.error)} />{/if}
    {/if}
    <div class="flex items-center gap-2"><span class={["flex-1 text-sm", problems ? "text-red" : "text-muted"]}>{!dirty ? m.editor.noChanges : problems ? m.editor.fixErrors : ""}</span><button class="btn btn-quiet" onclick={() => (dirty ? (leaving = true) : onclose())}>{m.common.cancel}</button><button class="btn btn-ink" disabled={!dirty || problems || edit.isPending} onclick={save}>{#if edit.isPending}<span class="spinner"></span>{/if}{edit.isPending ? m.common.saving : retime ? m.editor.saveRetime : m.editor.save}</button></div>
  </div>
</section>
<Confirm bind:open={leaving} title={m.editor.discardTitle} body={m.editor.discardBody} action={m.editor.discard} cancel={m.editor.keepEditing} run={onclose} />
