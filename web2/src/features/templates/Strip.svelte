<script lang="ts">
  import { m } from "@/i18n"
  import { HEX } from "./model"
  let { palette }: { palette: string[] } = $props()
  const colours = $derived(palette.filter((c) => HEX.test(c)))
</script>

{#if colours.length}<div class="flex h-2.5 overflow-hidden rounded-full" role="img" aria-label="{m.templates.palette}: {colours.join(', ')}">{#each colours as c, i (i)}<span class="flex-1" style="background:{c}" title={c}></span>{/each}</div>
{:else}<p class="text-xs text-muted">{m.templates.noPalette}</p>{/if}
