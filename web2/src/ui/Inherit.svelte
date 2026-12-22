<script lang="ts">
  import { m } from "@/i18n"
  import Pick from "./Pick.svelte"
  /** A list whose first option leaves the choice to the layer above; "" stands for it. */
  let { value, onpick, options, from, id, describedby, disabled = false }: { value: string; onpick: (v: string) => void; options: { value: string; text: string; group?: string }[]; from: string; id?: string; describedby?: string; disabled?: boolean } = $props()
  const NONE = "__inherit"
  const all = $derived([{ value: NONE, text: m.settings.inheritOption(from) }, ...options, ...(value && !options.some((o) => o.value === value) ? [{ value, text: value }] : [])])
</script>

<Pick {id} {describedby} {disabled} value={value || NONE} options={all} onpick={(v) => onpick(v === NONE ? "" : v)} class={value ? "" : "text-muted"} />
