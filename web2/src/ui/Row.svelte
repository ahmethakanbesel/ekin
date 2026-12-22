<script lang="ts">
  import type { Snippet } from "svelte"
  /** A labelled form control with its hint and its problem. `line` puts the control at the end of the row. */
  let { label, id, hint, error, children, line = false, optional, after }: { label?: string; id?: string; hint?: string; error?: string; children: Snippet<[{ id: string; describedby: string | undefined; invalid: boolean }]>; line?: boolean; optional?: string; after?: Snippet } = $props()
  const uid = $props.id()
  const own = $derived(id ?? uid)
  const describedby = $derived([hint && `${own}-hint`, error && `${own}-error`].filter(Boolean).join(" ") || undefined)
</script>

<div class={["min-w-0", line && "flex items-start gap-6"]}>
  <div class={[line ? "min-w-0 flex-1" : "contents"]}>
    {#if label}<div class={["flex items-baseline gap-2", !line && "mb-1.5"]}><label for={own} class="font-medium">{label}</label>{#if optional}<span class="text-sm text-muted">{optional}</span>{/if}{@render after?.()}</div>{/if}
    {#if line && hint}<p id="{own}-hint" class="mt-0.5 text-sm text-muted">{hint}</p>{/if}
  </div>
  {@render children({ id: own, describedby, invalid: !!error })}
  {#if hint && !line}<p id="{own}-hint" class="mt-1.5 text-sm text-muted">{hint}</p>{/if}
  {#if error}<p id="{own}-error" class="mt-1.5 text-sm text-red">{error}</p>{/if}
</div>
