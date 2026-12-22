<script lang="ts">
  import { fly } from "svelte/transition";
  import { ms } from "@/lib/motion";
  let { value }: { value: number | string } = $props();
</script>

<span class="num inline-grid overflow-clip" style="overflow-clip-margin: 1px">
  {#key value}<span class="col-start-1 row-start-1 text-center" in:fly={{ y: "70%", duration: ms(320) }} out:fly={{ y: "-70%", duration: ms(220) }}>{value}</span>{/key}
</span>
