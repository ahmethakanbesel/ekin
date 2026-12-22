<script lang="ts">
  import { m } from "@/i18n"
  /** A form's save button; quiet until something changed. */
  let { dirty, saving, text = m.common.save, always = false }: { dirty: boolean; saving: boolean; text?: string; always?: boolean } = $props()
</script>

<button class={["btn justify-self-start", dirty || always ? "btn-ink" : "btn-quiet"]} disabled={saving || !(dirty || always)}>{#if saving}<span class="spinner"></span>{m.common.saving}{:else}{text}{/if}</button>
