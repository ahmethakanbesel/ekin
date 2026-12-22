<script lang="ts">
  import type { DeliverableKind } from "@/api/client"
  import { m } from "@/i18n"
  import Tick from "@/ui/Tick.svelte"
  import { KINDS } from "./model"
  let { value, onchange, invalid = false, disabled = false }: { value: DeliverableKind[]; onchange: (v: DeliverableKind[]) => void; invalid?: boolean; disabled?: boolean } = $props()
</script>

<div class="flex flex-wrap gap-x-6 gap-y-2.5">{#each KINDS as k (k)}<Tick checked={value.includes(k)} {invalid} {disabled} text={m.values.kind[k]} onchange={(on) => onchange(KINDS.filter((x) => (x === k ? on : value.includes(x))))} />{/each}</div>
