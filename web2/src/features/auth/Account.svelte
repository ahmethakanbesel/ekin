<script lang="ts">
  import { m } from "@/i18n"
  import { useQuery } from "@/lib/query"
  import { meQuery } from "@/queries/auth"
  import Head from "@/ui/Head.svelte"
  import Skel from "@/ui/Skel.svelte"
  import Standalone from "@/ui/Standalone.svelte"
  import AccountForms from "./AccountForms.svelte"
  const me = useQuery(() => meQuery())
</script>

<svelte:head><title>{m.account.title} · Ekin</title></svelte:head>
<Standalone>
  <Head title={m.account.title} description={m.account.description} />
  {#if me.data}
    <!-- Starts again when the stored name changes underneath the form. -->
    {#key `${me.data.id}:${me.data.name}`}<AccountForms me={me.data} />{/key}
  {:else}<Skel />{/if}
</Standalone>
