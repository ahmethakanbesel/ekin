<script lang="ts">
  import Landing from "./landing/Landing.svelte";
  import Start from "./Start.svelte";
  import Shell from "./app/Shell.svelte";
  import Toasts from "./ui/Toasts.svelte";
  import { route } from "./router.svelte";
  const area = $derived(route.path.split("/")[0]);
</script>

<svelte:head><title>{area === "app" ? "Workspace · Ekin" : area === "start" ? "Start · Ekin" : "Ekin: your site keeps growing"}</title></svelte:head>
{#if area === "app"}<Shell />{:else if area === "start"}<Start />{:else}<Landing />{/if}
<Toasts />
