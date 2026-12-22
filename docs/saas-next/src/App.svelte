<script lang="ts">
  import { Tooltip } from "bits-ui";
  import Landing from "./landing/Landing.svelte";
  import Start from "./Start.svelte";
  import Shell from "./app/Shell.svelte";
  import Toasts from "./ui/Toasts.svelte";
  import { route, go } from "./router.svelte";
  const area = $derived(route.path.split("/")[0]);
</script>

<svelte:head><title>{area === "app" ? "Northwind · Ekin" : area === "start" ? "Set up · Ekin" : "Ekin: content that keeps growing"}</title></svelte:head>
<Tooltip.Provider delayDuration={350}>
  {#if area === "app"}
    <main class="h-dvh"><Shell view={route.path.split("/")[1] || "review"} onview={(v) => go(`app/${v}`)} full /></main>
  {:else if area === "start"}<Start />
  {:else}<Landing />{/if}
  <Toasts />
</Tooltip.Provider>
