<script lang="ts">
  import { slide } from "svelte/transition"
  import { m } from "@/i18n"
  import { ms } from "@/lib/motion"
  /** Rises from the bottom once something on the page is unsaved; the enclosing form's submit saves. */
  let { changed, saving, text, ondiscard, error }: { changed: string[]; saving: boolean; text: string; ondiscard: () => void; error?: string } = $props()
</script>

<div aria-live="polite" class="sticky bottom-4 z-20 mt-6 max-lg:bottom-20">
  {#if changed.length}
    <div class="float flex flex-wrap items-center gap-3 rounded-2xl! py-3 pr-3 pl-5" transition:slide={{ duration: ms(240) }}>
      <p class="min-w-0 flex-1 basis-56 text-sm">{m.settings.production.unsavedNamed(changed.length, changed.join(", "))}{#if error}<span class="block text-red">{error}</span>{/if}</p>
      <button type="button" class="btn btn-bare" disabled={saving} onclick={ondiscard}>{m.settings.discard}</button>
      <button class="btn btn-ink" disabled={saving}>{#if saving}<span class="spinner"></span>{/if}{text}</button>
    </div>
  {/if}
</div>
