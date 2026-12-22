<script lang="ts">
  import Plus from "@lucide/svelte/icons/plus"
  import X from "@lucide/svelte/icons/x"
  import { m } from "@/i18n"
  import { lexiconRow, VOICE_LIMITS, type LexiconErrors, type LexiconRow } from "./model"
  /** Words the narrator should say differently from how they are written. */
  let { rows, onchange, errors, show, disabled }: { rows: LexiconRow[]; onchange: (rows: LexiconRow[]) => void; errors: { rows: LexiconErrors; list?: string }; show: boolean; disabled: boolean } = $props()
  const t = m.voice
  const change = (id: number, patch: Partial<LexiconRow>) => onchange(rows.map((r) => (r.id === id ? { ...r, ...patch } : r)))
</script>

<section>
  <h3>{t.lexiconTitle} <span class="num text-sm font-normal text-muted">{t.lexiconCount(rows.length, VOICE_LIMITS.lexicon)}</span></h3>
  <p class="mt-0.5 text-sm text-muted">{t.lexiconHint}</p>
  {#if rows.length}
    <div class="mt-4 grid grid-cols-[minmax(0,1fr)_minmax(0,1fr)_2.25rem] gap-x-2 gap-y-2">
      <span class="text-sm text-muted">{t.written}</span><span class="col-span-2 text-sm text-muted">{t.spoken}</span>
      {#each rows as r (r.id)}
        {const e = $derived(show || (r.written.trim() && r.spoken.trim()) ? errors.rows.get(r.id) : undefined)}
        <div><input class="input" aria-label="{t.written} {r.written}" autocomplete="off" spellcheck="false" placeholder={t.writtenPlaceholder} {disabled} aria-invalid={!!e?.written || undefined} value={r.written} oninput={(ev) => change(r.id, { written: ev.currentTarget.value })} />{#if e?.written}<p class="mt-1 text-sm text-red">{e.written}</p>{/if}</div>
        <div><input class="input" aria-label="{t.spoken} {r.written}" autocomplete="off" spellcheck="false" placeholder={t.spokenPlaceholder} {disabled} aria-invalid={!!e?.spoken || undefined} value={r.spoken} oninput={(ev) => change(r.id, { spoken: ev.currentTarget.value })} />{#if e?.spoken}<p class="mt-1 text-sm text-red">{e.spoken}</p>{/if}</div>
        <button type="button" class="btn btn-bare btn-icon text-muted" aria-label={t.removeWord(r.written.trim())} title={t.removeWord(r.written.trim())} {disabled} onclick={() => onchange(rows.filter((x) => x.id !== r.id))}><X /></button>
      {/each}
    </div>
  {:else}<p class="mt-4 text-sm">{t.lexiconEmpty}</p>{/if}
  {#if errors.list}<p class="mt-2 text-sm text-red">{errors.list}</p>{/if}
  <button type="button" class="btn btn-quiet btn-sm mt-3" disabled={disabled || rows.length >= VOICE_LIMITS.lexicon} onclick={() => onchange([...rows, lexiconRow()])}><Plus />{t.addWord}</button>
</section>
