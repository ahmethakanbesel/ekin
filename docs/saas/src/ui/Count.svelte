<script lang="ts">
  import { fly } from "svelte/transition";
  import { quintOut } from "svelte/easing";
  import { ms } from "../store.svelte";
  let { value }: { value: number } = $props();
</script>

<span class="inline-grid overflow-hidden tabular-nums">
  {#key value}
    <span class="col-start-1 row-start-1" in:fly={{ y: "90%", duration: ms(380), easing: quintOut }} out:fly={{ y: "-90%", duration: ms(200) }}>{value}</span>
  {/key}
</span>
