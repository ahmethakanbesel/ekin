<script lang="ts">
  import type { Snippet } from "svelte"
  let { checked, onchange, text, hint, disabled = false, invalid = false, children }: { checked: boolean; onchange: (on: boolean) => void; text?: string; hint?: string; disabled?: boolean; invalid?: boolean; children?: Snippet } = $props()
</script>

<label class={["flex items-start gap-2.5", disabled ? "opacity-55" : "cursor-pointer"]}>
  <input type="checkbox" class="mt-[0.1875rem] size-4.25 shrink-0" {checked} {disabled} aria-invalid={invalid || undefined} onchange={(e) => { const on = e.currentTarget.checked; e.currentTarget.checked = checked; onchange(on) }} />
  <span class="min-w-0">{#if children}{@render children()}{:else}{text}{/if}{#if hint}<span class="block text-sm text-muted">{hint}</span>{/if}</span>
</label>
