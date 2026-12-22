<script lang="ts">
  import Pick from "./Pick.svelte"
  import { m } from "@/i18n"
  import { timezones } from "@/lib/time"
  let { value, onpick, id, disabled = false, invalid = false, onblur }: { value: string; onpick: (v: string) => void; id?: string; disabled?: boolean; invalid?: boolean; onblur?: () => void } = $props()
  // A zone saved elsewhere (or by an older browser) still shows.
  const options = $derived.by(() => {
    const all = timezones()
    return (value && !all.includes(value) ? [value, ...all] : all).map((z) => ({ value: z, text: z }))
  })
</script>

<Pick find {id} {value} {onpick} {options} {disabled} {invalid} {onblur} placeholder={m.workspace.timezoneSearch} empty={m.workspace.timezoneEmpty} />
