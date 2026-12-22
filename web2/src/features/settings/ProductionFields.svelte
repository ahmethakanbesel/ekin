<script lang="ts">
  import type { DraftEffort, FinalFps, FinalQuality, MediaSource, PreviewFps, PreviewQuality, ProductionValues, ReviewAt } from "@/features/pipelines/model"
  import { m } from "@/i18n"
  import Group from "@/ui/Group.svelte"
  import Inherit from "@/ui/Inherit.svelte"
  import Setting from "@/ui/Setting.svelte"
  import LibrarySize from "./LibrarySize.svelte"
  import { current, EFFORTS, FINAL_QUALITIES, FINAL_RATES, height, label, layerResolved, MEDIA_KINDS, MEDIA_SOURCES, MODELS, PREVIEW_RATES, QUALITIES, REVIEW_POINTS, SELF_REVIEW_ROUNDS, THUMBNAIL_COUNTS, type Key, type Resolved } from "./production"
  /** How stories are made, at one layer: every row says what it is when nothing is set here. */
  let { value, onchange, inherited, here, saved, video, longVideo, readOnly = false }: { value: ProductionValues; saved?: ProductionValues; onchange: (next: ProductionValues) => void; inherited: Resolved; here: string; video: boolean; longVideo: boolean; readOnly?: boolean } = $props()
  const t = m.pipelineForm.production
  const p = m.settings.production
  const effective = $derived(layerResolved(value, inherited, here))
  // Nothing to render again once approved: the preview is already the final video.
  const reuses = $derived(height(effective.previewQuality.raw) >= height(effective.finalQuality.raw) && height(effective.finalQuality.raw) > 0 && effective.previewFps.raw === effective.finalFps.raw)
  const set = (patch: Partial<ProductionValues>) => onchange({ ...value, ...patch })
  interface Line { k: Key; text: string; options: { value: string; text: string }[]; write: (raw: string) => void; hint?: string; media?: MediaSource }
  const numbers = (list: number[], text: (n: number) => string) => list.map((n) => ({ value: String(n), text: text(n) }))
  const groups = $derived.by(() => {
    const out: { title: string; lines: Line[] }[] = [{
      title: p.groups.drafting,
      lines: [
        { k: "draftModel", text: t.model, options: MODELS, write: (v) => set({ draftModel: v }), hint: t.modelHint },
        { k: "draftEffort", text: t.effort, options: EFFORTS.map((e) => ({ value: e, text: t.efforts[e]! })), write: (v) => set({ draftEffort: v as DraftEffort | "" }), hint: t.effortHint },
        { k: "selfReview", text: m.pipelineForm.selfReview.title, options: numbers(SELF_REVIEW_ROUNDS, label.selfReview), write: (v) => set({ selfReview: v === "" ? null : Number(v) }), hint: p.selfReviewHint },
      ],
    }]
    if (!video) return out
    const review: Line[] = [{ k: "reviewAt", text: t.reviewAt, options: REVIEW_POINTS.map((r) => ({ value: r, text: t.reviewPoints[r]! })), write: (v) => set({ reviewAt: v as ReviewAt | "" }), hint: t.reviewHints[String(effective.reviewAt.raw)] }]
    if (longVideo) review.push({ k: "thumbnails", text: t.thumbnails, options: numbers(THUMBNAIL_COUNTS, t.thumbnailCounts), write: (v) => set({ thumbnails: v === "" ? null : Number(v) }), hint: t.thumbnailsHint })
    out.push(
      {
        title: p.groups.render,
        lines: [
          { k: "previewQuality", text: t.previewQuality, options: QUALITIES.map((q) => ({ value: q, text: t.qualities[q]! })), write: (v) => set({ previewQuality: v as PreviewQuality | "" }), hint: reuses ? t.previewFullHint : undefined },
          { k: "finalQuality", text: t.finalQuality, options: FINAL_QUALITIES.map((q) => ({ value: q, text: t.finalQualities[q]! })), write: (v) => set({ finalQuality: v as FinalQuality | "" }) },
          { k: "previewFps", text: t.previewFps, options: numbers(PREVIEW_RATES, (n) => t.previewRates[n]!), write: (v) => set({ previewFps: v ? (Number(v) as PreviewFps) : 0 }) },
          { k: "finalFps", text: t.finalFps, options: numbers(FINAL_RATES, (n) => t.finalRates[n]!), write: (v) => set({ finalFps: v ? (Number(v) as FinalFps) : 0 }) },
        ],
      },
      { title: p.groups.review, lines: review },
      {
        title: t.media,
        lines: MEDIA_KINDS.map((k) => ({ k: `media.${k}` as const, text: t.mediaKinds[k]!, options: MEDIA_SOURCES.map((s) => ({ value: s, text: label.media(k, s) })), write: (v: string) => set({ media: { ...value.media, [k]: v as MediaSource | "" } }), media: effective[`media.${k}`].raw as MediaSource })),
      }
    )
    return out
  })
</script>

{#each groups as g (g.title)}
  <Group title={g.title}>
    {#each g.lines as l (l.k)}
      {const own = $derived(current(value, l.k))}
      {#snippet more()}{#if l.media && l.media !== "fresh"}<LibrarySize kind={l.k.slice(6) as "music"} source={l.media} />{/if}{/snippet}
      <Setting label={l.text} hint={l.hint} more={l.media && l.media !== "fresh" ? more : undefined} inherited={inherited[l.k]} set={own !== ""} dirty={!!saved && current(saved, l.k) !== own} onreset={() => l.write("")} {readOnly}>
        {#snippet children({ id, describedby })}<Inherit {id} {describedby} value={own} options={l.options} from={inherited[l.k].value} disabled={readOnly} onpick={l.write} />{/snippet}
      </Setting>
    {/each}
  </Group>
{/each}
