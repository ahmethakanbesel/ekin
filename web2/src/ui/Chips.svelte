<script lang="ts">
  import X from "@lucide/svelte/icons/x"
  import { m } from "@/i18n"
  /**
   * Short strings typed as chips: Enter, comma or leaving the field adds what
   * was typed, Backspace in the empty field removes the last one.
   */
  let { value, onchange, id, max, normalize = (s: string) => s.trim(), validate, placeholder, disabled = false, invalid = false, lang, describedby, label }: { value: string[]; onchange: (v: string[]) => void; id?: string; max?: number; normalize?: (raw: string) => string; validate?: (item: string) => string | undefined; placeholder?: string; disabled?: boolean; invalid?: boolean; lang?: string; describedby?: string; label?: string } = $props()
  let text = $state("")
  let refusal = $state<string>()
  let input: HTMLInputElement
  const full = $derived(max !== undefined && value.length >= max)
  function add(raw: string) {
    const next = [...value]
    const left: string[] = []
    let reason: string | undefined
    for (const part of raw.split(/[,\n]/)) {
      const item = normalize(part)
      if (!item) continue
      const key = item.toLocaleLowerCase(lang)
      if (next.some((v) => v.toLocaleLowerCase(lang) === key)) continue
      const problem = validate?.(item)
      if (problem || (max !== undefined && next.length >= max)) {
        reason ??= problem
        left.push(part.trim())
        continue
      }
      next.push(item)
    }
    if (next.length !== value.length) onchange(next)
    refusal = reason
    text = left.join(", ")
  }
  function key(e: KeyboardEvent) {
    if (e.key === "Enter" && !e.isComposing) {
      e.preventDefault()
      if (text.trim()) add(text)
    } else if (e.key === "Backspace" && !text && value.length) {
      e.preventDefault()
      onchange(value.slice(0, -1))
    }
  }
</script>

<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class={["input flex min-h-10 flex-wrap items-center gap-1.5 px-2! py-1.5! focus-within:border-blue-ink focus-within:shadow-[0_0_0_0.1875rem_color-mix(in_oklab,var(--c-blue)_35%,transparent)]", (invalid || refusal) && "border-red!", disabled && "opacity-55"]} onclick={(e) => { if (e.target === e.currentTarget) input.focus() }}>
  {#each value as v, i (v)}
    <span class="flex min-h-6.5 max-w-full items-center gap-1 rounded-lg bg-fill pr-1 pl-2 text-sm" {lang}><span class="min-w-0 break-words">{v}</span>
      {#if !disabled}<button type="button" class="grid size-5 place-items-center rounded text-muted hover:bg-press hover:text-ink [&_svg]:size-3.5!" aria-label={m.editor.removeTag(v)} onclick={() => { onchange(value.filter((_, j) => j !== i)); input.focus() }}><X /></button>{/if}
    </span>
  {/each}
  <input bind:this={input} {id} {lang} {disabled} readonly={full} autocomplete="off" spellcheck="false" aria-label={label} aria-invalid={invalid || !!refusal || undefined} aria-describedby={describedby} placeholder={full || disabled ? undefined : placeholder} class="min-w-24 flex-1 bg-transparent px-1 outline-none placeholder:text-muted" bind:value={() => text, (v) => { if (/[,\n]/.test(v)) add(v); else { text = v; refusal = undefined } }} onkeydown={key} onblur={() => { if (text.trim()) add(text) }} />
</div>
{#if refusal}<p class="mt-1.5 text-sm text-red" role="alert">{refusal}</p>{/if}
