<script lang="ts" module>
  /** The value a setting has when nothing is set here, and where that comes from. */
  export interface Inherited { value: string; source: string }
</script>

<script lang="ts">
  import type { Snippet } from "svelte"
  import { m } from "@/i18n"
  /** One setting that may be left to the layer above: what it is, its control, and what it would be otherwise. */
  let { label, id, hint, more, inherited, set, dirty = false, onreset, readOnly = false, error, children }: { label: string; id?: string; hint?: string; more?: Snippet; inherited: Inherited; set: boolean; dirty?: boolean; onreset: () => void; readOnly?: boolean; error?: string; children: Snippet<[{ id: string; describedby: string }]> } = $props()
  const uid = $props.id()
  const own = $derived(id ?? uid)
</script>

<div class="grid gap-x-8 gap-y-2 py-4 @xl:grid-cols-[minmax(0,1fr)_minmax(13rem,21rem)]">
  <div class="min-w-0">
    <label for={own} class="font-medium">{label}</label>{#if dirty}<span class="ml-2 text-xs text-blue-ink">{m.settings.unsavedRow}</span>{/if}
    {#if hint || more}<p id="{own}-hint" class="mt-0.5 max-w-[34rem] text-sm text-muted">{hint}{@render more?.()}</p>{/if}
  </div>
  <div class="min-w-0">
    {@render children({ id: own, describedby: `${own}-from${hint || more ? ` ${own}-hint` : ""}` })}
    <p id="{own}-from" class="mt-1.5 flex flex-wrap items-baseline gap-x-2 text-[0.8125rem] text-muted"><span>{m.settings.inheritedFrom(inherited.source)} {inherited.value}</span>{#if set && !readOnly}<button type="button" class="link" aria-label={m.settings.resetLabel(label, inherited.source)} onclick={onreset}>{m.settings.reset}</button>{/if}</p>
    {#if error}<p class="mt-1 text-sm text-red" role="alert">{error}</p>{/if}
  </div>
</div>
