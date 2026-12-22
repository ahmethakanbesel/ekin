<script lang="ts">
  import { m } from "@/i18n"
  let { rows = 5, h = "3.25rem" }: { rows?: number; h?: string } = $props()
</script>

<div class="grid gap-2.5" aria-busy="true" aria-label={m.common.loading}>{#each { length: rows } as _, i (i)}<div class="skel" style="height:{h};animation-delay:{i * 90}ms"></div>{/each}</div>
