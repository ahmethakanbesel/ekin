<script lang="ts">
  import { untrack, type Snippet } from "svelte"
  import Up from "@lucide/svelte/icons/arrow-up"
  import Down from "@lucide/svelte/icons/arrow-down"
  import Plus from "@lucide/svelte/icons/plus"
  import X from "@lucide/svelte/icons/x"
  import type { TemplateFont, TemplateInput } from "@/api/client"
  import Markdown from "@/features/stories/Markdown.svelte"
  import { m } from "@/i18n"
  import { useForm } from "@/lib/form.svelte"
  import { formatInteger } from "@/lib/format"
  import { guardLeave } from "@/lib/router.svelte"
  import Panel from "@/ui/Panel.svelte"
  import Pick from "@/ui/Pick.svelte"
  import Row from "@/ui/Row.svelte"
  import Segmented from "@/ui/Segmented.svelte"
  import Text from "@/ui/Text.svelte"
  import Card from "./Card.svelte"
  import Kinds from "./Kinds.svelte"
  import { bodyStyle, FONTS, headingStyle, HEX, TEMPLATE_LIMITS, toTemplateInput, validateTemplate, type TemplateFormValues } from "./model"
  import Strip from "./Strip.svelte"
  let { initial, submit, text, back, banner }: { initial: TemplateFormValues; submit: (i: TemplateInput) => Promise<boolean>; text: string; back: string; banner?: Snippet } = $props()
  const t = m.templates.form
  let done = $state(false)
  const form = untrack(() => useForm<TemplateFormValues>({ initial, validate: validateTemplate, submit: async (v) => { done = await submit(toTemplateInput(v)) } }))
  const v = form.values
  guardLeave(() => (form.dirty && !done ? m.editor.discardTitle : null))
  let view = $state("write")
  function swap(i: number, j: number) {
    const next = [...v.palette]
    ;[next[i], next[j]] = [next[j]!, next[i]!]
    v.palette = next
  }
</script>

{#snippet font(label: string, value: TemplateFont, set: (f: TemplateFont) => void, look: (f: TemplateFont) => string)}
  <Row {label}>{#snippet children({ id })}<Pick {id} {value} options={FONTS.map((f) => ({ value: f, text: f }))} onpick={(f) => set(f as TemplateFont)}>{#snippet item(o)}<span style={look(o.value as TemplateFont)}>{o.text}</span>{/snippet}</Pick>{/snippet}</Row>
{/snippet}

<form novalidate onsubmit={form.submit} class="grid items-start gap-x-12 gap-y-8 xl:grid-cols-[minmax(0,1fr)_21rem]">
  <div class="min-w-0">
    <Panel title={t.sections.basics}>
      <div class="grid gap-5">
        <Text {form} name="name" label={t.name} placeholder={t.namePlaceholder} autocomplete="off" maxlength={TEMPLATE_LIMITS.name + 20} />
        <Text {form} name="description" rows={2} label={t.description} hint={t.descriptionHint} placeholder={t.descriptionPlaceholder} />
        <Text {form} name="inspiration" label={t.inspiration} hint={t.inspirationHint} placeholder={t.inspirationPlaceholder} autocomplete="off" />
        <Row label={t.kinds} hint={t.kindsHint} error={form.error("kinds")}>{#snippet children({ invalid })}<Kinds value={v.kinds} {invalid} onchange={(k) => { v.kinds = k; form.touch("kinds") }} />{/snippet}</Row>
      </div>
    </Panel>
    <Panel title={t.sections.look} description={t.lookHint}>
      <div class="grid gap-6">
        <div role="group" aria-label={t.palette}>
          <p class="font-medium">{t.palette}</p><p class="mt-0.5 text-sm text-muted">{t.paletteHint}</p>
          {#if v.palette.length}
            <ol class="mt-3 grid gap-2">
              {#each v.palette as c, i (i)}
                {const problem = $derived(form.error(`palette[${i}]`))}
                <li>
                  <div class="flex items-center gap-1.5">
                    <input type="color" class="swatch" aria-label={t.colour(i + 1)} value={HEX.test(c) ? c.toLowerCase() : "#000000"} oninput={(e) => (v.palette[i] = e.currentTarget.value.toUpperCase())} />
                    <input class="input max-w-32 font-mono text-sm uppercase" aria-label={t.hex(i + 1)} spellcheck="false" autocomplete="off" maxlength="7" aria-invalid={!!problem || undefined} bind:value={() => c, (s) => { s = s.trim(); v.palette[i] = s && !s.startsWith("#") ? `#${s}` : s }} onblur={() => { v.palette[i] = c.toUpperCase(); form.touch(`palette[${i}]`) }} />
                    <button type="button" class="btn btn-bare btn-icon btn-sm text-muted" aria-label={t.moveUp(i + 1)} title={t.moveUp(i + 1)} disabled={i === 0} onclick={() => swap(i, i - 1)}><Up /></button>
                    <button type="button" class="btn btn-bare btn-icon btn-sm text-muted" aria-label={t.moveDown(i + 1)} title={t.moveDown(i + 1)} disabled={i === v.palette.length - 1} onclick={() => swap(i, i + 1)}><Down /></button>
                    <button type="button" class="btn btn-bare btn-icon btn-sm text-muted" aria-label={t.removeColour(i + 1)} title={t.removeColour(i + 1)} onclick={() => v.palette.splice(i, 1)}><X /></button>
                  </div>
                  {#if problem}<p class="mt-1 text-sm text-red">{problem}</p>{/if}
                </li>
              {/each}
            </ol>
          {:else}<p class="mt-3 text-sm text-muted">{t.noColours}</p>{/if}
          <button type="button" class="btn btn-quiet btn-sm mt-3" disabled={v.palette.length >= TEMPLATE_LIMITS.palette} onclick={() => v.palette.push(v.palette.at(-1) ?? "#FFFFFF")}><Plus />{t.addColour}</button>
          {#if form.error("palette")}<p class="mt-1.5 text-sm text-red">{form.error("palette")}</p>{/if}
        </div>
        <div class="grid gap-5 sm:grid-cols-2">{@render font(t.headingFont, v.headingFont, (f) => (v.headingFont = f), headingStyle)}{@render font(t.bodyFont, v.bodyFont, (f) => (v.bodyFont = f), bodyStyle)}</div>
        <Text {form} name="musicMood" label={t.musicMood} hint={t.musicMoodHint} placeholder={t.musicMoodPlaceholder} autocomplete="off" />
      </div>
    </Panel>
    <Panel title={t.sections.guide} wide>
      <div class="mb-3 flex items-center gap-4"><Segmented name={t.guide} value={view} onpick={(s) => (view = s)} items={[{ id: "write", text: t.write }, { id: "preview", text: t.preview }]} /><span class="num ml-auto text-xs text-muted">{t.guideCount(formatInteger([...v.guide.trim()].length), formatInteger(TEMPLATE_LIMITS.guide))}</span></div>
      {#if view === "write"}<textarea class="input min-h-96 font-mono text-sm leading-relaxed" aria-label={t.guide} spellcheck="false" aria-invalid={!!form.error("guide") || undefined} bind:value={v.guide} onblur={() => form.touch("guide")}></textarea>
      {:else if v.guide.trim()}<div class="rounded-xl border border-line bg-surface p-6"><Markdown source={v.guide} /></div>
      {:else}<p class="text-muted">{t.previewEmpty}</p>{/if}
      <p class={["mt-1.5 text-sm", form.error("guide") ? "text-red" : "text-muted"]}>{form.error("guide") ?? t.guideHint}</p>
    </Panel>
    {@render banner?.()}
    <div class="mt-6 flex justify-end gap-2"><a class="btn btn-quiet" href={back}>{m.common.cancel}</a><button class="btn btn-ink" disabled={form.submitting}>{form.submitting ? m.common.saving : text}</button></div>
  </div>
  <aside aria-label={t.livePreview} class="grid gap-3 max-xl:order-first max-xl:max-w-sm xl:sticky xl:top-8">
    <div class="overflow-hidden rounded-xl shadow-float"><Card template={{ name: v.name, palette: v.palette, headingFont: v.headingFont }} /></div>
    <Strip palette={v.palette} />
    <p class="text-sm" style={bodyStyle(v.bodyFont)}>{m.templates.sampleBody}</p>
  </aside>
</form>

<style>
  .swatch {
    width: 2.5rem;
    height: 2.5rem;
    padding: 0;
    border-radius: 0.6875rem;
    overflow: hidden;
    border: 1px solid var(--c-line);
    background: none;
    cursor: pointer;
  }
  .swatch::-webkit-color-swatch-wrapper {
    padding: 0;
  }
  .swatch::-webkit-color-swatch {
    border: 0;
  }
</style>
